// Package rule contient les règles d'Égide : une règle par fichier, avec ses tests et sa fiche
// dans docs/regles.
package rule

import (
	"maps"
	"strings"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// Rule examine une instruction et renvoie les problèmes qu'elle y trouve.
type Rule struct {
	// ID est le nom public de la règle, celui qu'affiche le rapport.
	ID string
	// Summary tient en une phrase : ce que la règle protège.
	Summary string
	Check   func(stmt *pg_query.Node, ctx *Context) []Issue
}

// Issue décrit un problème et la façon sûre d'obtenir le même résultat.
type Issue struct {
	Message string
	Advice  string
}

// All renvoie les règles actives, dans l'ordre où le rapport les présente.
func All() []Rule {
	return []Rule{
		NonConcurrentIndex,
		NotNullColumnWithoutDefault,
		ForeignKeyWithoutNotValid,
		CheckWithoutNotValid,
		SetNotNullWithoutCheck,
		ColumnTypeChange,
		NameStillInUse,
		NonConcurrentDropIndex,
		LockWithoutTimeout,
	}
}

// Context porte ce que les instructions précédentes ont établi, dans le même fichier ou dans ceux d'avant.
type Context struct {
	// notNullChecks retient, par table puis par nom, les contraintes CHECK (colonne IS NOT NULL). C'est la seule
	// chose qui survit à un changement de fichier : elle est écrite dans la base.
	notNullChecks map[string]map[string]notNullCheck

	// Le reste ne vaut que pour le fichier en cours (voir NextFile).
	created map[string]struct{}
	// indexesOnCreated liste les index posés sur une table créée dans le fichier.
	indexesOnCreated map[string]struct{}
	// waitLimits liste les réglages en vigueur qui bornent l'attente d'un verrou ; la valeur est vraie s'il a
	// été posé par SET LOCAL, donc jusqu'à la fin de la transaction.
	waitLimits map[string]bool
}

// notNullCheck est une contrainte CHECK (colonne IS NOT NULL). Elle ne prouve rien sur les lignes déjà là
// tant qu'elle n'est pas validée.
type notNullCheck struct {
	column    string
	validated bool
}

// NewContext crée le contexte d'une suite de migrations.
func NewContext() *Context {
	c := &Context{notNullChecks: map[string]map[string]notNullCheck{}}
	c.NextFile()
	return c
}

// NextFile passe à la migration suivante. Elle a pu être écrite un an après la précédente : une table créée
// avant elle est peut-être pleine, et les réglages de session (lock_timeout) sont perdus.
func (c *Context) NextFile() {
	c.created = map[string]struct{}{}
	c.indexesOnCreated = map[string]struct{}{}
	c.waitLimits = map[string]bool{}
}

// Observe enregistre l'effet d'une instruction ; à appeler après l'avoir vérifiée.
func (c *Context) Observe(stmt *pg_query.Node) {
	if create := stmt.GetCreateStmt(); create != nil {
		c.created[tableKey(create.GetRelation())] = struct{}{}
	}
	c.forgetReusableNames(stmt)
	if index := stmt.GetIndexStmt(); index != nil && c.CreatedHere(index.GetRelation()) {
		// Un index vit toujours dans le schéma de sa table.
		c.indexesOnCreated[qualify(index.GetRelation().GetSchemaname(), index.GetIdxname())] = struct{}{}
	}
	if alter := stmt.GetAlterTableStmt(); alter != nil && alter.GetObjtype() == pg_query.ObjectType_OBJECT_TABLE {
		for _, node := range alter.GetCmds() {
			c.observeConstraintCommand(alter.GetRelation(), node.GetAlterTableCmd())
		}
	}
	if set := stmt.GetVariableSetStmt(); set != nil {
		c.observeSetting(set)
	}
	switch stmt.GetTransactionStmt().GetKind() {
	case pg_query.TransactionStmtKind_TRANS_STMT_COMMIT, pg_query.TransactionStmtKind_TRANS_STMT_ROLLBACK:
		maps.DeleteFunc(c.waitLimits, func(_ string, local bool) bool { return local })
	default:
	}
}

// forgetReusableNames oublie ce que l'on savait d'une table supprimée, ou renommée (elle, une colonne ou une
// contrainte) : une autre peut reprendre son nom sans avoir ses garanties. Dans le doute, Égide signale.
func (c *Context) forgetReusableNames(stmt *pg_query.Node) {
	if rename := stmt.GetRenameStmt(); rename != nil {
		delete(c.notNullChecks, tableKey(rename.GetRelation()))
	}
	if drop := stmt.GetDropStmt(); drop.GetRemoveType() == pg_query.ObjectType_OBJECT_TABLE {
		for _, object := range drop.GetObjects() {
			delete(c.notNullChecks, qualify(qualifiedName(object)))
		}
	}
}

// observeSetting suit lock_timeout et statement_timeout : le second borne toute l'instruction, donc aussi
// l'attente de son verrou. Les autres réglages sont sans effet ici.
func (c *Context) observeSetting(set *pg_query.VariableSetStmt) {
	if set.GetKind() == pg_query.VariableSetKind_VAR_RESET_ALL {
		clear(c.waitLimits)
		return
	}
	if name := set.GetName(); name == "lock_timeout" || name == "statement_timeout" {
		// Remise à la valeur par défaut, ou 0 : PostgreSQL attend sans limite.
		if set.GetKind() != pg_query.VariableSetKind_VAR_SET_VALUE || isZeroDuration(set.GetArgs()) {
			delete(c.waitLimits, name)
			return
		}
		c.waitLimits[name] = set.GetIsLocal()
	}
}

// LockWaitBounded indique si un réglage posé plus haut dans le fichier borne l'attente d'un verrou.
func (c *Context) LockWaitBounded() bool { return len(c.waitLimits) > 0 }

// isZeroDuration reconnaît 0, '0' et '0ms', qui désactivent un délai.
func isZeroDuration(args []*pg_query.Node) bool {
	if len(args) != 1 {
		return false
	}
	value := args[0].GetAConst()
	if text := value.GetSval().GetSval(); text != "" {
		return strings.Trim(text, "0 abcdefghijklmnopqrstuvwxyz") == ""
	}
	return value.GetIval().GetIval() == 0
}

// observeConstraintCommand suit les CHECK (colonne IS NOT NULL) : posé valide, il prouve tout de suite
// que la colonne n'a pas de NULL ; posé NOT VALID, il ne le prouve qu'une fois validé ; supprimé, il ne
// prouve plus rien.
func (c *Context) observeConstraintCommand(table *pg_query.RangeVar, cmd *pg_query.AlterTableCmd) {
	checks := c.notNullChecks[tableKey(table)]
	switch cmd.GetSubtype() {
	case pg_query.AlterTableType_AT_AddConstraint:
		constraint := cmd.GetDef().GetConstraint()
		column, ok := notNullCheckColumn(constraint)
		if !ok {
			return
		}
		name := constraint.GetConname()
		if name == "" {
			name = table.GetRelname() + "_" + column + "_check" // le nom que PostgreSQL lui donne
		}
		if checks == nil {
			checks = map[string]notNullCheck{}
			c.notNullChecks[tableKey(table)] = checks
		}
		checks[name] = notNullCheck{column: column, validated: !constraint.GetSkipValidation()}
	case pg_query.AlterTableType_AT_ValidateConstraint:
		if check, ok := checks[cmd.GetName()]; ok {
			check.validated = true
			checks[cmd.GetName()] = check
		}
	case pg_query.AlterTableType_AT_DropConstraint:
		delete(checks, cmd.GetName())
	case pg_query.AlterTableType_AT_DropColumn: // PostgreSQL supprime la contrainte avec sa colonne
		maps.DeleteFunc(checks, func(_ string, check notNullCheck) bool { return check.column == cmd.GetName() })
	default:
	}
}

// NotNullProven indique si une contrainte CHECK (colonne IS NOT NULL) déjà validée garantit que la colonne
// n'a aucune valeur nulle : PostgreSQL pose alors NOT NULL sans relire la table.
func (c *Context) NotNullProven(table *pg_query.RangeVar, column string) bool {
	for _, check := range c.notNullChecks[tableKey(table)] {
		if check.validated && check.column == column {
			return true
		}
	}
	return false
}

// notNullCheckColumn reconnaît exactement CHECK (colonne IS NOT NULL), la seule forme dont on est sûr
// qu'elle dispense PostgreSQL de relire la table.
func notNullCheckColumn(constraint *pg_query.Constraint) (string, bool) {
	if constraint.GetContype() != pg_query.ConstrType_CONSTR_CHECK {
		return "", false
	}
	test := constraint.GetRawExpr().GetNullTest()
	if test == nil || test.GetNulltesttype() != pg_query.NullTestType_IS_NOT_NULL {
		return "", false
	}
	fields := test.GetArg().GetColumnRef().GetFields()
	if len(fields) != 1 {
		return "", false
	}
	return fields[0].GetString_().GetSval(), true
}

// alterTableCommands renvoie la table et les commandes d'un ALTER TABLE visant une table existante. Elle ne
// renvoie rien pour une autre instruction, ou pour une table créée plus haut dans le fichier : vide et
// inconnue de l'application, la verrouiller ne gêne personne.
func alterTableCommands(stmt *pg_query.Node, ctx *Context) (*pg_query.RangeVar, []*pg_query.AlterTableCmd) {
	alter := stmt.GetAlterTableStmt()
	if alter == nil || alter.GetObjtype() != pg_query.ObjectType_OBJECT_TABLE || ctx.CreatedHere(alter.GetRelation()) {
		return nil, nil
	}
	cmds := make([]*pg_query.AlterTableCmd, 0, len(alter.GetCmds()))
	for _, node := range alter.GetCmds() {
		cmds = append(cmds, node.GetAlterTableCmd())
	}
	return alter.GetRelation(), cmds
}

// CreatedHere indique si la table vient d'être créée par ce fichier. Elle est alors vide et
// inconnue de l'application : la verrouiller ne gêne personne.
func (c *Context) CreatedHere(table *pg_query.RangeVar) bool {
	_, ok := c.created[tableKey(table)]
	return ok
}

// IndexOnTableCreatedHere indique si l'index a été créé par ce fichier sur une table elle aussi créée ici.
func (c *Context) IndexOnTableCreatedHere(schema, name string) bool {
	_, ok := c.indexesOnCreated[qualify(schema, name)]
	return ok
}

// tableKey identifie une table.
func tableKey(table *pg_query.RangeVar) string {
	return qualify(table.GetSchemaname(), table.GetRelname())
}

// qualify complète un nom. Sans schéma explicite, on suppose « public » : Égide lit un fichier, il ne
// connaît pas le search_path de la base.
func qualify(schema, name string) string {
	if schema == "" {
		schema = "public"
	}
	return schema + "." + name
}
