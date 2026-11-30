package database

import (
	"cmp"
	"slices"
	"sort"
	"strings"
)

func CompareValues(a, b Value) int {
	switch {
	case a.Null && b.Null:
		return 0
	case a.Null:
		return -1
	case b.Null:
		return 1
	}
	if a.Type != b.Type {
		return cmp.Compare(a.Type, b.Type)
	}
	if a.Type == TypeInt {
		return cmp.Compare(a.Int, b.Int)
	}
	return strings.Compare(a.Str, b.Str)
}

type sortedEntry struct {
	val   Value
	rowID int
}

func compareEntries(a, b sortedEntry) int {
	if c := CompareValues(a.val, b.val); c != 0 {
		return c
	}
	return cmp.Compare(a.rowID, b.rowID)
}

type SortedIndex struct {
	entries []sortedEntry
	sorted  bool
}

func NewSortedIndex() *SortedIndex {
	return &SortedIndex{sorted: true}
}

func (idx *SortedIndex) Add(v Value, rowID int) {
	e := sortedEntry{val: v, rowID: rowID}
	if n := len(idx.entries); n > 0 && compareEntries(idx.entries[n-1], e) > 0 {
		idx.sorted = false
	}
	idx.entries = append(idx.entries, e)
}

func (idx *SortedIndex) ensureSorted() {
	if !idx.sorted {
		slices.SortFunc(idx.entries, compareEntries)
		idx.sorted = true
	}
}

func (idx *SortedIndex) Lookup(v Value) []int {
	return idx.Range(v, v)
}

func (idx *SortedIndex) Range(lo, hi Value) []int {
	idx.ensureSorted()
	e := idx.entries
	start := sort.Search(len(e), func(i int) bool { return CompareValues(e[i].val, lo) >= 0 })
	end := start + sort.Search(len(e)-start, func(i int) bool { return CompareValues(e[start+i].val, hi) > 0 })
	if end <= start {
		return nil
	}
	out := make([]int, end-start)
	for i := range out {
		out[i] = e[start+i].rowID
	}
	return out
}

type RangeIndex interface {
	Index
	Range(lo, hi Value) []int
}

var (
	_ Index      = (*HashIndex)(nil)
	_ Index      = (*LinkedListIndex)(nil)
	_ RangeIndex = (*SortedIndex)(nil)
)
