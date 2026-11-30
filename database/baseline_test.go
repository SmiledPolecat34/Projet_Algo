package database

type baselineHashIndex struct {
	entries map[HashKey][]int
}

func newBaselineHashIndex() *baselineHashIndex {
	return &baselineHashIndex{entries: make(map[HashKey][]int)}
}

func (idx *baselineHashIndex) Add(v Value, rowID int) {
	k := toHashKey(v)
	idx.entries[k] = append(idx.entries[k], rowID)
}

func (idx *baselineHashIndex) Lookup(v Value) []int {
	k := toHashKey(v)
	res := idx.entries[k]
	if len(res) == 0 {
		return nil
	}
	out := make([]int, len(res))
	copy(out, res)
	return out
}

func baselineSelectValues(t *Table, colName string, v Value) ([]Row, error) {
	colPos, ok := t.colIndex[colName]
	if !ok {
		return nil, ErrUnknownColumn
	}

	targetKey := toHashKey(v)

	if idx, hasIdx := t.indexes[colName]; hasIdx && idx != nil {
		rowIDs := idx.Lookup(v)
		results := make([]Row, 0, len(rowIDs))
		for _, rid := range rowIDs {
			if rid >= 0 && rid < len(t.rows) {
				results = append(results, baselineCopyRow(t.rows[rid]))
			}
		}
		return results, nil
	}

	var results []Row
	for _, r := range t.rows {
		if toHashKey(r[colPos]) == targetKey {
			results = append(results, baselineCopyRow(r))
		}
	}
	return results, nil
}

func baselineCopyRow(r Row) Row {
	dup := make(Row, len(r))
	copy(dup, r)
	return dup
}
