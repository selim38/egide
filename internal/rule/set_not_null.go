package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// SetNotNullWithoutCheck signale un ALTER COLUMN ... SET NOT NULL sur une table existante dont aucune
// contrainte CHECK (colonne IS NOT NULL) validée ne garantit l'absence de NULL.
var SetNotNullWithoutCheck = Rule{
	ID:      "set-not-null-sans-check",
	Summary: "Une colonne devient obligatoire sans fermer la table pendant que PostgreSQL relit toutes les lignes.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		alter := stmt.GetAlterTableStmt()
		if alter == nil || alter.GetObjtype() != pg_query.ObjectType_OBJECT_TABLE || ctx.CreatedHere(alter.GetRelation()) {
			return nil
		}
		var issues []Issue
		for _, node := range alter.GetCmds() {
			cmd := node.GetAlterTableCmd()
			if cmd.GetSubtype() != pg_query.AlterTableType_AT_SetNotNull || ctx.NotNullProven(alter.GetRelation(), cmd.GetName()) {
				continue
			}
			column := cmd.GetName()
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"SET NOT NULL sur %q.%q sans CHECK validé : PostgreSQL relit toutes les lignes sous un verrou exclusif, ni lecture ni écriture ne passe.",
					alter.GetRelation().GetRelname(), column),
				Advice: fmt.Sprintf(
					"Poser d'abord CHECK (%s IS NOT NULL) avec NOT VALID, le valider (VALIDATE CONSTRAINT) dans une transaction séparée, puis SET NOT NULL : PostgreSQL 12 et plus ne relit plus la table.",
					column),
			})
		}
		return issues
	},
}
