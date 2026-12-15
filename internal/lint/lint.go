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
// instructions précédentes ont créé, jamais les suivantes. Un commentaire
// « -- egide:ignore <règle> <raison> » au-dessus d'une instruction y fait taire cette règle.
func Run(file migration.File, rules []rule.Rule) []Finding {
	var findings []Finding
	ctx := rule.NewContext()
	for _, stmt := range file.Statements {
		exemptions := readExemptions(stmt.Comments, rules)
		var kept []Finding
		for _, r := range rules {
			for _, issue := range r.Check(stmt.Node, ctx) {
				if !exempt(exemptions, r.ID) {
					kept = append(kept, Finding{Path: file.Path, Line: stmt.Line, Rule: r.ID, Issue: issue})
				}
			}
		}
		// Les exemptions d'abord : leur commentaire est au-dessus de l'instruction, et le
		// rapport se lit dans l'ordre du fichier.
		for _, ex := range exemptions {
			if issue, ok := exemptionIssue(ex); ok {
				findings = append(findings, Finding{Path: file.Path, Line: ex.line, Rule: InvalidExemption, Issue: issue})
			}
		}
		findings = append(findings, kept...)
		ctx.Observe(stmt.Node)
	}
	return findings
}
