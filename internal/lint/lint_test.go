package lint_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/selim38/egide/internal/lint"
	"github.com/selim38/egide/internal/migration"
	"github.com/selim38/egide/internal/rule"
)

// run vérifie un script avec toutes les règles et renvoie « ligne règle » pour chaque problème.
func run(t *testing.T, sql string) []string {
	t.Helper()
	file, err := migration.Parse("test.sql", sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	var got []string
	for _, f := range lint.Run([]migration.File{file}, rule.All()) {
		got = append(got, fmt.Sprintf("%d %s", f.Line, f.Rule))
	}
	return got
}

func TestExemption(t *testing.T) {
	const (
		index      = "CREATE INDEX idx ON countries (code);"
		ignore     = "-- egide:ignore index-non-concurrent table de 200 lignes\n"
		flagged    = "index-non-concurrent"
		invalid    = lint.InvalidExemption
		concurrent = "CREATE INDEX CONCURRENTLY idx ON countries (code);"
	)
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{"fait taire la règle nommée", ignore + index, nil},
		{"reste valable après d'autres commentaires et une ligne vide", ignore + "-- note\n\n" + index, nil},
		{"fins de ligne Windows", "-- egide:ignore index-non-concurrent table de 200 lignes\r\n" + index, nil},
		{"ne couvre que l'instruction qui suit", ignore + index + "\n" + index, []string{"3 " + flagged}},
		{"ne couvre que la règle nommée", "-- egide:ignore colonne-not-null-sans-defaut table vide\n" + index,
			[]string{"1 " + invalid, "2 " + flagged}},
		{"en fin de ligne, ne couvre pas l'instruction suivante", "SELECT 1; " + ignore + index, []string{"2 " + flagged}},
		{"dans un commentaire en bloc, sans effet", "/* egide:ignore index-non-concurrent table de 200 lignes */\n" + index,
			[]string{"2 " + flagged}},
		{"sans raison : refusée, le problème reste", "-- egide:ignore index-non-concurrent\n" + index,
			[]string{"1 " + invalid, "2 " + flagged}},
		{"règle inconnue : refusée, le problème reste", "-- egide:ignore index-non-concurent faute de frappe\n" + index,
			[]string{"1 " + invalid, "2 " + flagged}},
		{"sans nom de règle", "-- egide:ignore\n" + index, []string{"1 " + invalid, "2 " + flagged}},
		{"directive inconnue", "-- egide:ignorer index-non-concurrent table de 200 lignes\n" + index,
			[]string{"1 " + invalid, "2 " + flagged}},
		{"l'exemption elle-même ne s'exempte pas", "-- egide:ignore exemption-invalide pour voir\n" + concurrent, []string{"1 " + invalid}},
		{"sans objet : signalée", ignore + concurrent, []string{"1 " + invalid}},
		{"une bonne et une mauvaise sur la même instruction", "-- egide:ignore\n" + ignore + index, []string{"1 " + invalid}},
		{"commentaire ordinaire qui parle d'Égide", "-- egide ne dira rien ici\n" + index, []string{"2 " + flagged}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(t, tt.sql); !slices.Equal(got, tt.want) {
				t.Errorf("problèmes : %v, attendu %v", got, tt.want)
			}
		})
	}
}

// Le message doit dire quoi corriger : c'est lui que lit la personne dont la CI vient d'échouer.
func TestExemptionMessages(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want string
	}{
		{"sans raison", "-- egide:ignore index-non-concurrent\nSELECT 1;",
			`Exemption de "index-non-concurrent" sans raison : le relecteur doit savoir pourquoi le risque est accepté.`},
		{"règle inconnue", "-- egide:ignore index-lent trop long\nSELECT 1;", `Exemption d'une règle inconnue : "index-lent".`},
		{"sans objet", "-- egide:ignore index-non-concurrent table vide\nSELECT 1;",
			`Exemption de "index-non-concurrent" sans objet : l'instruction qui suit ne déclenche pas cette règle.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := migration.Parse("test.sql", tt.sql)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			findings := lint.Run([]migration.File{file}, rule.All())
			if len(findings) != 1 || findings[0].Message != tt.want {
				t.Errorf("problèmes : %+v, attendu le message %q", findings, tt.want)
			}
		})
	}
}
