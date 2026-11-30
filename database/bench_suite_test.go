package database

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

const (
	benchGenres    = 20
	benchDurations = 1_000_000
	benchRangeSpan = 999
	benchProbes    = 1024
)

func benchSizes(b *testing.B) []int {
	spec := os.Getenv("RAPDB_BENCH_SIZES")
	if spec == "" {
		spec = "1000,10000,100000,1000000"
	}
	var sizes []int
	for _, s := range strings.Split(spec, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil || n <= 0 {
			b.Fatalf("RAPDB_BENCH_SIZES invalide : %q", spec)
		}
		sizes = append(sizes, n)
	}
	return sizes
}

var benchStructures = []struct {
	name string
	new  func() Index
}{
	{"FullScan", nil},
	{"HashIndex", func() Index { return NewHashIndex() }},
	{"SortedIndex", func() Index { return NewSortedIndex() }},
	{"LinkedListIndex", func() Index { return NewLinkedListIndex() }},
}

type benchData struct {
	titles    []string
	genres    []string
	durations []int64
}

var benchDataCache = map[int]*benchData{}

func getBenchData(n int) *benchData {
	if d, ok := benchDataCache[n]; ok {
		return d
	}
	rng := rand.New(rand.NewPCG(42, uint64(n)))
	d := &benchData{
		titles:    make([]string, n),
		genres:    make([]string, n),
		durations: make([]int64, n),
	}
	for i := 0; i < n; i++ {

		d.titles[i] = fmt.Sprintf("t%08x_%d", rng.Uint32(), i)
		d.genres[i] = fmt.Sprintf("genre_%02d", rng.IntN(benchGenres))
		d.durations[i] = rng.Int64N(benchDurations)
	}
	benchDataCache[n] = d
	return d
}

func newTracksTable(b *testing.B) (*Database, *Table) {
	db := NewDatabase()
	t, err := db.CreateTable("tracks", []Column{
		{Name: "id", Type: TypeInt, PrimaryKey: true},
		{Name: "title", Type: TypeString, NotNull: true},
		{Name: "genre", Type: TypeString, NotNull: true},
		{Name: "duration", Type: TypeInt, NotNull: true},
	})
	if err != nil {
		b.Fatal(err)
	}
	return db, t
}

func loadTracks(b *testing.B, db *Database, d *benchData) {
	row := make(map[string]Value, 3)
	for i := range d.titles {
		row["title"] = StringValue(d.titles[i])
		row["genre"] = StringValue(d.genres[i])
		row["duration"] = IntValue(d.durations[i])
		if _, err := db.InsertRow("tracks", row); err != nil {
			b.Fatal(err)
		}
	}
}

type benchFixture struct {
	db      *Database
	t       *Table
	d       *benchData
	indexes map[string]Index
}

var fixtureCache = map[int]*benchFixture{}

func getFixture(b *testing.B, n int) *benchFixture {
	if f, ok := fixtureCache[n]; ok {
		return f
	}
	d := getBenchData(n)
	db, t := newTracksTable(b)
	loadTracks(b, db, d)
	f := &benchFixture{db: db, t: t, d: d, indexes: map[string]Index{}}
	fixtureCache[n] = f
	return f
}

func (f *benchFixture) use(b *testing.B, col, structure string, newIdx func() Index) {
	delete(f.t.indexes, col)
	if newIdx == nil {
		return
	}
	key := col + "/" + structure
	idx, ok := f.indexes[key]
	if !ok {
		idx = newIdx()
		if err := f.t.CreateIndex(col, idx); err != nil {
			b.Fatal(err)
		}
		idx.Lookup(NullValue())
		f.indexes[key] = idx
	}
	f.t.indexes[col] = idx
}

func (f *benchFixture) probes(col string) []Value {
	rng := rand.New(rand.NewPCG(7, uint64(len(f.d.titles))))
	out := make([]Value, benchProbes)
	for i := range out {
		r := rng.IntN(len(f.d.titles))
		switch col {
		case "title":
			out[i] = StringValue(f.d.titles[r])
		case "genre":
			out[i] = StringValue(f.d.genres[r])
		default:
			out[i] = IntValue(f.d.durations[r])
		}
	}
	return out
}

func sizeName(n int) string { return "n=" + strconv.Itoa(n) }

func BenchmarkInsert(b *testing.B) {
	structures := append(benchStructures[:len(benchStructures):len(benchStructures)],
		struct {
			name string
			new  func() Index
		}{"HashIndex_v0", func() Index { return newBaselineHashIndex() }})
	for _, s := range structures {
		name := s.name
		if s.new == nil {
			name = "NoIndex"
		}
		for _, n := range benchSizes(b) {
			d := getBenchData(n)
			b.Run(name+"/"+sizeName(n), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					db, t := newTracksTable(b)
					if s.new != nil {
						if err := t.CreateIndex("title", s.new()); err != nil {
							b.Fatal(err)
						}
					}
					b.StartTimer()
					loadTracks(b, db, d)
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*n), "ns/row")
			})
		}
	}
}

func BenchmarkBuildIndex(b *testing.B) {
	for _, s := range benchStructures[1:] {
		for _, n := range benchSizes(b) {
			f := getFixture(b, n)
			b.Run(s.name+"/"+sizeName(n), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					idx := s.new()
					if err := f.t.CreateIndex("title", idx); err != nil {
						b.Fatal(err)
					}
					idx.Lookup(StringValue(f.d.titles[0]))
				}
				delete(f.t.indexes, "title")
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*n), "ns/row")
			})
		}
	}
}

func benchSelect(b *testing.B, col string) {
	for _, s := range benchStructures {
		for _, n := range benchSizes(b) {
			f := getFixture(b, n)
			b.Run(s.name+"/"+sizeName(n), func(b *testing.B) {
				f.use(b, col, s.name, s.new)
				keys := f.probes(col)
				b.ReportAllocs()
				b.ResetTimer()
				var found int
				for i := 0; i < b.N; i++ {
					rows, err := f.t.SelectValues(col, keys[i%benchProbes])
					if err != nil || len(rows) == 0 {
						b.Fatalf("SelectValues : %v, %d lignes", err, len(rows))
					}
					found += len(rows)
				}
				b.ReportMetric(float64(found)/float64(b.N), "rows/op")
			})
		}
	}
}

func BenchmarkSelectUnique(b *testing.B) { benchSelect(b, "title") }

func BenchmarkSelectGenre(b *testing.B) { benchSelect(b, "genre") }

func BenchmarkSelectRange(b *testing.B) {
	for _, s := range benchStructures[:3] {
		for _, n := range benchSizes(b) {
			f := getFixture(b, n)
			b.Run(s.name+"/"+sizeName(n), func(b *testing.B) {
				f.use(b, "duration", s.name, s.new)
				keys := f.probes("duration")
				b.ReportAllocs()
				b.ResetTimer()
				var found int
				for i := 0; i < b.N; i++ {
					lo := keys[i%benchProbes]
					rows, err := f.t.SelectRange("duration", lo, IntValue(lo.Int+benchRangeSpan))
					if err != nil {
						b.Fatal(err)
					}
					found += len(rows)
				}
				b.ReportMetric(float64(found)/float64(b.N), "rows/op")
			})
		}
	}
}

func BenchmarkOptimHashLookup(b *testing.B) {
	variants := []struct {
		name string
		new  func() Index
	}{
		{"v0_HashKey_copie", func() Index { return newBaselineHashIndex() }},
		{"v1_Value_sans_copie", func() Index { return NewHashIndex() }},
	}
	for _, v := range variants {
		for _, n := range benchSizes(b) {
			f := getFixture(b, n)
			b.Run(v.name+"/"+sizeName(n), func(b *testing.B) {
				idx := v.new()
				for rowID, g := range f.d.genres {
					idx.Add(StringValue(g), rowID)
				}
				keys := f.probes("genre")
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if len(idx.Lookup(keys[i%benchProbes])) == 0 {
						b.Fatal("aucun résultat")
					}
				}
			})
		}
	}
}

type selectFunc func(t *Table, col string, v Value) ([]Row, error)

var (
	selectV0 selectFunc = baselineSelectValues
	selectV1 selectFunc = (*Table).SelectValues
)

func benchOptimSelect(b *testing.B, col string, variants []struct {
	name   string
	newIdx func() Index
	sel    selectFunc
}) {
	for _, v := range variants {
		for _, n := range benchSizes(b) {
			f := getFixture(b, n)
			b.Run(v.name+"/"+sizeName(n), func(b *testing.B) {
				delete(f.t.indexes, col)
				if v.newIdx != nil {
					idx := v.newIdx()
					if err := f.t.CreateIndex(col, idx); err != nil {
						b.Fatal(err)
					}
				}
				keys := f.probes(col)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if rows, _ := v.sel(f.t, col, keys[i%benchProbes]); len(rows) == 0 {
						b.Fatal("aucun résultat")
					}
				}
				b.StopTimer()
				delete(f.t.indexes, col)
			})
		}
	}
}

func BenchmarkOptimSelectCopy(b *testing.B) {
	hash := func() Index { return NewHashIndex() }
	benchOptimSelect(b, "genre", []struct {
		name   string
		newIdx func() Index
		sel    selectFunc
	}{
		{"v0_copie_par_ligne", hash, selectV0},
		{"v1_copie_contigue", hash, selectV1},
	})
}

func BenchmarkOptimFullScan(b *testing.B) {
	benchOptimSelect(b, "title", []struct {
		name   string
		newIdx func() Index
		sel    selectFunc
	}{
		{"v0_toHashKey", nil, selectV0},
		{"v1_egalite_directe", nil, selectV1},
	})
}

func BenchmarkOptimEndToEnd(b *testing.B) {
	benchOptimSelect(b, "genre", []struct {
		name   string
		newIdx func() Index
		sel    selectFunc
	}{
		{"v0_avant", func() Index { return newBaselineHashIndex() }, selectV0},
		{"v1_apres", func() Index { return NewHashIndex() }, selectV1},
	})
}
