package hashtable

import (
	"cmp"
	"slices"
)

var _ Hashtable[string, int] = (*BinarySearch[string, int])(nil)

type BinarySearch[K cmp.Ordered, V any] struct {
	keys   []K
	values []V
}

func NewBinarySearch[K cmp.Ordered, V any](cap int) *BinarySearch[K, V] {
	return &BinarySearch[K, V]{
		keys:   make([]K, 0, cap),
		values: make([]V, 0, cap),
	}
}

func (l *BinarySearch[K, V]) Get(key K) *V {
	i, ok := slices.BinarySearch(l.keys, key)
	if !ok {
		return nil
	}
	return &l.values[i]
}

func (l *BinarySearch[K, V]) SetBatch(keys []K, values []V) {
	for j, key := range keys {
		value := values[j]
		i, ok := slices.BinarySearch(l.keys, key)
		if !ok {
			l.keys = slices.Insert(l.keys, i, key)
			l.values = slices.Insert(l.values, i, value)
		} else {
			l.values[i] = value
		}
	}
}

func (l BinarySearch[K, V]) Len() int {
	return len(l.keys)
}

func (l BinarySearch[K, V]) Iter() Iter[K, V] {
	return &linearIter[K, V]{
		keys:   l.keys,
		values: l.values,
		i:      0,
	}
}

var _ Hashtable[string, int] = (*BinarySearchFunc[string, int])(nil)

type BinarySearchFunc[K any, V any] struct {
	cmp    func(K, K) int // NOTE: must be a total order
	keys   []K
	values []V
}

func NewBinarySearchFunc[K, V any](cmp func(K, K) int, cap int) *BinarySearchFunc[K, V] {
	return &BinarySearchFunc[K, V]{
		cmp:    cmp,
		keys:   make([]K, 0, cap),
		values: make([]V, 0, cap),
	}
}

func (l *BinarySearchFunc[K, V]) Get(key K) *V {
	i, ok := slices.BinarySearchFunc(l.keys, key, l.cmp)
	if !ok {
		return nil
	}
	return &l.values[i]
}

func (l *BinarySearchFunc[K, V]) SetBatch(keys []K, values []V) {
	for j, key := range keys {
		value := values[j]
		i, ok := slices.BinarySearchFunc(l.keys, key, l.cmp)
		if !ok {
			l.keys = slices.Insert(l.keys, i, key)
			l.values = slices.Insert(l.values, i, value)
		} else {
			l.values[i] = value
		}
	}
}

func (l BinarySearchFunc[K, V]) Len() int {
	return len(l.keys)
}

func (l BinarySearchFunc[K, V]) Iter() Iter[K, V] {
	return &linearIter[K, V]{
		keys:   l.keys,
		values: l.values,
		i:      0,
	}
}
