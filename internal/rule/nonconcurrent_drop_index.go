package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// NonConcurrentDropIndex signale un DROP INDEX sans CONCURRENTLY. L'instruction nomme l'index, pas sa table :
// sauf index et table créés dans le fichier, on suppose que la table est en service.
var NonConcurrentDropIndex = Rule{
	ID:      "suppression-index-non-concurrente",
	Summary: "Un index se supprime sans mettre en attente les requêtes sur sa table.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		drop := stmt.GetDropStmt()
		if drop.GetRemoveType() != pg_query.ObjectType_OBJECT_INDEX || drop.GetConcurrent() {
			return nil
		}
		var issues []Issue
		for _, object := range drop.GetObjects() {
			schema, name := qualifiedName(object)
			if ctx.IndexOnTableCreatedHere(schema, name) {
				continue
			}
			issues = append(issues, Issue{
				Message: fmt.Sprintf(
					"DROP INDEX %q sans CONCURRENTLY : il demande un verrou exclusif sur la table ; tant qu'une transaction en cours le fait attendre, toutes les requêtes suivantes attendent derrière lui, lectures comprises.",
					name),
				Advice: "Utiliser DROP INDEX CONCURRENTLY, un index par instruction, dans une migration sans transaction.",
			})
		}
		return issues
	},
}

// qualifiedName lit un nom écrit « nom » ou « schéma.nom » ; schema est vide s'il n'est pas précisé.
func qualifiedName(object *pg_query.Node) (schema, name string) {
	parts := object.GetList().GetItems()
	for _, part := range parts {
		schema, name = name, part.GetString_().GetSval()
	}
	return schema, name
}
