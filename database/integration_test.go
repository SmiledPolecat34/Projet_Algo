package database

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func rapSchema(t *testing.T) *Database {
	t.Helper()
	db := NewDatabase()
	mustCreate := func(name string, cols []Column) {
		if _, err := db.CreateTable(name, cols); err != nil {
			t.Fatalf("CreateTable(%s) : %v", name, err)
		}
	}
	mustCreate("artists", []Column{
		{Name: "id", Type: TypeInt, PrimaryKey: true},
		{Name: "name", Type: TypeString, NotNull: true},
	})
	mustCreate("labels", []Column{
		{Name: "id", Type: TypeInt, PrimaryKey: true},
		{Name: "name", Type: TypeString, NotNull: true},
		{Name: "annee_creation", Type: TypeInt, NotNull: true},
	})
	mustCreate("albums", []Column{
		{Name: "id", Type: TypeInt, PrimaryKey: true},
		{Name: "name", Type: TypeString, NotNull: true},
		{Name: "cover", Type: TypeString},
		{Name: "artist_id", Type: TypeInt, NotNull: true, References: "artists"},
		{Name: "annee_sortie", Type: TypeInt, NotNull: true},
		{Name: "label_id", Type: TypeInt, References: "labels"},
	})
	return db
}

func TestIntegrationDocScenario(t *testing.T) {
	db := rapSchema(t)

	artistID, err := db.InsertRow("artists", map[string]Value{"name": StringValue("PNL")})
	if err != nil {
		t.Fatal(err)
	}
	labelID, err := db.InsertRow("labels", map[string]Value{
		"name": StringValue("QLF Records"), "annee_creation": IntValue(2014),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := db.CreateIndex("albums", "artist_id", NewHashIndex()); err != nil {
		t.Fatal(err)
	}

	albums := []struct {
		name  string
		annee int64
		label bool
	}{
		{"Que la famille", 2015, true},
		{"Le monde Chico", 2015, true},
		{"Dans la légende", 2016, true},
		{"Deux frères", 2019, false},
	}
	for _, a := range albums {
		v := map[string]Value{
			"name":         StringValue(a.name),
			"artist_id":    IntValue(artistID),
			"annee_sortie": IntValue(a.annee),
		}
		if a.label {
			v["label_id"] = IntValue(labelID)
		}
		if _, err := db.InsertRow("albums", v); err != nil {
			t.Fatalf("InsertRow(%s) : %v", a.name, err)
		}
	}

	refused := []struct {
		v    map[string]Value
		want error
	}{
		{map[string]Value{"name": StringValue("X"), "artist_id": IntValue(42), "annee_sortie": IntValue(2020)}, ErrForeignKeyViolation},
		{map[string]Value{"name": StringValue("X"), "artist_id": IntValue(artistID)}, ErrNotNullViolation},
		{map[string]Value{"name": StringValue("X"), "artist_id": IntValue(artistID), "annee_sortie": StringValue("2020")}, ErrTypeMismatch},
	}
	for _, r := range refused {
		if _, err := db.InsertRow("albums", r.v); !errors.Is(err, r.want) {
			t.Errorf("InsertRow refusée : err = %v, attendu %v", err, r.want)
		}
	}

	albumsTbl, _ := db.GetTable("albums")
	if albumsTbl.RowCount() != len(albums) {
		t.Fatalf("RowCount = %d, attendu %d", albumsTbl.RowCount(), len(albums))
	}

	if err := db.CreateIndex("albums", "annee_sortie", NewSortedIndex()); err != nil {
		t.Fatal(err)
	}

	byArtist, _ := albumsTbl.SelectValues("artist_id", IntValue(artistID))
	if len(byArtist) != len(albums) {
		t.Errorf("albums de PNL : %d, attendu %d", len(byArtist), len(albums))
	}
	in2015, _ := albumsTbl.SelectValues("annee_sortie", IntValue(2015))
	if got := ids(in2015); !slices.Equal(got, []int64{1, 2}) {
		t.Errorf("albums de 2015 : ids %v, attendu [1 2]", got)
	}
	period, _ := albumsTbl.SelectRange("annee_sortie", IntValue(2016), IntValue(2020))
	if got := ids(period); !slices.Equal(got, []int64{3, 4}) {
		t.Errorf("albums 2016-2020 : ids %v, attendu [3 4]", got)
	}
	noLabel, _ := albumsTbl.SelectValues("label_id", NullValue())
	if len(noLabel) != 1 || noLabel[0][1].Str != "Deux frères" {
		t.Errorf("album sans label : %v", noLabel)
	}

	id, err := db.InsertRow("albums", map[string]Value{
		"name": StringValue("Mexico"), "artist_id": IntValue(artistID), "annee_sortie": IntValue(2016),
	})
	if err != nil || id != 5 {
		t.Errorf("InsertRow après refus = (%d, %v), attendu (5, nil)", id, err)
	}
	in2016, _ := albumsTbl.SelectValues("annee_sortie", IntValue(2016))
	if got := ids(in2016); !slices.Equal(got, []int64{3, 5}) {
		t.Errorf("albums de 2016 après ajout : ids %v, attendu [3 5]", got)
	}
}

func loadRandomAlbums(t *testing.T, db *Database, rng *rand.Rand, n int) (accepted int) {
	t.Helper()
	for i := 0; i < 50; i++ {
		if _, err := db.InsertRow("artists", map[string]Value{"name": StringValue(fmt.Sprintf("artist_%d", i))}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 8; i++ {
		if _, err := db.InsertRow("labels", map[string]Value{
			"name": StringValue(fmt.Sprintf("label_%d", i)), "annee_creation": IntValue(int64(1990 + i)),
		}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < n; i++ {
		v := map[string]Value{
			"name":         StringValue(fmt.Sprintf("album_%d", rng.IntN(n/2+1))),
			"artist_id":    IntValue(int64(1 + rng.IntN(50))),
			"annee_sortie": IntValue(int64(1990 + rng.IntN(35))),
		}
		if rng.IntN(3) > 0 {
			v["label_id"] = IntValue(int64(1 + rng.IntN(8)))
		}
		if rng.IntN(4) == 0 {
			v["cover"] = StringValue(fmt.Sprintf("cover_%d.jpg", rng.IntN(20)))
		}
		invalid := rng.IntN(10) == 0
		if invalid {
			v["artist_id"] = IntValue(int64(51 + rng.IntN(10)))
		}
		_, err := db.InsertRow("albums", v)
		switch {
		case invalid && !errors.Is(err, ErrForeignKeyViolation):
			t.Fatalf("insertion invalide acceptée ou mauvaise erreur : %v", err)
		case !invalid && err != nil:
			t.Fatalf("insertion valide refusée : %v", err)
		case !invalid:
			accepted++
		}
	}
	return accepted
}

func TestIntegrationAllStrategiesAgree(t *testing.T) {
	const n = 3000
	columns := []string{"id", "name", "cover", "artist_id", "annee_sortie", "label_id"}

	oracleDB := rapSchema(t)
	accepted := loadRandomAlbums(t, oracleDB, rand.New(rand.NewPCG(2026, 1)), n)
	oracle, _ := oracleDB.GetTable("albums")
	if oracle.RowCount() != accepted {
		t.Fatalf("RowCount = %d, attendu %d (les refus ne doivent rien insérer)", oracle.RowCount(), accepted)
	}

	probes := map[string][]Value{}
	for _, col := range columns {
		pos, _ := oracle.ColumnIndex(col)
		seen := map[Value]bool{NullValue(): true, IntValue(-1): true, StringValue("absent"): true}
		for _, r := range oracle.rows {
			seen[r[pos]] = true
		}
		for v := range seen {
			probes[col] = append(probes[col], v)
		}
	}

	for _, impl := range indexImpls {
		for _, when := range []string{"avant", "après"} {
			t.Run(impl.name+"/index_"+when+"_insertions", func(t *testing.T) {
				db := rapSchema(t)
				tbl, _ := db.GetTable("albums")
				if when == "avant" {
					for _, col := range columns {
						if err := tbl.CreateIndex(col, impl.new()); err != nil {
							t.Fatal(err)
						}
					}
				}
				loadRandomAlbums(t, db, rand.New(rand.NewPCG(2026, 1)), n)
				if when == "après" {
					for _, col := range columns {
						if err := tbl.CreateIndex(col, impl.new()); err != nil {
							t.Fatal(err)
						}
					}
				}

				for _, col := range columns {
					for _, v := range probes[col] {
						want, _ := oracle.SelectValues(col, v)
						got, err := tbl.SelectValues(col, v)
						if err != nil {
							t.Fatal(err)
						}
						if !sameRows(got, want) {
							t.Fatalf("SelectValues(%s, %+v) : %d lignes, attendu %d", col, v, len(got), len(want))
						}
					}
				}

				rng := rand.New(rand.NewPCG(7, 7))
				for i := 0; i < 50; i++ {
					lo := int64(1985 + rng.IntN(45))
					hi := lo + int64(rng.IntN(10))
					want, _ := oracle.SelectRange("annee_sortie", IntValue(lo), IntValue(hi))
					got, _ := tbl.SelectRange("annee_sortie", IntValue(lo), IntValue(hi))
					if !sameRows(got, want) {
						t.Fatalf("SelectRange(%d, %d) : %d lignes, attendu %d", lo, hi, len(got), len(want))
					}
				}
			})
		}
	}
}

func sameRows(a, b []Row) bool {
	if len(a) != len(b) {
		return false
	}
	byID := func(x, y Row) int { return int(x[0].Int - y[0].Int) }
	a, b = slices.Clone(a), slices.Clone(b)
	slices.SortFunc(a, byID)
	slices.SortFunc(b, byID)
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

func TestIntegrationOptimizedMatchesBaseline(t *testing.T) {
	db := rapSchema(t)
	loadRandomAlbums(t, db, rand.New(rand.NewPCG(1, 2)), 2000)
	tbl, _ := db.GetTable("albums")

	for _, withIndex := range []bool{false, true} {
		delete(tbl.indexes, "artist_id")
		if withIndex {
			if err := tbl.CreateIndex("artist_id", NewHashIndex()); err != nil {
				t.Fatal(err)
			}
		}
		for a := int64(0); a <= 51; a++ {
			want, _ := baselineSelectValues(tbl, "artist_id", IntValue(a))
			got, _ := tbl.SelectValues("artist_id", IntValue(a))
			if !sameRows(got, want) {
				t.Fatalf("index=%v artist_id=%d : %d lignes, attendu %d", withIndex, a, len(got), len(want))
			}
		}
	}
}
