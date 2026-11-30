package database

type HashKey struct {
	Null bool
	Type DataType
	Int  int64
	Str  string
}

func toHashKey(v Value) HashKey {
	if v.Null {
		return HashKey{Null: true}
	}
	return HashKey{
		Null: false,
		Type: v.Type,
		Int:  v.Int,
		Str:  v.Str,
	}
}

type HashIndex struct {
	entries map[Value][]int
}

func NewHashIndex() *HashIndex {
	return &HashIndex{
		entries: make(map[Value][]int),
	}
}

func (idx *HashIndex) Add(v Value, rowID int) {
	idx.entries[v] = append(idx.entries[v], rowID)
}

func (idx *HashIndex) Lookup(v Value) []int {
	return idx.entries[v]
}

type listNode struct {
	val   Value
	rowID int
	next  *listNode
}

type LinkedListIndex struct {
	head *listNode
}

func NewLinkedListIndex() *LinkedListIndex {
	return &LinkedListIndex{head: nil}
}

func (idx *LinkedListIndex) Add(v Value, rowID int) {
	idx.head = &listNode{
		val:   v,
		rowID: rowID,
		next:  idx.head,
	}
}

func (idx *LinkedListIndex) Lookup(v Value) []int {
	var result []int
	curr := idx.head
	kTarget := toHashKey(v)
	for curr != nil {
		if toHashKey(curr.val) == kTarget {
			result = append(result, curr.rowID)
		}
		curr = curr.next
	}
	return result
}
