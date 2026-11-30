package database

import (
	"fmt"
)

func (db *Database) CreateIndex(tableName, colName string, idx Index) error {
	t, ok := db.tables[tableName]
	if !ok {
		return fmt.Errorf("%w : %q", ErrTableNotFound, tableName)
	}
	return t.CreateIndex(colName, idx)
}

func (t *Table) CreateIndex(colName string, idx Index) error {
	colPos, ok := t.colIndex[colName]
	if !ok {
		return fmt.Errorf("%w : %q dans la table %q", ErrUnknownColumn, colName, t.Name)
	}
	if idx == nil {
		return fmt.Errorf("index nil pour la colonne %q de la table %q", colName, t.Name)
	}

	if t.indexes == nil {
		t.indexes = make(map[string]Index)
	}

	for rowID, row := range t.rows {
		idx.Add(row[colPos], rowID)
	}

	t.indexes[colName] = idx
	return nil
}

func (t *Table) SelectValues(colName string, v Value) ([]Row, error) {
	colPos, ok := t.colIndex[colName]
	if !ok {
		return nil, fmt.Errorf("%w : %q dans la table %q", ErrUnknownColumn, colName, t.Name)
	}
	v = normalizeLookup(v)

	if idx, hasIdx := t.indexes[colName]; hasIdx && idx != nil {
		return t.copyRows(idx.Lookup(v)), nil
	}

	var ids []int
	for rowID, r := range t.rows {
		if r[colPos] == v {
			ids = append(ids, rowID)
		}
	}
	return t.copyRows(ids), nil
}

func (t *Table) SelectRange(colName string, lo, hi Value) ([]Row, error) {
	colPos, ok := t.colIndex[colName]
	if !ok {
		return nil, fmt.Errorf("%w : %q dans la table %q", ErrUnknownColumn, colName, t.Name)
	}
	colType := t.Columns[colPos].Type
	if lo.Null || hi.Null || lo.Type != colType || hi.Type != colType {
		return nil, fmt.Errorf("%w : bornes de type %s non NULL attendues pour %q", ErrTypeMismatch, colType, colName)
	}
	lo, hi = normalize(lo), normalize(hi)

	if idx, ok := t.indexes[colName].(RangeIndex); ok {
		return t.copyRows(idx.Range(lo, hi)), nil
	}

	var ids []int
	for rowID, r := range t.rows {
		x := r[colPos]
		if !x.Null && CompareValues(x, lo) >= 0 && CompareValues(x, hi) <= 0 {
			ids = append(ids, rowID)
		}
	}
	return t.copyRows(ids), nil
}

func normalizeLookup(v Value) Value {
	if v.Null {
		return NullValue()
	}
	return normalize(v)
}

func (t *Table) copyRows(ids []int) []Row {
	if len(ids) == 0 {
		return nil
	}
	c := len(t.Columns)
	buf := make([]Value, 0, len(ids)*c)
	out := make([]Row, 0, len(ids))
	for _, rid := range ids {
		if rid < 0 || rid >= len(t.rows) {
			continue
		}
		start := len(buf)
		buf = append(buf, t.rows[rid]...)
		out = append(out, Row(buf[start:len(buf):len(buf)]))
	}
	return out
}
