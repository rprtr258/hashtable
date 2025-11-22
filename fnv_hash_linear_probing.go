package hashtable

import "math/bits"

var _ Hashtable[string, int] = (*Hash[string, int])(nil)

type Hash[K comparable, V any] struct {
	hash   func(K) uint64
	keys   []*K // nil if empty
	values []V
	len    int
}

func NewHash[K comparable, V any](
	hash func(K) uint64,
	cap int,
) *Hash[K, V] {
	cap = max(cap, 16)                       // must not be zero
	cap = 1 << (1 + bits.Len64(uint64(cap))) // ensure power of two

	return &Hash[K, V]{
		hash:   hash,
		keys:   make([]*K, 0, cap),
		values: make([]V, 0, cap),
		len:    0,
	}
}

// always power of 2
func (l *Hash[K, V]) cap() int {
	return cap(l.keys)
}

func (l *Hash[K, V]) Get(key K) *V {
	cap := l.cap()
	h := int(l.hash(key)) & (cap - 1)
	for l.keys[h] != nil {
		if *l.keys[h] == key {
			return &l.values[h]
		}
		h++
		if h == cap {
			h = 0
		}
	}
	return nil
}

// set which cannot relocate
func (l *Hash[K, V]) set(key K, value V) {
	cap := l.cap()
	h := int(l.hash(key)) & (cap - 1)
	for l.keys[h] != nil {
		if *l.keys[h] == key {
			l.values[h] = value
			return
		}
		h++
		if h == cap {
			h = 0
		}
	}
	l.keys[h] = &key
	l.values[h] = value
	l.len++
}

func (l *Hash[K, V]) SetBatch(keys []K, values []V) {
	cap := l.cap()
	// NOTE: temporary allocated slices, can be freed on function return
	newKeys := make([]K, 0)
	newValues := make([]V, 0)
OUTER:
	for j, key := range keys {
		value := values[j]
		h := int(l.hash(key)) & (cap - 1)
		for i := h; (i+1)&(cap-1) != h; i = (i + 1) & (cap - 1) {
			if l.keys[i] == nil {
				newKeys = append(newKeys, key)
				newValues = append(newValues, value)
				continue OUTER
			} else if *l.keys[i] == key {
				l.values[i] = value
				return
			}
		}
	}

	// NOTE: thanks for batching we use our temporary allocations (newKeys and newValues)
	// to "batch" allocations here and append fresh new items in one allocation
	func() { // maybe reallocate
		oldCap := l.cap()
		if l.len < oldCap/2 { // do we have to reallocate?
			return
		}

		newCap := oldCap
		for l.len+len(newKeys) > newCap/2 {
			newCap *= 2
		}

		oldKeys := l.keys
		oldValues := l.values
		l.keys = make([]*K, 0, newCap)
		l.values = make([]V, 0, newCap)
		it := &hashIter[K, V]{
			keys:   oldKeys,
			values: oldValues,
			i:      0,
		}
		for item, ok := it.Next(); ok; item, ok = it.Next() {
			l.set(item.Key, item.Value)
		}
	}()
	for i := range newKeys {
		l.set(newKeys[i], newValues[i])
	}
	l.len += len(newKeys)
}

func (l *Hash[K, V]) Len() int {
	return l.len
}

type hashIter[K, V any] struct {
	keys   []*K
	values []V
	i      int
}

func (l *hashIter[K, V]) Next() (Item[K, V], bool) {
	if l.i >= cap(l.keys) {
		return Item[K, V]{}, false
	}
	item := Item[K, V]{
		Key:   *l.keys[l.i],
		Value: l.values[l.i],
	}
	for l.i < cap(l.keys) && l.keys[l.i] == nil {
		l.i++
	}
	return item, true
}

func (l *Hash[K, V]) Iter() Iter[K, V] {
	return &hashIter[K, V]{
		keys:   l.keys,
		values: l.values,
		i:      0,
	}
}

func fnv1a(s string) uint64 {
	const offset = 14695981039346656037
	const prime = 1099511628211

	hash := uint64(offset)
	for _, c := range []byte(s) {
		hash ^= uint64(c)
		hash *= prime
	}
	return hash
}
