package migration

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Find remplace chaque répertoire par les migrations qu'il contient, dans l'ordre où elles s'appliquent, et
// garde les fichiers tels quels. Un répertoire sans migration est une erreur : une CI qui vérifie le mauvais
// chemin ne doit pas être verte.
func Find(paths []string) ([]string, error) {
	var found []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			found = append(found, path)
			continue
		}
		inside, err := findIn(path)
		if err != nil {
			return nil, err
		}
		if len(inside) == 0 {
			return nil, fmt.Errorf("%s : aucune migration .sql dans ce répertoire", path)
		}
		found = append(found, inside...)
	}
	return found, nil
}

// findIn parcourt aussi les sous-répertoires : certains outils en font un par migration. Il écarte les
// fichiers .down.sql, qui défont une migration et ne s'appliquent pas à la suite des autres.
func findIn(dir string) ([]string, error) {
	var found []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".sql") && !strings.HasSuffix(path, ".down.sql") {
			found = append(found, path)
		}
		return nil
	})
	slices.SortFunc(found, compareNumbered)
	return found, err
}

// compareNumbered compare deux chemins en lisant les suites de chiffres comme des nombres : 2_b.sql passe
// avant 10_a.sql, ce que l'ordre alphabétique inverse.
func compareNumbered(a, b string) int {
	restA, restB := a, b
	for restA != "" && restB != "" {
		numberA, numberB := leadingDigits(restA), leadingDigits(restB)
		if numberA == "" || numberB == "" {
			if restA[0] != restB[0] {
				return cmp.Compare(restA[0], restB[0])
			}
			restA, restB = restA[1:], restB[1:]
			continue
		}
		// Sans zéros devant, le nombre le plus long est le plus grand : aucun risque de dépassement.
		valueA, valueB := strings.TrimLeft(numberA, "0"), strings.TrimLeft(numberB, "0")
		if order := cmp.Or(cmp.Compare(len(valueA), len(valueB)), cmp.Compare(valueA, valueB)); order != 0 {
			return order
		}
		restA, restB = restA[len(numberA):], restB[len(numberB):]
	}
	return cmp.Or(cmp.Compare(len(restA), len(restB)), cmp.Compare(a, b))
}

func leadingDigits(s string) string {
	return s[:len(s)-len(strings.TrimLeft(s, "0123456789"))]
}
