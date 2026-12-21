package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// ColumnTypeChange signale un ALTER COLUMN ... TYPE sur une table existante. Égide ne connaît pas l'ancien
// type : il ne peut pas reconnaître les conversions qui ne réécrivent pas la table (agrandir un varchar,
// varchar vers text). Il les signale aussi ; l'exemption, avec sa raison, sert à les déclarer.
var ColumnTypeChange = Rule{
	ID:      "changement-de-type",
	Summary: "Le type d'une colonne change sans fermer la table pendant que PostgreSQL la réécrit.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		table, cmds := alterTableCommands(stmt, ctx)
		var issues []Issue
		for _, cmd := range cmds {
			if cmd.GetSubtype() != pg_query.AlterTableType_AT_AlterColumnType {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"ALTER COLUMN %q TYPE sur %q : sauf conversion binaire compatible, PostgreSQL réécrit la table et ses index sous un verrou exclusif, ni lecture ni écriture ne passe.",
					cmd.GetName(), table.GetRelname()),
				Advice: "Ajouter une colonne du nouveau type, la remplir par lots, faire lire et écrire la nouvelle colonne par l'application, puis supprimer l'ancienne. Si la conversion ne réécrit pas la table (varchar agrandi, varchar vers text), le déclarer par une exemption.",
			})
		}
		return issues
	},
}
