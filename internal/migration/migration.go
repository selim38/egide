// Package migration découpe un fichier SQL en instructions, avec l'analyseur de PostgreSQL lui-même.
//
// Égide ne devine pas le SQL à coups d'expressions régulières : il s'appuie sur l'arbre syntaxique
// que produirait le serveur (voir docs/adr/001-analyseur-postgresql.md).
package migration

import (
	"fmt"
	"strings"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

// Statement est une instruction SQL et la ligne où elle commence dans le fichier.
type Statement struct {
	Node *pg_query.Node
	Line int
}

// File est une migration analysée.
type File struct {
	Path       string
	Statements []Statement
}

// Parse analyse le contenu d'une migration. Un SQL que PostgreSQL refuserait est une erreur.
func Parse(path, sql string) (File, error) {
	tree, err := pg_query.Parse(sql)
	if err != nil {
		return File{}, fmt.Errorf("%s : SQL invalide : %w", path, err)
	}
	file := File{Path: path, Statements: make([]Statement, 0, len(tree.GetStmts()))}
	for _, raw := range tree.GetStmts() {
		start := skipBlank(sql, int(raw.GetStmtLocation()))
		file.Statements = append(file.Statements, Statement{
			Node: raw.GetStmt(),
			Line: 1 + strings.Count(sql[:start], "\n"),
		})
	}
	return file, nil
}

// skipBlank avance jusqu'au premier caractère utile : l'analyseur fait commencer une instruction
// juste après le « ; » de la précédente, espaces et commentaires compris.
func skipBlank(sql string, pos int) int {
	for pos < len(sql) {
		rest := sql[pos:]
		switch {
		case rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n' || rest[0] == '\r':
			pos++
		case strings.HasPrefix(rest, "--"):
			end := strings.IndexByte(rest, '\n')
			if end < 0 {
				return len(sql)
			}
			pos += end + 1
		case strings.HasPrefix(rest, "/*"):
			end := strings.Index(rest, "*/")
			if end < 0 {
				return len(sql)
			}
			pos += end + 2
		default:
			return pos
		}
	}
	return pos
}
