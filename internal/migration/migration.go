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
	// Comments sont les commentaires « -- » placés au-dessus de l'instruction, depuis la fin de
	// la précédente. L'arbre syntaxique ne les contient pas : c'est ici qu'on les garde.
	Comments []Comment
}

// Comment est un commentaire « -- » seul sur sa ligne.
type Comment struct {
	Text string // sans le « -- » ni les espaces autour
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
		start, comments := skipBlank(sql, int(raw.GetStmtLocation()))
		file.Statements = append(file.Statements, Statement{
			Node:     raw.GetStmt(),
			Line:     lineAt(sql, start),
			Comments: comments,
		})
	}
	return file, nil
}

// skipBlank avance jusqu'au premier caractère utile : l'analyseur fait commencer une instruction
// juste après le « ; » de la précédente, espaces et commentaires compris. Il renvoie au passage
// les commentaires « -- » seuls sur leur ligne. Celui qui termine la ligne de l'instruction
// précédente parle d'elle, pas de la suivante : il n'est pas retenu.
func skipBlank(sql string, pos int) (int, []Comment) {
	var comments []Comment
	ownLine := pos == 0
	for pos < len(sql) {
		rest := sql[pos:]
		switch {
		case rest[0] == '\n':
			ownLine = true
			pos++
		case rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r':
			pos++
		case strings.HasPrefix(rest, "--"):
			end := strings.IndexByte(rest, '\n')
			if end < 0 {
				end = len(rest)
			}
			if ownLine {
				comments = append(comments, Comment{Text: strings.TrimSpace(rest[2:end]), Line: lineAt(sql, pos)})
			}
			pos += end
		case strings.HasPrefix(rest, "/*"):
			end := strings.Index(rest, "*/")
			if end < 0 {
				return len(sql), comments
			}
			ownLine = false
			pos += end + 2
		default:
			return pos, comments
		}
	}
	return pos, comments
}

// lineAt renvoie le numéro de ligne, à partir de 1, du caractère à la position donnée.
func lineAt(sql string, pos int) int {
	return 1 + strings.Count(sql[:pos], "\n")
}
