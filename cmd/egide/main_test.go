package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // contenu exact, ou fichier .golden
		wantStderr string // fragment attendu
	}{
		{"migration dangereuse", []string{"testdata/dangereuse.sql"}, exitFindings, "testdata/dangereuse.golden", ""},
		{"migration sûre", []string{"testdata/sure.sql"}, exitOK, "Aucun problème dans 1 fichier.\n", ""},
		{"NOT NULL posé en deux temps", []string{"testdata/not_null_en_deux_temps.sql"}, exitOK, "Aucun problème dans 1 fichier.\n", ""},
		{"NOT NULL posé en trois migrations, lues dans l'ordre des numéros", []string{"testdata/not_null_en_trois_migrations"}, exitOK, "Aucun problème dans 3 fichiers.\n", ""},
		{"risque accepté par une exemption", []string{"testdata/exemptee.sql"}, exitOK, "Aucun problème dans 1 fichier.\n", ""},
		{"exemption sans raison", []string{"testdata/exemption_invalide.sql"}, exitFindings, "testdata/exemption_invalide.golden", ""},
		{"rapport JSON", []string{"--format", "json", "testdata/exemption_invalide.sql"}, exitFindings, "testdata/exemption_invalide.json.golden", ""},
		{"rapport JSON sans problème : une liste vide, pas null", []string{"--format=json", "testdata/sure.sql"}, exitOK, "{\n  \"files\": 1,\n  \"findings\": []\n}\n", ""},
		{"rapport JSON, erreur au second fichier : rien sur la sortie", []string{"--format", "json", "testdata/dangereuse.sql", "testdata/invalide.sql"}, exitError, "", "SQL invalide"},
		{"annotations GitHub, après le rapport texte", []string{"--format", "github", "testdata/exemption_invalide.sql"}, exitFindings, "testdata/exemption_invalide.github.golden", ""},
		{"annotations GitHub sans problème : aucune", []string{"--format", "github", "testdata/sure.sql"}, exitOK, "Aucun problème dans 1 fichier.\n", ""},
		{"format inconnu, refusé avant de lire", []string{"--format", "xml", "testdata/absent.sql"}, exitError, "", "format inconnu \"xml\""},
		{"option inconnue", []string{"--formt", "json", "testdata/sure.sql"}, exitError, "", "Usage"},
		{"SQL invalide", []string{"testdata/invalide.sql"}, exitError, "", "SQL invalide"},
		{"fichier absent", []string{"testdata/absent.sql"}, exitError, "", "absent.sql"},
		{"répertoire absent", []string{"testdata/absent"}, exitError, "", "testdata/absent"},
		{"sans argument", nil, exitError, "", "Usage"},
		{"option sans fichier", []string{"--format", "json"}, exitError, "", "Usage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("code de sortie : %d, attendu %d", code, tt.wantCode)
			}
			want := tt.wantStdout
			if strings.HasSuffix(want, ".golden") {
				golden, err := os.ReadFile(want)
				if err != nil {
					t.Fatal(err)
				}
				want = string(golden)
			}
			if stdout.String() != want {
				t.Errorf("sortie :\n%s\nattendu :\n%s", stdout.String(), want)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("erreur : %q, attendu un fragment %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
