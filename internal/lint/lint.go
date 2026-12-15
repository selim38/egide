// Package lint applique les règles à une migration, instruction par instruction.
package lint

import (
	"github.com/selim38/egide/internal/migration"
	"github.com/selim38/egide/internal/rule"
)

// Finding est un problème situé dans un fichier.
type Finding struct {
	Path string
	Line int
	Rule string
	rule.Issue
}

// Run vérifie chaque instruction dans l'ordre du fichier : une règle voit ce que les
// instructions précédentes ont créé, jamais les suivantes.
func Run(file migration.File, rules []rule.Rule) []Finding {
	var findings []Finding
	ctx := rule.NewContext()
	for _, stmt := range file.Statements {
		for _, r := range rules {
			for _, issue := range r.Check(stmt.Node, ctx) {
				findings = append(findings, Finding{Path: file.Path, Line: stmt.Line, Rule: r.ID, Issue: issue})
			}
		}
		ctx.Observe(stmt.Node)
	}
	return findings
}
