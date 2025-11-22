package hashtable

import "slices"

var _ Hashtable[string, int] = (*Linear[string, int])(nil)

type Linear[K comparable, V any] struct {
	keys   []K
	values []V
}

func NewLinear[K comparable, V any](cap int) *Linear[K, V] {
	return &Linear[K, V]{
		keys:   make([]K, 0, cap),
		values: make([]V, 0, cap),
	}
}

func (l *Linear[K, V]) Get(key K) *V {
	i := slices.Index(l.keys, key)
	if i == -1 {
		return nil
	}
	return &l.values[i]
}

func (l *Linear[K, V]) SetBatch(keys []K, values []V) {
	// NOTE: temporary allocated slices, can be freed on function return
	newKeys := make([]K, 0)
	newValues := make([]V, 0)
OUTER:
	for j, itemKey := range keys {
		for i, key := range l.keys {
			if key == itemKey {
				l.values[i] = values[j]
				continue OUTER
			}
		}
		newKeys = append(newKeys, itemKey)
		newValues = append(newValues, values[j])
	}

	// NOTE: thanks for batching we use our temporary allocations (newKeys and newValues)
	// to "batch" allocations here and append fresh new items in one allocation
	l.keys = append(l.keys, newKeys...)
	l.values = append(l.values, newValues...)
}

func (l Linear[K, V]) Len() int {
	return len(l.keys)
}

type linearIter[K, V any] struct {
	keys   []K
	values []V
	i      int
}

func (l *linearIter[K, V]) Next() (Item[K, V], bool) {
	if l.i >= len(l.keys) {
		return Item[K, V]{}, false
	}
	item := Item[K, V]{
		Key:   l.keys[l.i],
		Value: l.values[l.i],
	}
	l.i++
	return item, true
}

func (l Linear[K, V]) Iter() Iter[K, V] {
	return &linearIter[K, V]{
		keys:   l.keys,
		values: l.values,
		i:      0,
	}
}
