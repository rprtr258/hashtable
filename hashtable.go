package hashtable

import "iter"

type Item[K, V any] struct {
	Key   K
	Value V
}

type Iter[K, V any] interface {
	Next() (Item[K, V], bool)
}

// "low-level" hashtable api
type Hashtable[K, V any] interface {
	Get(K) *V // NOTE: nil if not found
	SetBatch([]K, []V)
	Len() int
	Iter() Iter[K, V]
}

type Wrapper[K, V any, H Hashtable[K, V]] struct {
	H H
}

func (h Wrapper[K, V, H]) Set(key K, value V) {
	h.H.SetBatch([]K{key}, []V{value})
}

func (h Wrapper[K, V, H]) SetItems(items ...Item[K, V]) {
	keys := make([]K, len(items))
	values := make([]V, len(items))
	for i, item := range items {
		keys[i] = item.Key
		values[i] = item.Value
	}
	h.H.SetBatch(keys, values)
}

func (h Wrapper[K, V, H]) Get2(key K) (V, bool) {
	value := h.H.Get(key)
	if value == nil {
		return *new(V), false
	}
	return *value, true
}

func (h Wrapper[K, V, H]) Get1(key K) V {
	value, _ := h.Get2(key)
	return value
}

func (h Wrapper[K, V, H]) Update(key K, fn func(*V)) {
	value := h.H.Get(key)
	if value != nil {
		fn(value)
	}
}

func (h Wrapper[K, V, H]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		it := h.H.Iter()
	LOOP:
		item, ok := it.Next()
		if !ok || !yield(item.Key, item.Value) {
			return
		}
		goto LOOP
	}
}
