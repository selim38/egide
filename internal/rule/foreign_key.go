package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// ForeignKeyWithoutNotValid signale un ADD CONSTRAINT ... FOREIGN KEY validé d'emblée sur une table
// existante.
var ForeignKeyWithoutNotValid = Rule{
	ID:      "cle-etrangere-sans-not-valid",
	Summary: "Une clé étrangère s'ajoute sans bloquer les écritures sur les deux tables.",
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
			// NOT VALID se lit dans skip_validation : la contrainte est posée sans parcourir la table.
			if constraint.GetContype() != pg_query.ConstrType_CONSTR_FOREIGN || constraint.GetSkipValidation() {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"ADD FOREIGN KEY sur %q sans NOT VALID : les écritures sur %q et sur %q sont bloquées pendant la vérification de toutes les lignes.",
					alter.GetRelation().GetRelname(), alter.GetRelation().GetRelname(), constraint.GetPktable().GetRelname()),
				Advice: "Ajouter la contrainte avec NOT VALID, puis la valider (VALIDATE CONSTRAINT) dans une transaction séparée : la validation ne bloque pas les écritures.",
			})
		}
		return issues
	},
}
