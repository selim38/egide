package migration

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFind(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		args  []string
		want  []string
	}{
		{"numéros comparés comme des nombres", []string{"m/10_c.sql", "m/2_b.sql", "m/001_a.sql"}, []string{"m"}, []string{"m/001_a.sql", "m/2_b.sql", "m/10_c.sql"}},
		{"horodatages", []string{"m/20260201120000_b.sql", "m/20251231090000_a.sql"}, []string{"m"}, []string{"m/20251231090000_a.sql", "m/20260201120000_b.sql"}},
		{"un sous-répertoire par migration", []string{"m/2_b/migration.sql", "m/10_c/migration.sql", "m/1_a/migration.sql"}, []string{"m"}, []string{"m/1_a/migration.sql", "m/2_b/migration.sql", "m/10_c/migration.sql"}},
		{"annulations et autres fichiers écartés", []string{"m/1_a.up.sql", "m/1_a.down.sql", "m/README.md"}, []string{"m"}, []string{"m/1_a.up.sql"}},
		{"fichiers nommés : gardés tels quels, dans l'ordre donné", []string{"m/1_a.down.sql", "m/2_b.sql"}, []string{"m/2_b.sql", "m/1_a.down.sql"}, []string{"m/2_b.sql", "m/1_a.down.sql"}},
		{"répertoire puis fichier", []string{"m/1_a.sql", "autre.sql"}, []string{"m", "autre.sql"}, []string{"m/1_a.sql", "autre.sql"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			for _, path := range tt.files {
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			got, err := Find(tt.args)

			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("Find = %v, %v ; attendu %v", got, err, tt.want)
			}
		})
	}
}

func TestFindRefusesAnEmptyDirectory(t *testing.T) {
	if got, err := Find([]string{t.TempDir()}); err == nil {
		t.Errorf("Find = %v, attendu une erreur : rien n'aurait été vérifié", got)
	}
}
