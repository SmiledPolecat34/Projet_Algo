// Petite démo interactive Create/Read pour l'oral.
//
// Le moteur database/ est volontairement append-only (pas d'Update ni de
// Delete, voir database/doc.go) : cette démo ne couvre donc que la création
// de table (faite à l'avance) et les deux opérations réellement supportées :
//   - Create : InsertRow
//   - Read   : SelectValues, SelectRange, Dump
//
// Utilisation : go run ./cmd/crud
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	database "Projet_Algo/database"
)

func main() {
	db := database.NewDatabase()
	mustCreate(db, "artists", []database.Column{
		{Name: "id", Type: database.TypeInt, PrimaryKey: true},
		{Name: "name", Type: database.TypeString, NotNull: true},
	})
	mustCreate(db, "albums", []database.Column{
		{Name: "id", Type: database.TypeInt, PrimaryKey: true},
		{Name: "name", Type: database.TypeString, NotNull: true},
		{Name: "artist_id", Type: database.TypeInt, NotNull: true, References: "artists"},
		{Name: "annee_sortie", Type: database.TypeInt, NotNull: true},
	})

	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(`
--- RapDB : démo CRUD (Create / Read) ---
1. Ajouter un artiste            (Create)
2. Ajouter un album              (Create)
3. Afficher toute la base        (Read)
4. Rechercher un artiste par nom (Read)
5. Rechercher un album par titre (Read)
6. Rechercher des albums entre deux années (Read)
0. Quitter
> `)
		switch readLine(in) {
		case "1":
			addArtist(db, in)
		case "2":
			addAlbum(db, in)
		case "3":
			fmt.Print(db.Dump())
		case "4":
			searchArtistByName(db, in)
		case "5":
			searchAlbumByTitle(db, in)
		case "6":
			searchAlbumsByYearRange(db, in)
		case "0":
			return
		default:
			fmt.Println("Choix invalide.")
		}
	}
}

func addArtist(db *database.Database, in *bufio.Reader) {
	fmt.Print("Nom de l'artiste : ")
	name := readLine(in)
	id, err := db.InsertRow("artists", map[string]database.Value{
		"name": database.StringValue(name),
	})
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	fmt.Printf("Artiste créé avec id = %d\n", id)
}

func addAlbum(db *database.Database, in *bufio.Reader) {
	fmt.Print("Titre de l'album : ")
	name := readLine(in)
	fmt.Print("Id de l'artiste : ")
	artistID, ok := readInt(in)
	if !ok {
		return
	}
	fmt.Print("Année de sortie : ")
	year, ok := readInt(in)
	if !ok {
		return
	}
	id, err := db.InsertRow("albums", map[string]database.Value{
		"name":         database.StringValue(name),
		"artist_id":    database.IntValue(artistID),
		"annee_sortie": database.IntValue(year),
	})
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	fmt.Printf("Album créé avec id = %d\n", id)
}

func searchArtistByName(db *database.Database, in *bufio.Reader) {
	fmt.Print("Nom de l'artiste recherché : ")
	name := readLine(in)
	tbl, _ := db.GetTable("artists")
	rows, err := tbl.SelectValues("name", database.StringValue(name))
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	printRows(tbl, rows)
}

func searchAlbumByTitle(db *database.Database, in *bufio.Reader) {
	fmt.Print("Titre de l'album recherché : ")
	title := readLine(in)
	tbl, _ := db.GetTable("albums")
	rows, err := tbl.SelectValues("name", database.StringValue(title))
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	printRows(tbl, rows)
}

func searchAlbumsByYearRange(db *database.Database, in *bufio.Reader) {
	fmt.Print("Borne basse (année) : ")
	lo, ok := readInt(in)
	if !ok {
		return
	}
	fmt.Print("Borne haute (année) : ")
	hi, ok := readInt(in)
	if !ok {
		return
	}
	tbl, _ := db.GetTable("albums")
	rows, err := tbl.SelectRange("annee_sortie", database.IntValue(lo), database.IntValue(hi))
	if err != nil {
		fmt.Println("Erreur :", err)
		return
	}
	printRows(tbl, rows)
}

func printRows(tbl *database.Table, rows []database.Row) {
	if len(rows) == 0 {
		fmt.Println("Aucun résultat.")
		return
	}
	fmt.Printf("%d résultat(s) :\n", len(rows))
	for _, r := range rows {
		parts := make([]string, len(r))
		for i, v := range r {
			parts[i] = fmt.Sprintf("%s=%s", tbl.Columns[i].Name, valueText(v))
		}
		fmt.Println("  " + strings.Join(parts, ", "))
	}
}

func valueText(v database.Value) string {
	if v.Null {
		return "NULL"
	}
	if v.Type == database.TypeInt {
		return strconv.FormatInt(v.Int, 10)
	}
	return v.Str
}

func mustCreate(db *database.Database, name string, cols []database.Column) {
	if _, err := db.CreateTable(name, cols); err != nil {
		panic(err)
	}
}

func readLine(in *bufio.Reader) string {
	line, _ := in.ReadString('\n')
	return strings.TrimSpace(line)
}

func readInt(in *bufio.Reader) (int64, bool) {
	n, err := strconv.ParseInt(readLine(in), 10, 64)
	if err != nil {
		fmt.Println("Entier invalide.")
		return 0, false
	}
	return n, true
}
