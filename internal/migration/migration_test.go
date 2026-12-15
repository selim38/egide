package migration

import "testing"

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
