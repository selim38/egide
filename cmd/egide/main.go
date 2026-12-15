// Commande egide : vérifie des migrations PostgreSQL avant qu'elles n'atteignent la production.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/selim38/egide/internal/lint"
	"github.com/selim38/egide/internal/migration"
	"github.com/selim38/egide/internal/report"
	"github.com/selim38/egide/internal/rule"
)

// Codes de sortie : une CI doit distinguer « migration dangereuse » de « Égide n'a pas pu lire ».
const (
	exitOK       = 0
	exitFindings = 1
	exitError    = 2
)

const usage = `Usage : egide <migration.sql>...

Vérifie des migrations PostgreSQL et signale celles qui bloqueraient la production.

Pour accepter un risque, écrire au-dessus de l'instruction :
  -- egide:ignore <règle> <raison>

Codes de sortie : 0 rien à signaler, 1 au moins un problème, 2 fichier illisible ou SQL invalide.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprint(stderr, usage)
		return exitError
	}

	var findings []lint.Finding
	for _, path := range args {
		sql, err := os.ReadFile(path)
		if err != nil {
			return fail(stderr, err)
		}
		file, err := migration.Parse(path, string(sql))
		if err != nil {
			return fail(stderr, err)
		}
		findings = append(findings, lint.Run(file, rule.All())...)
	}

	if err := report.Text(stdout, findings, len(args)); err != nil {
		return fail(stderr, err)
	}
	if len(findings) > 0 {
		return exitFindings
	}
	return exitOK
}

// fail affiche l'erreur et renvoie le code correspondant. Si la sortie d'erreur elle-même est
// fermée, il n'y a plus personne à prévenir.
func fail(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintf(stderr, "egide : %v\n", err)
	return exitError
}
