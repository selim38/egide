package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

const (
	dropAdvice   = "Déployer d'abord une version de l'application qui n'utilise plus la colonne, puis la supprimer dans une migration suivante, avec une exemption qui le dit."
	renameAdvice = "Garder l'ancien nom. S'il faut vraiment en changer : créer le nouveau à côté, faire écrire les deux par l'application, recopier l'existant par lots, basculer les lectures, puis supprimer l'ancien dans une migration suivante."
)

// NameStillInUse signale une colonne supprimée, ou une colonne, une table ou une vue renommée. Le verrou est bref :
// le danger vient de la version précédente de l'application, qui tourne encore pendant le déploiement et
// dont les requêtes citent l'ancien nom. Égide ne voit pas ce code : l'exemption déclare qu'il est parti.
var NameStillInUse = Rule{
	ID:      "nom-encore-utilise",
	Summary: "Un nom ne disparaît qu'une fois l'application déployée sans lui.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		if rename := stmt.GetRenameStmt(); rename != nil {
			return checkRename(rename, ctx)
		}
		table, cmds := alterTableCommands(stmt, ctx)
		var issues []Issue
		for _, cmd := range cmds {
			if cmd.GetSubtype() != pg_query.AlterTableType_AT_DropColumn {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"DROP COLUMN %q sur %q : pendant le déploiement, la version précédente de l'application tourne encore et ses requêtes qui citent la colonne échouent.",
					cmd.GetName(), table.GetRelname()),
				Advice: dropAdvice,
			})
		}
		return issues
	},
}

// checkRename ne retient que les noms cités par les requêtes d'une application : une table, une vue, leurs colonnes.
// Renommer une contrainte ou un index ne casse aucune requête.
func checkRename(rename *pg_query.RenameStmt, ctx *Context) []Issue {
	var renamed string
	switch rename.GetRenameType() {
	case pg_query.ObjectType_OBJECT_TABLE:
		renamed = fmt.Sprintf("RENAME de la table %q", rename.GetRelation().GetRelname())
	case pg_query.ObjectType_OBJECT_VIEW:
		renamed = fmt.Sprintf("RENAME de la vue %q", rename.GetRelation().GetRelname())
	case pg_query.ObjectType_OBJECT_COLUMN:
		renamed = fmt.Sprintf("RENAME COLUMN %q sur %q", rename.GetSubname(), rename.GetRelation().GetRelname())
	default:
		return nil
	}
	if ctx.CreatedHere(rename.GetRelation()) {
		return nil
	}
	return []Issue{{
		Message: fmt.Sprintf(
			"%s en %q : pendant le déploiement, la version précédente de l'application tourne encore et ses requêtes qui citent l'ancien nom échouent.",
			renamed, rename.GetNewname()),
		Advice: renameAdvice,
	}}
}
