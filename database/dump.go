// Ce fichier fournit un affichage texte des tables et de la base, utile pour
// inspecter le contenu pendant le développement (cmd/explore, tests manuels).
// Ce n'est pas une fonctionnalité du moteur à proprement parler.

package database

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Dump renvoie une représentation texte de la table (schéma + lignes),
// pratique pour l'inspecter pendant le développement.
func (t *Table) Dump() string {
	headers := make([]string, len(t.Columns))
	widths := make([]int, len(t.Columns))
	for i, c := range t.Columns {
		headers[i] = c.Name
		widths[i] = len(c.Name)
	}

	cells := make([][]string, len(t.rows))
	for r, row := range t.rows {
		cells[r] = make([]string, len(row))
		for i, v := range row {
			s := valueString(v)
			cells[r][i] = s
			if len(s) > widths[i] {
				widths[i] = len(s)
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Table %q (%d ligne(s))\n", t.Name, len(t.rows))
	writeDumpRow(&b, headers, widths)
	for _, w := range widths {
		b.WriteString("-" + strings.Repeat("-", w) + "-+")
	}
	b.WriteString("\n")
	for _, row := range cells {
		writeDumpRow(&b, row, widths)
	}
	return b.String()
}

// Dump renvoie une représentation texte de toutes les tables de la base,
// dans l'ordre alphabétique de leur nom.
func (db *Database) Dump() string {
	names := make([]string, 0, len(db.tables))
	for name := range db.tables {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, name := range names {
		b.WriteString(db.tables[name].Dump())
		b.WriteString("\n")
	}
	return b.String()
}

func writeDumpRow(b *strings.Builder, cells []string, widths []int) {
	for i, c := range cells {
		b.WriteString(" " + c + strings.Repeat(" ", widths[i]-len(c)) + " |")
	}
	b.WriteString("\n")
}

func valueString(v Value) string {
	if v.Null {
		return "NULL"
	}
	switch v.Type {
	case TypeInt:
		return strconv.FormatInt(v.Int, 10)
	case TypeString:
		return v.Str
	default:
		return "?"
	}
}
