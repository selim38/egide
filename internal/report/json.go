package report

import (
	"encoding/json"
	"io"

	"github.com/selim38/egide/internal/lint"
)

// jsonReport est un contrat avec les scripts qui le lisent : on peut y ajouter un champ, pas en renommer un.
// Un type à part permet de remanier lint.Finding sans casser ces scripts.
type jsonReport struct {
	Files    int           `json:"files"`
	Findings []jsonFinding `json:"findings"`
}

type jsonFinding struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Rule    string `json:"rule"`
	Message string `json:"message"`
	Advice  string `json:"advice"`
}

// JSON écrit un seul document, à lire par un programme.
func JSON(w io.Writer, findings []lint.Finding, files int) error {
	// Jamais nil : une liste vide s'écrit [], alors que null ferait échouer un script qui la parcourt.
	out := jsonReport{Files: files, Findings: make([]jsonFinding, 0, len(findings))}
	for _, f := range findings {
		out.Findings = append(out.Findings, jsonFinding{File: f.Path, Line: f.Line, Rule: f.Rule, Message: f.Message, Advice: f.Advice})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false) // les messages citent du SQL : < et > restent lisibles
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
