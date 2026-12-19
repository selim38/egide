package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// NotNullColumnWithoutDefault signale un ADD COLUMN ... NOT NULL sans valeur par défaut sur une
// table existante.
var NotNullColumnWithoutDefault = Rule{
	ID:      "colonne-not-null-sans-defaut",
	Summary: "Une colonne obligatoire s'ajoute sans faire échouer la migration.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		alter := stmt.GetAlterTableStmt()
		if alter == nil || alter.GetObjtype() != pg_query.ObjectType_OBJECT_TABLE || ctx.CreatedHere(alter.GetRelation()) {
			return nil
		}
		var issues []Issue
		for _, node := range alter.GetCmds() {
			cmd := node.GetAlterTableCmd()
			if cmd.GetSubtype() != pg_query.AlterTableType_AT_AddColumn {
				continue
			}
			column := cmd.GetDef().GetColumnDef()
			if !requiresValue(column) {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"ADD COLUMN %q NOT NULL sans DEFAULT sur %q : la migration échoue dès que la table contient une ligne.",
					column.GetColname(), alter.GetRelation().GetRelname()),
				Advice: "Donner un DEFAULT à la colonne, ou la créer nullable, la remplir par lots, puis poser NOT NULL en deux temps (règle set-not-null-sans-check).",
			})
		}
		return issues
	},
}

// requiresValue indique si la colonne est NOT NULL sans que PostgreSQL sache la remplir seul.
func requiresValue(column *pg_query.ColumnDef) bool {
	if isSerial(column.GetTypeName()) {
		return false
	}
	notNull := false
	for _, node := range column.GetConstraints() {
		switch node.GetConstraint().GetContype() {
		case pg_query.ConstrType_CONSTR_NOTNULL:
			notNull = true
		case pg_query.ConstrType_CONSTR_DEFAULT,
			pg_query.ConstrType_CONSTR_IDENTITY,
			pg_query.ConstrType_CONSTR_GENERATED:
			return false
		default:
		}
	}
	return notNull
}

// isSerial reconnaît les pseudo-types serial, qui apportent leur propre valeur par défaut.
func isSerial(typeName *pg_query.TypeName) bool {
	names := typeName.GetNames()
	if len(names) == 0 {
		return false
	}
	switch names[len(names)-1].GetString_().GetSval() {
	case "serial", "serial4", "bigserial", "serial8", "smallserial", "serial2":
		return true
	default:
		return false
	}
}
