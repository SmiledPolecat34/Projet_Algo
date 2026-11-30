package database

import (
	"slices"
	"testing"
)

var indexImpls = []struct {
	name string
	new  func() Index
}{
	{"HashIndex", func() Index { return NewHashIndex() }},
	{"SortedIndex", func() Index { return NewSortedIndex() }},
	{"LinkedListIndex", func() Index { return NewLinkedListIndex() }},
	{"baselineHashIndex", func() Index { return newBaselineHashIndex() }},
}

func sortedIDs(ids []int) []int {
	out := slices.Clone(ids)
	slices.Sort(out)
	return out
}

func TestIndexContract(t *testing.T) {
	for _, impl := range indexImpls {
		t.Run(impl.name, func(t *testing.T) {
			t.Run("index vide", func(t *testing.T) {
				idx := impl.new()
				if got := idx.Lookup(IntValue(1)); len(got) != 0 {
					t.Errorf("Lookup sur index vide = %v, attendu vide", got)
				}
			})

			t.Run("valeurs multiples et doublons", func(t *testing.T) {
				idx := impl.new()
				vals := []Value{
					StringValue("rap"), StringValue("jazz"), StringValue("rap"),
					StringValue("rock"), StringValue("rap"),
				}
				for i, v := range vals {
					idx.Add(v, i)
				}
				cases := []struct {
					v    Value
					want []int
				}{
					{StringValue("rap"), []int{0, 2, 4}},
					{StringValue("jazz"), []int{1}},
					{StringValue("rock"), []int{3}},
					{StringValue("pop"), nil},
				}
				for _, c := range cases {
					got := sortedIDs(idx.Lookup(c.v))
					if !slices.Equal(got, c.want) {
						t.Errorf("Lookup(%q) = %v, attendu %v", c.v.Str, got, c.want)
					}
				}
			})

			t.Run("INT et STRING ne se confondent pas", func(t *testing.T) {
				idx := impl.new()
				idx.Add(IntValue(1), 0)
				idx.Add(StringValue("1"), 1)
				idx.Add(IntValue(0), 2)
				idx.Add(StringValue(""), 3)
				checks := map[Value][]int{
					IntValue(1):      {0},
					StringValue("1"): {1},
					IntValue(0):      {2},
					StringValue(""):  {3},
				}
				for v, want := range checks {
					if got := sortedIDs(idx.Lookup(v)); !slices.Equal(got, want) {
						t.Errorf("Lookup(%+v) = %v, attendu %v", v, got, want)
					}
				}
			})

			t.Run("NULL regroupés et distincts de zéro", func(t *testing.T) {
				idx := impl.new()
				idx.Add(NullValue(), 0)
				idx.Add(IntValue(0), 1)
				idx.Add(NullValue(), 2)
				if got := sortedIDs(idx.Lookup(NullValue())); !slices.Equal(got, []int{0, 2}) {
					t.Errorf("Lookup(NULL) = %v, attendu [0 2]", got)
				}
				if got := sortedIDs(idx.Lookup(IntValue(0))); !slices.Equal(got, []int{1}) {
					t.Errorf("Lookup(0) = %v, attendu [1]", got)
				}
			})

			t.Run("ajouts après une recherche", func(t *testing.T) {
				idx := impl.new()
				idx.Add(IntValue(5), 0)
				idx.Add(IntValue(3), 1)
				_ = idx.Lookup(IntValue(5))
				idx.Add(IntValue(1), 2)
				idx.Add(IntValue(5), 3)
				if got := sortedIDs(idx.Lookup(IntValue(5))); !slices.Equal(got, []int{0, 3}) {
					t.Errorf("Lookup(5) = %v, attendu [0 3]", got)
				}
				if got := sortedIDs(idx.Lookup(IntValue(1))); !slices.Equal(got, []int{2}) {
					t.Errorf("Lookup(1) = %v, attendu [2]", got)
				}
			})
		})
	}
}

func TestCompareValues(t *testing.T) {
	ordered := []Value{
		NullValue(),
		IntValue(-10), IntValue(0), IntValue(7),
		StringValue(""), StringValue("A"), StringValue("a"), StringValue("ab"), StringValue("é"),
	}
	for i, a := range ordered {
		for j, b := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := CompareValues(a, b); got != want {
				t.Errorf("CompareValues(%+v, %+v) = %d, attendu %d", a, b, got, want)
			}
		}
	}
}

func TestSortedIndexRange(t *testing.T) {
	idx := NewSortedIndex()

	years := []int64{2016, 1999, 2020, 2016, 2005, 1999}
	for i, y := range years {
		idx.Add(IntValue(y), i)
	}
	idx.Add(NullValue(), 6)
	idx.Add(StringValue("2010"), 7)

	cases := []struct {
		name   string
		lo, hi Value
		want   []int
	}{
		{"intervalle interne", IntValue(2000), IntValue(2016), []int{4, 0, 3}},
		{"bornes incluses", IntValue(1999), IntValue(1999), []int{1, 5}},
		{"tout le domaine INT", IntValue(-1 << 62), IntValue(1 << 62), []int{1, 5, 4, 0, 3, 2}},
		{"intervalle vide", IntValue(2017), IntValue(2019), nil},
		{"lo > hi", IntValue(2020), IntValue(1999), nil},
		{"au-delà du max", IntValue(3000), IntValue(4000), nil},
		{"les STRING sont à part", StringValue("0"), StringValue("9"), []int{7}},
	}
	for _, c := range cases {
		if got := idx.Range(c.lo, c.hi); !slices.Equal(got, c.want) {
			t.Errorf("%s : Range(%+v, %+v) = %v, attendu %v", c.name, c.lo, c.hi, got, c.want)
		}
	}
}

func TestSortedIndexStaysSortedOnOrderedInput(t *testing.T) {
	idx := NewSortedIndex()
	for i := 0; i < 100; i++ {
		idx.Add(IntValue(int64(i/3)), i)
	}
	if !idx.sorted {
		t.Fatal("des ajouts dans l'ordre ne devraient pas invalider le tri")
	}
	idx.Add(IntValue(0), 100)
	if idx.sorted {
		t.Fatal("un ajout dans le désordre doit marquer l'index comme non trié")
	}
	if got := idx.Lookup(IntValue(0)); !slices.Equal(got, []int{0, 1, 2, 100}) {
		t.Errorf("Lookup(0) = %v, attendu [0 1 2 100]", got)
	}
	if !idx.sorted {
		t.Error("Lookup doit retrier l'index")
	}
}
