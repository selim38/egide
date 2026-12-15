package rule

import (
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// NonConcurrentIndex signale un CREATE INDEX sans CONCURRENTLY sur une table existante.
var NonConcurrentIndex = Rule{
	ID:      "index-non-concurrent",
	Summary: "Un index se construit sans bloquer les écritures.",
	Check: func(stmt *pg_query.Node, ctx *Context) []Issue {
		index := stmt.GetIndexStmt()
		if index == nil || index.GetConcurrent() || ctx.CreatedHere(index.GetRelation()) {
			return nil
		}
		return []Issue{{
			Message: fmt.Sprintf(
				"CREATE INDEX sur %q sans CONCURRENTLY : les écritures sur la table sont bloquées pendant toute la construction de l'index.",
				index.GetRelation().GetRelname()),
			Advice: "Utiliser CREATE INDEX CONCURRENTLY, dans une migration sans transaction.",
		}}
	},
}
