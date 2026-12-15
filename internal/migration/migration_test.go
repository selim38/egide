package migration

import (
	"slices"
	"testing"
)

func TestParseLocatesStatements(t *testing.T) {
	sql := "-- en-tête\nCREATE TABLE a (id int);\n\n/* bloc\n   sur deux lignes */\n  -- puis une ligne\nCREATE INDEX ON a (id);\nSELECT 1;"

	file, err := Parse("m.sql", sql)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	want := []int{2, 7, 8}
	if len(file.Statements) != len(want) {
		t.Fatalf("instructions : %d, attendu %d", len(file.Statements), len(want))
	}
	for i, line := range want {
		if got := file.Statements[i].Line; got != line {
			t.Errorf("instruction %d : ligne %d, attendu %d", i, got, line)
		}
	}
}

func TestParseKeepsLeadingComments(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want [][]Comment // les commentaires de chaque instruction
	}{
		{"au-dessus de l'instruction", "-- un\n--   deux  \nSELECT 1;", [][]Comment{{{"un", 1}, {"deux", 2}}}},
		{"séparé par une ligne vide et indenté", "SELECT 1;\n\n  -- note\n\nSELECT 2;", [][]Comment{nil, {{"note", 3}}}},
		{"en fin de ligne de l'instruction précédente", "SELECT 1; -- note\nSELECT 2;", [][]Comment{nil, nil}},
		{"après un bloc sur la même ligne", "/* bloc */ -- note\nSELECT 1;", [][]Comment{nil}},
		{"bloc ignoré, ligne suivante retenue", "/* bloc */\n-- note\nSELECT 1;", [][]Comment{{{"note", 2}}}},
		{"dans l'instruction", "SELECT\n  -- note\n  1;", [][]Comment{nil}},
		{"fins de ligne Windows", "-- note\r\nSELECT 1;", [][]Comment{{{"note", 1}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := Parse("m.sql", tt.sql)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if len(file.Statements) != len(tt.want) {
				t.Fatalf("instructions : %d, attendu %d", len(file.Statements), len(tt.want))
			}
			for i, want := range tt.want {
				if got := file.Statements[i].Comments; !slices.Equal(got, want) {
					t.Errorf("instruction %d : commentaires %v, attendu %v", i, got, want)
				}
			}
		})
	}
}

func TestParseRejectsInvalidSQL(t *testing.T) {
	if _, err := Parse("m.sql", "CREATE TABL a ();"); err == nil {
		t.Fatal("un SQL invalide doit être refusé")
	}
}

func TestParseEmptyFile(t *testing.T) {
	file, err := Parse("m.sql", "-- rien à faire\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(file.Statements) != 0 {
		t.Fatalf("instructions : %d, attendu 0", len(file.Statements))
	}
}
