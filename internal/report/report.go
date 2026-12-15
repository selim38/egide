// Package report met en forme le résultat d'une vérification.
package report

import (
	"fmt"
	"io"

	"github.com/selim38/egide/internal/lint"
)

// Text écrit un problème par bloc, au format « fichier:ligne » que les éditeurs et les
// terminaux savent ouvrir, puis une ligne de bilan.
func Text(w io.Writer, findings []lint.Finding, files int) error {
	for _, f := range findings {
		if _, err := fmt.Fprintf(w, "%s:%d: %s\n  %s\n  → %s\n\n", f.Path, f.Line, f.Rule, f.Message, f.Advice); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "%s dans %s.\n", plural(len(findings), "problème"), plural(files, "fichier"))
	return err
}

func plural(n int, word string) string {
	switch n {
	case 0:
		return "Aucun " + word
	case 1:
		return "1 " + word
	default:
		return fmt.Sprintf("%d %ss", n, word)
	}
}
