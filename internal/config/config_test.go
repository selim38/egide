package config_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/selim38/egide/internal/config"
	"github.com/selim38/egide/internal/rule"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), config.FileName)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	timeout := config.DisabledRule{ID: "verrou-sans-lock-timeout", Reason: "délai posé par l'outil"}
	tests := []struct {
		name    string
		content string
		want    []config.DisabledRule
	}{
		{"fichier vide", "", nil},
		{"commentaires et lignes vides ignorés", "# nos choix\n\n  # encore\nignore verrou-sans-lock-timeout délai posé par l'outil\n", []config.DisabledRule{timeout}},
		{"fins de ligne Windows", "ignore verrou-sans-lock-timeout délai posé par l'outil\r\n", []config.DisabledRule{timeout}},
		{"plusieurs règles", "ignore verrou-sans-lock-timeout délai posé par l'outil\nignore changement-de-type petites tables",
			[]config.DisabledRule{timeout, {ID: "changement-de-type", Reason: "petites tables"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.Load(write(t, tt.content), rule.All())
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("Load : %v, %v ; attendu %v", got, err, tt.want)
			}
		})
	}
}

func TestLoadRefuses(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"règle inconnue, à sa ligne", "# choix\nignore verrou-sans-timeout faute de frappe", `.egide:2: règle inconnue "verrou-sans-timeout"`},
		{"sans raison", "ignore changement-de-type", "sans raison"},
		{"sans règle", "ignore", "nom de règle manquant"},
		{"directive inconnue", "ignorer changement-de-type petites tables", `directive inconnue "ignorer"`},
		{"même règle deux fois", "ignore changement-de-type a\nignore changement-de-type b", "déjà désactivée"},
		{"le contrôle des exemptions ne se désactive pas", "ignore exemption-invalide trop strict", "règle inconnue"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := config.Load(write(t, tt.content), rule.All())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load : %v, %v ; attendu une erreur avec %q", got, err, tt.want)
			}
		})
	}
}

func TestLoadWithoutFile(t *testing.T) {
	got, err := config.Load(filepath.Join(t.TempDir(), config.FileName), rule.All())
	if err != nil || got != nil {
		t.Errorf("Load : %v, %v ; attendu aucune règle désactivée", got, err)
	}
}
