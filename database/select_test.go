package database

import (
	"errors"
	"slices"
	"testing"
)

func newCitiesTable(t *testing.T) (*Database, *Table) {
	t.Helper()
	db := NewDatabase()
	tbl, err := db.CreateTable("users", []Column{
		{Name: "id", Type: TypeInt, PrimaryKey: true},
		{Name: "city", Type: TypeString},
		{Name: "age", Type: TypeInt},
	})
	if err != nil {
		t.Fatal(err)
	}
	rows := []map[string]Value{
		{"city": StringValue("Paris"), "age": IntValue(20)},
		{"city": StringValue("Lyon"), "age": IntValue(35)},
		{"city": StringValue("Paris"), "age": IntValue(41)},
		{"age": IntValue(35)},
		{"city": StringValue("Nice")},
	}
	for _, r := range rows {
		if _, err := db.InsertRow("users", r); err != nil {
			t.Fatal(err)
		}
	}
	return db, tbl
}

func ids(rows []Row) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r[0].Int
	}
	slices.Sort(out)
	return out
}

var selectStrategies = append([]struct {
	name string
	new  func() Index
}{{"FullScan", nil}}, indexImpls...)

func withStrategy(t *testing.T, tbl *Table, col string, newIdx func() Index) {
	t.Helper()
	delete(tbl.indexes, col)
	if newIdx != nil {
		if err := tbl.CreateIndex(col, newIdx()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSelectValuesAllStrategies(t *testing.T) {
	for _, s := range selectStrategies {
		t.Run(s.name, func(t *testing.T) {
			_, tbl := newCitiesTable(t)
			withStrategy(t, tbl, "city", s.new)
			withStrategy(t, tbl, "age", s.new)

			cases := []struct {
				col  string
				v    Value
				want []int64
			}{
				{"city", StringValue("Paris"), []int64{1, 3}},
				{"city", StringValue("Lyon"), []int64{2}},
				{"city", StringValue("Marseille"), []int64{}},
				{"city", NullValue(), []int64{4}},
				{"age", IntValue(35), []int64{2, 4}},
				{"age", NullValue(), []int64{5}},

				{"age", StringValue("35"), []int64{}},

				{"age", Value{Type: TypeInt, Int: 20, Str: "parasite"}, []int64{1}},

				{"city", Value{Null: true, Str: "x", Type: TypeString}, []int64{4}},
			}
			for _, c := range cases {
				rows, err := tbl.SelectValues(c.col, c.v)
				if err != nil {
					t.Fatalf("SelectValues(%s, %+v) : %v", c.col, c.v, err)
				}
				if got := ids(rows); !slices.Equal(got, c.want) {
					t.Errorf("SelectValues(%s, %+v) = ids %v, attendu %v", c.col, c.v, got, c.want)
				}
			}
		})
	}
}

func TestBaselineSelectValuesMissedNonNormalizedValue(t *testing.T) {
	_, tbl := newCitiesTable(t)
	v := Value{Type: TypeInt, Int: 20, Str: "parasite"}
	old, _ := baselineSelectValues(tbl, "age", v)
	if len(old) != 0 {
		t.Skip("l'ancienne version trouve désormais la valeur : test de régression obsolète")
	}
	cur, _ := tbl.SelectValues("age", v)
	if len(cur) != 1 {
		t.Errorf("SelectValues corrigé = %d lignes, attendu 1", len(cur))
	}
}

func TestSelectValuesErrors(t *testing.T) {
	db, tbl := newCitiesTable(t)
	if _, err := tbl.SelectValues("country", StringValue("FR")); !errors.Is(err, ErrUnknownColumn) {
		t.Errorf("colonne inconnue : err = %v, attendu ErrUnknownColumn", err)
	}
	if err := tbl.CreateIndex("country", NewHashIndex()); !errors.Is(err, ErrUnknownColumn) {
		t.Errorf("CreateIndex colonne inconnue : err = %v, attendu ErrUnknownColumn", err)
	}
	if err := db.CreateIndex("nope", "city", NewHashIndex()); !errors.Is(err, ErrTableNotFound) {
		t.Errorf("CreateIndex table inconnue : err = %v, attendu ErrTableNotFound", err)
	}
	if err := tbl.CreateIndex("city", nil); err == nil {
		t.Error("CreateIndex avec un index nil devrait échouer")
	}
	if _, ok := tbl.indexes["country"]; ok {
		t.Error("un CreateIndex refusé ne doit pas enregistrer d'index")
	}
}

func TestSelectValuesReturnsIndependentCopies(t *testing.T) {
	for _, s := range selectStrategies {
		t.Run(s.name, func(t *testing.T) {
			_, tbl := newCitiesTable(t)
			withStrategy(t, tbl, "city", s.new)

			rows, _ := tbl.SelectValues("city", StringValue("Paris"))
			if len(rows) != 2 {
				t.Fatalf("attendu 2 lignes, reçu %d", len(rows))
			}
			slices.SortFunc(rows, func(a, b Row) int { return int(a[0].Int - b[0].Int) })
			second := slices.Clone(rows[1])

			rows[0][1] = StringValue("Hacked")
			rows[0] = append(rows[0], IntValue(999))

			if !slices.Equal(rows[1], second) {
				t.Errorf("append sur rows[0] a modifié rows[1] : %v", rows[1])
			}
			again, _ := tbl.SelectValues("city", StringValue("Paris"))
			if len(again) != 2 {
				t.Fatalf("la table a été modifiée : %d lignes Paris", len(again))
			}
			if hacked, _ := tbl.SelectValues("city", StringValue("Hacked")); len(hacked) != 0 {
				t.Error("la modification d'une copie a atteint la table")
			}
		})
	}
}

func TestSelectValuesIgnoresOutOfRangeRowIDs(t *testing.T) {
	_, tbl := newCitiesTable(t)
	tbl.indexes["city"] = stubIndex{-1, 0, 99}
	rows, err := tbl.SelectValues("city", StringValue("Paris"))
	if err != nil || len(rows) != 1 || rows[0][0].Int != 1 {
		t.Errorf("SelectValues = %v, %v ; attendu la seule ligne d'id 1", rows, err)
	}
}

type stubIndex []int

func (s stubIndex) Add(Value, int)     {}
func (s stubIndex) Lookup(Value) []int { return s }

func TestSelectRange(t *testing.T) {
	for _, s := range selectStrategies {
		t.Run(s.name, func(t *testing.T) {
			_, tbl := newCitiesTable(t)
			withStrategy(t, tbl, "age", s.new)
			withStrategy(t, tbl, "city", s.new)

			cases := []struct {
				col    string
				lo, hi Value
				want   []int64
			}{
				{"age", IntValue(30), IntValue(40), []int64{2, 4}},
				{"age", IntValue(20), IntValue(41), []int64{1, 2, 3, 4}},
				{"age", IntValue(50), IntValue(60), []int64{}},
				{"age", IntValue(40), IntValue(30), []int64{}},
				{"city", StringValue("L"), StringValue("O"), []int64{2, 5}},
			}
			for _, c := range cases {
				rows, err := tbl.SelectRange(c.col, c.lo, c.hi)
				if err != nil {
					t.Fatalf("SelectRange(%s) : %v", c.col, err)
				}
				if got := ids(rows); !slices.Equal(got, c.want) {
					t.Errorf("SelectRange(%s, %+v, %+v) = %v, attendu %v", c.col, c.lo, c.hi, got, c.want)
				}
			}
		})
	}
}

func TestSelectRangeErrors(t *testing.T) {
	_, tbl := newCitiesTable(t)
	bad := []struct {
		col    string
		lo, hi Value
	}{
		{"nope", IntValue(1), IntValue(2)},
		{"age", NullValue(), IntValue(2)},
		{"age", IntValue(1), StringValue("2")},
		{"city", IntValue(1), IntValue(2)},
	}
	for _, b := range bad {
		if _, err := tbl.SelectRange(b.col, b.lo, b.hi); err == nil {
			t.Errorf("SelectRange(%s, %+v, %+v) : erreur attendue", b.col, b.lo, b.hi)
		}
	}
}
