// Commande egide : vérifie des migrations PostgreSQL avant qu'elles n'atteignent la production.
package main

import (
	"flag"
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

const usage = `Usage : egide [--format text|json|github] <migration.sql ou répertoire>...

Vérifie des migrations PostgreSQL et signale celles qui bloqueraient la production. Les fichiers sont lus
dans l'ordre donné, ceux d'un répertoire dans l'ordre de leurs numéros.

Pour accepter un risque, écrire au-dessus de l'instruction :
  -- egide:ignore <règle> <raison>

Codes de sortie : 0 rien à signaler, 1 au moins un problème, 2 fichier illisible ou SQL invalide.
`

// formats associe chaque valeur de --format à son rapport.
var formats = map[string]func(io.Writer, []lint.Finding, int) error{
	"text":   report.Text,
	"json":   report.JSON,
	"github": report.GitHub,
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("egide", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = fmt.Fprint(stderr, usage) }
	format := flags.String("format", "text", "")
	if err := flags.Parse(args); err != nil {
		return exitError // flag a déjà affiché l'erreur et l'usage
	}
	write, ok := formats[*format]
	if !ok {
		return fail(stderr, fmt.Errorf("format inconnu %q (connus : text, json, github)", *format))
	}
	if flags.NArg() == 0 {
		flags.Usage()
		return exitError
	}
	paths, err := migration.Find(flags.Args())
	if err != nil {
		return fail(stderr, err)
	}

	files := make([]migration.File, 0, len(paths))
	for _, path := range paths {
		sql, err := os.ReadFile(path)
		if err != nil {
			return fail(stderr, err)
		}
		file, err := migration.Parse(path, string(sql))
		if err != nil {
			return fail(stderr, err)
		}
		files = append(files, file)
	}

	findings := lint.Run(files, rule.All())
	if err := write(stdout, findings, len(files)); err != nil {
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
