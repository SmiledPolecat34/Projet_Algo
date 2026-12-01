// Petit programme d'exemple : crée une base, insère quelques lignes, et
// affiche le contenu avec Database.Dump(). Sert à consulter la base « à la
// main » pendant le développement.
//
// Utilisation : go run ./cmd/explore
package main

import (
	"fmt"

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

	artistID, err := db.InsertRow("artists", map[string]database.Value{
		"name": database.StringValue("PNL"),
	})
	must(err)

	must2(db.InsertRow("albums", map[string]database.Value{
		"name":         database.StringValue("Dans la légende"),
		"artist_id":    database.IntValue(artistID),
		"annee_sortie": database.IntValue(2016),
	}))
	must2(db.InsertRow("albums", map[string]database.Value{
		"name":         database.StringValue("Deux frères"),
		"artist_id":    database.IntValue(artistID),
		"annee_sortie": database.IntValue(2019),
	}))

	fmt.Print(db.Dump())
}

func mustCreate(db *database.Database, name string, cols []database.Column) {
	if _, err := db.CreateTable(name, cols); err != nil {
		panic(err)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func must2(_ int64, err error) {
	must(err)
}
