package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/selim38/egide/internal/lint"
)

// Dans une commande de GitHub Actions, un retour à la ligne termine la commande, et « : » ou « , » termine
// un paramètre. L'échappement est celui de la boîte à outils officielle (actions/toolkit, command.ts).
var (
	escapeMessage  = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	escapeProperty = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
)

// GitHub écrit le rapport texte, puis une commande par problème, que GitHub Actions affiche sur la ligne
// concernée de la pull request. Le texte n'est pas superflu : au-delà de 10 erreurs par étape, GitHub
// n'affiche plus d'annotation, et le journal ne montre pas le fichier visé par une commande.
func GitHub(w io.Writer, findings []lint.Finding, files int) error {
	if err := Text(w, findings, files); err != nil {
		return err
	}
	for _, f := range findings {
		_, err := fmt.Fprintf(w, "::error file=%s,line=%d,title=%s::%s\n",
			escapeProperty.Replace(f.Path), f.Line, escapeProperty.Replace(f.Rule), escapeMessage.Replace(f.Message+"\n→ "+f.Advice))
		if err != nil {
			return err
		}
	}
	return nil
}
