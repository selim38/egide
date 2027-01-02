// Package config lit le fichier .egide, où un projet désactive les règles qui ne valent pas pour lui.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/selim38/egide/internal/rule"
)

// FileName est le fichier cherché dans le répertoire courant.
const FileName = ".egide"

// DisabledRule est une règle qu'un projet désactive, et pourquoi.
type DisabledRule struct {
	ID     string
	Reason string
}

// Load lit les règles désactivées. Un fichier absent n'en désactive aucune ; une ligne mal écrite est une
// erreur, car l'ignorer laisserait croire qu'elle a été prise en compte.
func Load(path string, rules []rule.Rule) ([]DisabledRule, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var disabled []DisabledRule
	for i, line := range strings.Split(string(content), "\n") {
		words := strings.Fields(line)
		if len(words) == 0 || strings.HasPrefix(words[0], "#") {
			continue
		}
		if problem := check(words, rules, disabled); problem != "" {
			return nil, fmt.Errorf("%s:%d: %s ; écrire « ignore <règle> <raison> »", path, i+1, problem)
		}
		disabled = append(disabled, DisabledRule{ID: words[1], Reason: strings.Join(words[2:], " ")})
	}
	return disabled, nil
}

// check renvoie ce qui ne va pas dans une ligne, ou une chaîne vide.
func check(words []string, rules []rule.Rule, disabled []DisabledRule) string {
	switch {
	case words[0] != "ignore":
		return fmt.Sprintf("directive inconnue %q", words[0])
	case len(words) == 1:
		return "nom de règle manquant"
	case !slices.ContainsFunc(rules, func(r rule.Rule) bool { return r.ID == words[1] }):
		return fmt.Sprintf("règle inconnue %q", words[1])
	case len(words) == 2:
		return fmt.Sprintf("règle %q désactivée sans raison", words[1])
	case slices.ContainsFunc(disabled, func(d DisabledRule) bool { return d.ID == words[1] }):
		return fmt.Sprintf("règle %q déjà désactivée plus haut", words[1])
	default:
		return ""
	}
}
