package rule_test

import (
	"strings"
	"testing"

	"github.com/selim38/egide/internal/lint"
	"github.com/selim38/egide/internal/migration"
	"github.com/selim38/egide/internal/rule"
)

// check applique une seule règle à des migrations qui se suivent et renvoie les lignes signalées.
func check(t *testing.T, r rule.Rule, migrations ...string) []int {
	t.Helper()
	files := make([]migration.File, 0, len(migrations))
	for _, sql := range migrations {
		file, err := migration.Parse("test.sql", sql)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		files = append(files, file)
	}
	var lines []int
	for _, finding := range lint.Run(files, []rule.Rule{r}) {
		lines = append(lines, finding.Line)
	}
	return lines
}

func assertLines(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("lignes signalées : %v, attendu %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("lignes signalées : %v, attendu %v", got, want)
		}
	}
}

func TestNonConcurrentIndex(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"index simple", "CREATE INDEX idx ON posts (author_id);", []int{1}},
		{"index unique", "CREATE UNIQUE INDEX idx ON posts (slug);", []int{1}},
		{"concurrent", "CREATE INDEX CONCURRENTLY idx ON posts (author_id);", nil},
		{"table créée dans le fichier", "CREATE TABLE posts (id int);\nCREATE INDEX idx ON posts (id);", nil},
		{"table créée avec schéma explicite", "CREATE TABLE public.posts (id int);\nCREATE INDEX idx ON posts (id);", nil},
		{"autre table que celle créée", "CREATE TABLE posts (id int);\nCREATE INDEX idx ON authors (id);", []int{2}},
		{"index avant la création", "CREATE INDEX idx ON posts (id);\nCREATE TABLE posts (id int);", []int{1}},
		{"instruction sans rapport", "ALTER TABLE posts ADD COLUMN note text;", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.NonConcurrentIndex, tt.sql), tt.want)
		})
	}
}

func TestNotNullColumnWithoutDefault(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"not null sans défaut", "ALTER TABLE posts ADD COLUMN status text NOT NULL;", []int{1}},
		{"not null avec défaut", "ALTER TABLE posts ADD COLUMN status text NOT NULL DEFAULT 'draft';", nil},
		{"défaut avant not null", "ALTER TABLE posts ADD COLUMN status text DEFAULT 'draft' NOT NULL;", nil},
		{"nullable", "ALTER TABLE posts ADD COLUMN status text;", nil},
		{"serial", "ALTER TABLE posts ADD COLUMN seq bigserial NOT NULL;", nil},
		{"identité", "ALTER TABLE posts ADD COLUMN seq bigint GENERATED ALWAYS AS IDENTITY NOT NULL;", nil},
		{"colonne calculée", "ALTER TABLE posts ADD COLUMN reading_minutes int GENERATED ALWAYS AS (word_count / 200) STORED NOT NULL;", nil},
		{"deux colonnes dont une fautive", "ALTER TABLE posts\n  ADD COLUMN a int NOT NULL DEFAULT 0,\n  ADD COLUMN b int NOT NULL;", []int{1}},
		{"deux colonnes fautives", "ALTER TABLE posts ADD COLUMN a int NOT NULL, ADD COLUMN b int NOT NULL;", []int{1, 1}},
		{"table créée dans le fichier", "CREATE TABLE posts (id int);\nALTER TABLE posts ADD COLUMN status text NOT NULL;", nil},
		{"autre modification", "ALTER TABLE posts ALTER COLUMN status SET NOT NULL;", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.NotNullColumnWithoutDefault, tt.sql), tt.want)
		})
	}
}

func TestForeignKeyWithoutNotValid(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"clé étrangère validée d'emblée", "ALTER TABLE comments ADD CONSTRAINT comments_post_fk FOREIGN KEY (post_id) REFERENCES posts (id);", []int{1}},
		{"sans nom de contrainte", "ALTER TABLE comments ADD FOREIGN KEY (post_id) REFERENCES posts;", []int{1}},
		{"not valid", "ALTER TABLE comments ADD CONSTRAINT comments_post_fk FOREIGN KEY (post_id) REFERENCES posts (id) NOT VALID;", nil},
		{"validation séparée", "ALTER TABLE comments VALIDATE CONSTRAINT comments_post_fk;", nil},
		{"table créée dans le fichier", "CREATE TABLE comments (id int, post_id int);\nALTER TABLE comments ADD FOREIGN KEY (post_id) REFERENCES posts;", nil},
		{"table référencée créée dans le fichier", "CREATE TABLE posts (id int PRIMARY KEY);\nALTER TABLE comments ADD FOREIGN KEY (post_id) REFERENCES posts;", []int{2}},
		{"deux clés dont une fautive", "ALTER TABLE comments\n  ADD FOREIGN KEY (post_id) REFERENCES posts NOT VALID,\n  ADD FOREIGN KEY (author_id) REFERENCES authors;", []int{1}},
		{"contrainte check", "ALTER TABLE comments ADD CONSTRAINT body_length CHECK (length(body) < 5000);", nil},
		{"contrainte unique", "ALTER TABLE comments ADD CONSTRAINT comments_slug_key UNIQUE (slug);", nil},
		{"clé étrangère dans create table", "CREATE TABLE comments (id int, post_id int REFERENCES posts (id));", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.ForeignKeyWithoutNotValid, tt.sql), tt.want)
		})
	}
}

func TestForeignKeyMessageNamesBothTables(t *testing.T) {
	file, err := migration.Parse("test.sql", "ALTER TABLE comments ADD FOREIGN KEY (post_id) REFERENCES posts;")
	if err != nil {
		t.Fatal(err)
	}
	findings := lint.Run([]migration.File{file}, []rule.Rule{rule.ForeignKeyWithoutNotValid})
	if len(findings) != 1 || !strings.Contains(findings[0].Message, `"comments"`) || !strings.Contains(findings[0].Message, `"posts"`) {
		t.Errorf("problèmes : %+v, attendu un message qui nomme comments et posts", findings)
	}
}

func TestCheckWithoutNotValid(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"check validé d'emblée", "ALTER TABLE posts ADD CONSTRAINT title_length CHECK (length(title) <= 200);", []int{1}},
		{"sans nom de contrainte", "ALTER TABLE posts ADD CHECK (word_count >= 0);", []int{1}},
		{"schéma explicite", "ALTER TABLE blog.posts ADD CHECK (word_count >= 0);", []int{1}},
		{"not valid", "ALTER TABLE posts ADD CONSTRAINT title_length CHECK (length(title) <= 200) NOT VALID;", nil},
		{"validation séparée", "ALTER TABLE posts VALIDATE CONSTRAINT title_length;", nil},
		{"table créée dans le fichier", "CREATE TABLE posts (id int, title text);\nALTER TABLE posts ADD CHECK (length(title) <= 200);", nil},
		{"deux contraintes dont une fautive", "ALTER TABLE posts\n  ADD CHECK (word_count >= 0) NOT VALID,\n  ADD CHECK (length(title) <= 200);", []int{1}},
		{"deux contraintes fautives", "ALTER TABLE posts ADD CHECK (word_count >= 0), ADD CHECK (length(title) <= 200);", []int{1, 1}},
		{"clé étrangère", "ALTER TABLE comments ADD FOREIGN KEY (post_id) REFERENCES posts;", nil},
		{"contrainte unique", "ALTER TABLE posts ADD CONSTRAINT posts_slug_key UNIQUE (slug);", nil},
		{"check dans create table", "CREATE TABLE posts (id int, word_count int CHECK (word_count >= 0));", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.CheckWithoutNotValid, tt.sql), tt.want)
		})
	}
}

func TestSetNotNullWithoutCheck(t *testing.T) {
	const notValid = "ALTER TABLE posts ADD CONSTRAINT status_not_null CHECK (status IS NOT NULL) NOT VALID;\n"
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"set not null seul", "ALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{1}},
		{"schéma explicite", "ALTER TABLE blog.posts ALTER COLUMN status SET NOT NULL;", []int{1}},
		{"deux colonnes fautives", "ALTER TABLE posts ALTER COLUMN a SET NOT NULL, ALTER COLUMN b SET NOT NULL;", []int{1, 1}},
		{"autre modification de colonne", "ALTER TABLE posts ALTER COLUMN status DROP NOT NULL;", nil},
		{"table créée dans le fichier", "CREATE TABLE posts (status text);\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", nil},

		{"check ajouté puis validé", notValid + "ALTER TABLE posts VALIDATE CONSTRAINT status_not_null;\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", nil},
		{"check ajouté valide d'emblée", "ALTER TABLE posts ADD CONSTRAINT status_not_null CHECK (status IS NOT NULL);\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", nil},
		{"check jamais validé", notValid + "ALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{2}},
		{"ajout et set not null dans la même instruction", "ALTER TABLE posts ADD CONSTRAINT c CHECK (status IS NOT NULL) NOT VALID, ALTER COLUMN status SET NOT NULL;", []int{1}},
		{"validation d'une autre contrainte", notValid + "ALTER TABLE posts VALIDATE CONSTRAINT autre;\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{3}},
		{"check sur une autre colonne", "ALTER TABLE posts ADD CONSTRAINT c CHECK (title IS NOT NULL);\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{2}},
		{"check sur une autre table", "ALTER TABLE authors ADD CONSTRAINT c CHECK (status IS NOT NULL);\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{2}},
		{"check qui ne garantit pas l'absence de NULL", "ALTER TABLE posts ADD CONSTRAINT c CHECK (status IS NULL);\nALTER TABLE posts ALTER COLUMN status SET NOT NULL;", []int{2}},
		{"preuve valable pour la seule colonne", "ALTER TABLE posts ADD CONSTRAINT c CHECK (status IS NOT NULL);\nALTER TABLE posts ALTER COLUMN title SET NOT NULL;", []int{2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.SetNotNullWithoutCheck, tt.sql), tt.want)
		})
	}
}

// Ce qu'une migration prouve vaut pour les suivantes, tant que rien ne l'a défait.
func TestSetNotNullAcrossFiles(t *testing.T) {
	const (
		add      = "ALTER TABLE posts ADD CONSTRAINT status_not_null CHECK (status IS NOT NULL) NOT VALID;"
		validate = "ALTER TABLE posts VALIDATE CONSTRAINT status_not_null;"
		set      = "ALTER TABLE posts ALTER COLUMN status SET NOT NULL;"
	)
	flagged := []int{1}
	tests := []struct {
		name       string
		migrations []string
		want       []int
	}{
		{"check posé, validé, puis set not null", []string{add, validate, set}, nil},
		{"check sans nom, validé sous le nom que PostgreSQL lui donne", []string{"ALTER TABLE posts ADD CHECK (status IS NOT NULL) NOT VALID;", "ALTER TABLE posts VALIDATE CONSTRAINT posts_status_check;", set}, nil},
		{"check jamais validé", []string{add, set}, flagged},
		{"validé trop tard", []string{add, set, validate}, flagged},
		{"check supprimé", []string{add, validate, "ALTER TABLE posts DROP CONSTRAINT status_not_null;", set}, flagged},
		{"autre check supprimé", []string{add, validate, "ALTER TABLE posts DROP CONSTRAINT autre;", set}, nil},
		{"colonne supprimée puis recréée", []string{add, validate, "ALTER TABLE posts DROP COLUMN status;", "ALTER TABLE posts ADD COLUMN status text;", set}, flagged},
		{"autre colonne supprimée", []string{add, validate, "ALTER TABLE posts DROP COLUMN note;", set}, nil},
		{"colonne renommée, une autre prend son nom", []string{add, validate, "ALTER TABLE posts RENAME COLUMN status TO state;", "ALTER TABLE posts ADD COLUMN status text;", set}, flagged},
		{"table supprimée, une autre prend son nom", []string{add, validate, "DROP TABLE posts;", "ALTER TABLE drafts RENAME TO posts;", set}, flagged},
		{"table renommée, une autre prend son nom", []string{add, validate, "ALTER TABLE posts RENAME TO old_posts;", "ALTER TABLE drafts RENAME TO posts;", set}, flagged},
		{"table créée dans une migration précédente : elle a pu se remplir", []string{"CREATE TABLE posts (status text);", set}, flagged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.SetNotNullWithoutCheck, tt.migrations...), tt.want)
		})
	}
}

// Un réglage de session et un index neuf ne valent que pour leur migration.
func TestFileScopedFacts(t *testing.T) {
	tests := []struct {
		name       string
		rule       rule.Rule
		migrations []string
	}{
		{"lock_timeout", rule.LockWithoutTimeout, []string{"SET lock_timeout = '5s';", "ALTER TABLE posts ADD COLUMN note text;"}},
		{"index sur une table neuve", rule.NonConcurrentDropIndex, []string{"CREATE TABLE posts (id int);\nCREATE INDEX idx ON posts (id);", "DROP INDEX idx;"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, tt.rule, tt.migrations...), []int{1})
		})
	}
}

func TestColumnTypeChange(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"élargissement d'entier", "ALTER TABLE posts ALTER COLUMN view_count TYPE bigint;", []int{1}},
		{"avec SET DATA", "ALTER TABLE posts ALTER COLUMN view_count SET DATA TYPE bigint;", []int{1}},
		{"avec USING", "ALTER TABLE posts ALTER COLUMN published_at TYPE timestamptz USING published_at AT TIME ZONE 'UTC';", []int{1}},
		// Égide ne voit pas l'ancien type : agrandir un varchar est signalé aussi (l'exemption le déclare sûr).
		{"varchar agrandi", "ALTER TABLE posts ALTER COLUMN title TYPE varchar(300);", []int{1}},
		{"schéma explicite", "ALTER TABLE blog.posts ALTER COLUMN view_count TYPE bigint;", []int{1}},
		{"deux colonnes", "ALTER TABLE posts ALTER COLUMN a TYPE bigint, ALTER COLUMN b TYPE bigint;", []int{1, 1}},
		{"avec une autre modification", "ALTER TABLE posts ADD COLUMN note text,\n  ALTER COLUMN view_count TYPE bigint;", []int{1}},
		{"table créée dans le fichier", "CREATE TABLE posts (view_count int);\nALTER TABLE posts ALTER COLUMN view_count TYPE bigint;", nil},
		{"autre modification de colonne", "ALTER TABLE posts ALTER COLUMN status SET DEFAULT 'draft';", nil},
		{"type d'une colonne dans create table", "CREATE TABLE posts (view_count bigint);", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.ColumnTypeChange, tt.sql), tt.want)
		})
	}
}

func TestNameStillInUse(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"colonne supprimée", "ALTER TABLE posts DROP COLUMN subtitle;", []int{1}},
		{"colonne supprimée si elle existe", "ALTER TABLE blog.posts DROP COLUMN IF EXISTS subtitle CASCADE;", []int{1}},
		{"deux colonnes supprimées", "ALTER TABLE posts DROP COLUMN subtitle, DROP COLUMN note;", []int{1, 1}},
		{"colonne renommée", "ALTER TABLE posts RENAME COLUMN body TO content;", []int{1}},
		{"table renommée", "ALTER TABLE posts RENAME TO articles;", []int{1}},
		{"vue renommée", "ALTER VIEW recent_posts RENAME TO latest_posts;", []int{1}},
		{"colonne d'une vue renommée", "ALTER VIEW recent_posts RENAME COLUMN body TO content;", []int{1}},
		{"suppression dans une table créée ici", "CREATE TABLE posts (id int, note text);\nALTER TABLE posts DROP COLUMN note;", nil},
		{"renommage d'une table créée ici", "CREATE TABLE posts (id int);\nALTER TABLE posts RENAME TO articles;", nil},
		{"colonne renommée dans une table créée ici", "CREATE TABLE posts (body text);\nALTER TABLE posts RENAME COLUMN body TO content;", nil},
		{"contrainte supprimée", "ALTER TABLE posts DROP CONSTRAINT title_length;", nil},
		{"contrainte renommée", "ALTER TABLE posts RENAME CONSTRAINT title_length TO posts_title_length;", nil},
		{"index renommé", "ALTER INDEX posts_idx RENAME TO posts_author_idx;", nil},
		{"attribut d'un type renommé", "ALTER TYPE address RENAME ATTRIBUTE zip TO postcode;", nil},
		{"attribut d'un type supprimé", "ALTER TYPE address DROP ATTRIBUTE zip;", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.NameStillInUse, tt.sql), tt.want)
		})
	}
}

func TestNameStillInUseMessages(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want string
	}{
		{"suppression", "ALTER TABLE posts DROP COLUMN subtitle;", `DROP COLUMN "subtitle" sur "posts"`},
		{"colonne renommée", "ALTER TABLE posts RENAME COLUMN body TO content;", `RENAME COLUMN "body" sur "posts" en "content"`},
		{"table renommée", "ALTER TABLE posts RENAME TO articles;", `RENAME de la table "posts" en "articles"`},
		{"vue renommée", "ALTER VIEW recent_posts RENAME TO latest_posts;", `RENAME de la vue "recent_posts" en "latest_posts"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := migration.Parse("test.sql", tt.sql)
			if err != nil {
				t.Fatal(err)
			}
			findings := lint.Run([]migration.File{file}, []rule.Rule{rule.NameStillInUse})
			if len(findings) != 1 || !strings.HasPrefix(findings[0].Message, tt.want+" :") {
				t.Errorf("problèmes : %+v, attendu un message qui commence par %q", findings, tt.want)
			}
		})
	}
}

func TestNonConcurrentDropIndex(t *testing.T) {
	const newTable = "CREATE TABLE posts (id int);\nCREATE INDEX idx ON posts (id);\n"
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		{"suppression simple", "DROP INDEX posts_status_idx;", []int{1}},
		{"if exists", "DROP INDEX IF EXISTS posts_status_idx;", []int{1}},
		{"concurrente", "DROP INDEX CONCURRENTLY posts_status_idx;", nil},
		{"deux index", "DROP INDEX posts_status_idx, posts_slug_idx;", []int{1, 1}},
		{"index et table créés dans le fichier", newTable + "DROP INDEX idx;", nil},
		{"schéma explicite d'un seul côté", newTable + "DROP INDEX public.idx;", nil},
		{"même nom dans un autre schéma", newTable + "DROP INDEX blog.idx;", []int{3}},
		{"deux index dont un créé dans le fichier", newTable + "DROP INDEX idx, posts_slug_idx;", []int{3}},
		{"index créé dans le fichier sur une table existante", "CREATE INDEX CONCURRENTLY idx ON posts (id);\nDROP INDEX idx;", []int{2}},
		{"suppression d'une vue", "DROP VIEW recent_posts;", nil},
		{"autre instruction", "CREATE INDEX idx ON posts (id);", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.NonConcurrentDropIndex, tt.sql), tt.want)
		})
	}
}

func TestLockWithoutTimeout(t *testing.T) {
	const alter = "ALTER TABLE posts ADD COLUMN note text;"
	tests := []struct {
		name string
		sql  string
		want []int
	}{
		// Ce qui demande un verrou fort.
		{"alter table", alter, []int{1}},
		{"clé étrangère, même not valid", "ALTER TABLE posts ADD FOREIGN KEY (author_id) REFERENCES authors NOT VALID;", []int{1}},
		{"une commande faible et une forte", "ALTER TABLE posts VALIDATE CONSTRAINT c, DROP CONSTRAINT d;", []int{1}},
		{"table renommée", "ALTER TABLE posts RENAME TO articles;", []int{1}},
		{"colonne renommée", "ALTER TABLE posts RENAME COLUMN body TO content;", []int{1}},
		{"contrainte renommée", "ALTER TABLE posts RENAME CONSTRAINT c TO d;", []int{1}},
		{"deux tables supprimées", "DROP TABLE posts, blog.authors;", []int{1, 1}},
		{"tables vidées", "TRUNCATE posts, authors;", []int{1, 1}},
		{"partition détachée", "ALTER TABLE posts DETACH PARTITION posts_2025;", []int{1}},

		// Ce qui n'en demande pas, ou relève d'une autre règle.
		{"validation d'une contrainte", "ALTER TABLE posts VALIDATE CONSTRAINT c;", nil},
		{"statistiques et paramètres", "ALTER TABLE posts ALTER COLUMN body SET STATISTICS 500, SET (fillfactor = 80);", nil},
		{"partition détachée sans bloquer", "ALTER TABLE posts DETACH PARTITION posts_2025 CONCURRENTLY;", nil},
		{"index", "CREATE INDEX idx ON posts (id);\nDROP INDEX idx;", nil},
		{"index et vue renommés", "ALTER INDEX a RENAME TO b;\nALTER VIEW v RENAME COLUMN a TO b;", nil},
		{"vue supprimée", "DROP VIEW recent_posts;", nil},
		{"table créée dans le fichier", "CREATE TABLE posts (id int);\n" + alter + "\nTRUNCATE posts;\nDROP TABLE public.posts;", nil},

		// Ce qui borne l'attente.
		{"lock_timeout", "SET lock_timeout = '5s';\n" + alter + "\n" + alter, nil},
		{"lock_timeout en millisecondes", "SET lock_timeout TO 5000;\n" + alter, nil},
		{"statement_timeout borne aussi l'attente", "SET statement_timeout = '30s';\n" + alter, nil},
		{"posé trop tard", alter + "\nSET lock_timeout = '5s';", []int{1}},
		{"autre réglage", "SET search_path = blog;\n" + alter, []int{2}},
		{"zéro désactive", "SET lock_timeout = 0;\n" + alter, []int{2}},
		{"zéro avec unité", "SET lock_timeout = '0ms';\n" + alter, []int{2}},
		{"dix secondes ne valent pas zéro", "SET lock_timeout = '10s';\n" + alter, nil},
		{"reset", "SET lock_timeout = '5s';\nRESET lock_timeout;\n" + alter, []int{3}},
		{"set to default", "SET lock_timeout = '5s';\nSET lock_timeout TO DEFAULT;\n" + alter, []int{3}},
		{"reset all", "SET lock_timeout = '5s';\nRESET ALL;\n" + alter, []int{3}},
		{"set local dans sa transaction", "BEGIN;\nSET LOCAL lock_timeout = '5s';\n" + alter + "\nCOMMIT;", nil},
		{"set local après la transaction", "BEGIN;\nSET LOCAL lock_timeout = '5s';\nCOMMIT;\n" + alter, []int{4}},
		{"set survit à la transaction", "BEGIN;\nSET lock_timeout = '5s';\nCOMMIT;\n" + alter, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertLines(t, check(t, rule.LockWithoutTimeout, tt.sql), tt.want)
		})
	}
}

func TestRulesAreDocumented(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range rule.All() {
		if r.ID == "" || r.Summary == "" || r.Check == nil {
			t.Errorf("règle incomplète : %+v", r)
		}
		if seen[r.ID] {
			t.Errorf("identifiant en double : %s", r.ID)
		}
		seen[r.ID] = true
	}
}
