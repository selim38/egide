package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/selim38/egide/internal/lint"
	"github.com/selim38/egide/internal/rule"
)

// Le dernier problème du rapport est la dernière ligne : on y lit la commande telle que GitHub la reçoit.
func TestGitHubEscapes(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		message string
		want    string
	}{
		{"rien à échapper", "a.sql", "message", "::error file=a.sql,line=3,title=regle::message%0A→ conseil"},
		{"séparateurs dans le chemin", "a,b:c.sql", "message", "::error file=a%2Cb%3Ac.sql,line=3,title=regle::message%0A→ conseil"},
		{"séparateurs gardés dans le message", "a.sql", "un, deux : trois", "::error file=a.sql,line=3,title=regle::un, deux : trois%0A→ conseil"},
		{"un pourcentage n'est pas pris pour un échappement", "100%0A.sql", "50 %", "::error file=100%250A.sql,line=3,title=regle::50 %25%0A→ conseil"},
		{"un retour à la ligne n'ouvre pas une autre commande", "a.sql", "a\r\n::warning::b", "::error file=a.sql,line=3,title=regle::a%0D%0A::warning::b%0A→ conseil"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			finding := lint.Finding{Path: tt.path, Line: 3, Rule: "regle", Issue: rule.Issue{Message: tt.message, Advice: "conseil"}}

			if err := GitHub(&out, []lint.Finding{finding}, 1); err != nil {
				t.Fatal(err)
			}

			lines := strings.Split(strings.TrimSpace(out.String()), "\n")
			if got := lines[len(lines)-1]; got != tt.want {
				t.Errorf("annotation :\n%s\nattendu :\n%s", got, tt.want)
			}
		})
	}
}
