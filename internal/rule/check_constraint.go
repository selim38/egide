package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// CheckWithoutNotValid signale un ADD CONSTRAINT ... CHECK validé d'emblée sur une table existante.
var CheckWithoutNotValid = Rule{
	ID:      "check-sans-not-valid",
	Summary: "Une contrainte CHECK s'ajoute sans fermer la table pendant qu'elle vérifie les lignes.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		alter := stmt.GetAlterTableStmt()
		if alter == nil || alter.GetObjtype() != pg_query.ObjectType_OBJECT_TABLE || ctx.CreatedHere(alter.GetRelation()) {
			return nil
		}
		var issues []Issue
		for _, node := range alter.GetCmds() {
			cmd := node.GetAlterTableCmd()
			if cmd.GetSubtype() != pg_query.AlterTableType_AT_AddConstraint {
				continue
			}
			constraint := cmd.GetDef().GetConstraint()
			if constraint.GetContype() != pg_query.ConstrType_CONSTR_CHECK || constraint.GetSkipValidation() {
				continue
			}
			issues = append(issues, Issue{
				// Contrairement à ADD FOREIGN KEY, ADD CHECK prend un verrou ACCESS EXCLUSIVE : même les lectures attendent.
				Message: fmt.Sprintf(
					"ADD CHECK sur %q sans NOT VALID : ni lecture ni écriture ne passe sur la table pendant la vérification de toutes les lignes.",
					alter.GetRelation().GetRelname()),
				Advice: "Ajouter la contrainte avec NOT VALID, puis la valider (VALIDATE CONSTRAINT) dans une transaction séparée : la validation laisse passer lectures et écritures.",
			})
		}
		return issues
	},
}
