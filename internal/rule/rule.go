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
	}
}

// Context porte ce que les instructions précédentes du même fichier ont établi.
type Context struct {
	created map[string]struct{}
}

// NewContext crée le contexte d'un fichier.
func NewContext() *Context {
	return &Context{created: map[string]struct{}{}}
}

// Observe enregistre l'effet d'une instruction ; à appeler après l'avoir vérifiée.
func (c *Context) Observe(stmt *pg_query.Node) {
	if create := stmt.GetCreateStmt(); create != nil {
		c.created[tableKey(create.GetRelation())] = struct{}{}
	}
}

// CreatedHere indique si la table vient d'être créée par ce fichier. Elle est alors vide et
// inconnue de l'application : la verrouiller ne gêne personne.
func (c *Context) CreatedHere(table *pg_query.RangeVar) bool {
	_, ok := c.created[tableKey(table)]
	return ok
}

// tableKey identifie une table. Sans schéma explicite, on suppose « public » : Égide lit un
// fichier, il ne connaît pas le search_path de la base.
func tableKey(table *pg_query.RangeVar) string {
	schema := table.GetSchemaname()
	if schema == "" {
		schema = "public"
	}
	return schema + "." + table.GetRelname()
}
