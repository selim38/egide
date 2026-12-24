// Package rule contient les règles d'Égide : une règle par fichier, avec ses tests et sa fiche
// dans docs/regles.
package rule

import pg_query "github.com/pganalyze/pg_query_go/v6"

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
	}
}

// Context porte ce que les instructions précédentes du même fichier ont établi.
type Context struct {
	created map[string]struct{}
	// indexesOnCreated liste les index posés sur une table créée dans le fichier.
	indexesOnCreated map[string]struct{}
	// notValidChecks retient les CHECK (colonne IS NOT NULL) posés NOT VALID, en attente de
	// validation : « table.contrainte » → colonne.
	notValidChecks map[string]string
	// provenNotNull liste les colonnes qu'une contrainte validée garantit non nulles : « table.colonne ».
	provenNotNull map[string]struct{}
}

// NewContext crée le contexte d'un fichier.
func NewContext() *Context {
	return &Context{
		created:          map[string]struct{}{},
		indexesOnCreated: map[string]struct{}{},
		notValidChecks:   map[string]string{},
		provenNotNull:    map[string]struct{}{},
	}
}

// Observe enregistre l'effet d'une instruction ; à appeler après l'avoir vérifiée.
func (c *Context) Observe(stmt *pg_query.Node) {
	if create := stmt.GetCreateStmt(); create != nil {
		c.created[tableKey(create.GetRelation())] = struct{}{}
	}
	if index := stmt.GetIndexStmt(); index != nil && c.CreatedHere(index.GetRelation()) {
		// Un index vit toujours dans le schéma de sa table.
		c.indexesOnCreated[qualify(index.GetRelation().GetSchemaname(), index.GetIdxname())] = struct{}{}
	}
	if alter := stmt.GetAlterTableStmt(); alter != nil && alter.GetObjtype() == pg_query.ObjectType_OBJECT_TABLE {
		table := tableKey(alter.GetRelation())
		for _, node := range alter.GetCmds() {
			c.observeConstraintCommand(table, node.GetAlterTableCmd())
		}
	}
}

// observeConstraintCommand suit les CHECK (colonne IS NOT NULL) : posé valide, il prouve tout de suite
// que la colonne n'a pas de NULL ; posé NOT VALID, il ne le prouve qu'une fois validé.
func (c *Context) observeConstraintCommand(table string, cmd *pg_query.AlterTableCmd) {
	switch cmd.GetSubtype() {
	case pg_query.AlterTableType_AT_AddConstraint:
		constraint := cmd.GetDef().GetConstraint()
		column, ok := notNullCheckColumn(constraint)
		if !ok {
			return
		}
		if !constraint.GetSkipValidation() {
			c.provenNotNull[table+"."+column] = struct{}{}
		} else if constraint.GetConname() != "" {
			c.notValidChecks[table+"."+constraint.GetConname()] = column
		}
	case pg_query.AlterTableType_AT_ValidateConstraint:
		if column, ok := c.notValidChecks[table+"."+cmd.GetName()]; ok {
			c.provenNotNull[table+"."+column] = struct{}{}
		}
	default:
	}
}

// NotNullProven indique si une contrainte CHECK (colonne IS NOT NULL) déjà validée garantit que la colonne
// n'a aucune valeur nulle : PostgreSQL pose alors NOT NULL sans relire la table.
func (c *Context) NotNullProven(table *pg_query.RangeVar, column string) bool {
	_, ok := c.provenNotNull[tableKey(table)+"."+column]
	return ok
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
