package lint

import (
	"fmt"
	"strings"

	"github.com/selim38/egide/internal/migration"
	"github.com/selim38/egide/internal/rule"
)

// InvalidExemption est la règle sous laquelle Égide signale une exemption mal écrite ou sans
// objet. Elle ne s'exempte pas : ce n'est pas une règle que l'on peut nommer.
const InvalidExemption = "exemption-invalide"

const (
	directivePrefix = "egide:"
	ignoreDirective = "egide:ignore"

	syntaxAdvice = "Écrire « -- egide:ignore <règle> <raison> », seul sur sa ligne, au-dessus de l'instruction."
	unusedAdvice = "Supprimer ce commentaire : il ferait taire un futur problème que personne n'a accepté."
)

// exemption est une demande, écrite dans la migration, de faire taire une règle sur
// l'instruction qui suit.
type exemption struct {
	line    int
	rule    string
	problem string // pourquoi l'exemption est refusée ; vide si elle est bien écrite
	used    bool
}

// readExemptions relève les exemptions parmi les commentaires d'une instruction. Une exemption
// mal écrite ne fait rien taire : une faute de frappe ne doit jamais masquer un problème.
func readExemptions(comments []migration.Comment, rules []rule.Rule) []*exemption {
	var exemptions []*exemption
	for _, comment := range comments {
		if !strings.HasPrefix(comment.Text, directivePrefix) {
			continue
		}
		ex := &exemption{line: comment.Line}
		switch words := strings.Fields(comment.Text); {
		case words[0] != ignoreDirective:
			ex.problem = fmt.Sprintf("Directive inconnue : %q.", words[0])
		case len(words) == 1:
			ex.problem = "Exemption sans nom de règle."
		case !known(rules, words[1]):
			ex.problem = fmt.Sprintf("Exemption d'une règle inconnue : %q.", words[1])
		case len(words) == 2:
			ex.problem = fmt.Sprintf("Exemption de %q sans raison : le relecteur doit savoir pourquoi le risque est accepté.", words[1])
		default:
			ex.rule = words[1]
		}
		exemptions = append(exemptions, ex)
	}
	return exemptions
}

func known(rules []rule.Rule, id string) bool {
	for _, r := range rules {
		if r.ID == id {
			return true
		}
	}
	return false
}

// exempt indique si une exemption valide couvre la règle, et la marque alors comme utilisée.
func exempt(exemptions []*exemption, ruleID string) bool {
	covered := false
	for _, ex := range exemptions {
		if ex.problem == "" && ex.rule == ruleID {
			ex.used = true
			covered = true
		}
	}
	return covered
}

// exemptionIssue renvoie le problème que pose une exemption, s'il y en a un. Une exemption qui
// n'a rien fait taire en est un : laissée là, elle couvrirait un jour un vrai danger.
func exemptionIssue(ex *exemption) (rule.Issue, bool) {
	switch {
	case ex.problem != "":
		return rule.Issue{Message: ex.problem, Advice: syntaxAdvice}, true
	case !ex.used:
		return rule.Issue{
			Message: fmt.Sprintf("Exemption de %q sans objet : l'instruction qui suit ne déclenche pas cette règle.", ex.rule),
			Advice:  unusedAdvice,
		}, true
	default:
		return rule.Issue{}, false
	}
}
