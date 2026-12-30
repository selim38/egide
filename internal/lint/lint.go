// Package lint applique les règles à une suite de migrations, instruction par instruction.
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

// Run vérifie les migrations dans l'ordre donné, qui doit être celui où elles s'appliquent : une règle
// voit ce que les instructions précédentes ont établi, jamais les suivantes.
func Run(files []migration.File, rules []rule.Rule) []Finding {
	var findings []Finding
	ctx := rule.NewContext()
	for _, file := range files {
		ctx.NextFile()
		findings = append(findings, runFile(file, rules, ctx)...)
	}
	return findings
}

// runFile vérifie une migration. Un commentaire « -- egide:ignore <règle> <raison> » au-dessus d'une
// instruction y fait taire cette règle.
func runFile(file migration.File, rules []rule.Rule, ctx *rule.Context) []Finding {
	var findings []Finding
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
