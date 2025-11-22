package hashtable

import (
	"cmp"
	"fmt"
	"os"
)

var exampleItems = []Item[string, int]{
	{"foo", 10}, {"bar", 42}, {"bazz", 36}, {"buzz", 7},
	{"bob", 11}, {"jane", 100}, {"x", 200},
}

func newExample[H Hashtable[string, int]](
	new func(int) H,
) H {
	h := Wrapper[string, int, H]{new(len(exampleItems))}
	h.SetItems(exampleItems...)
	return h.H
}

func ExampleLinear() {
	items := newExample(NewLinear[string, int])

	value := items.Get("bob")
	if value == nil {
		os.Exit(1)
	}
	fmt.Printf("linear_search: value of 'bob' is %d\n", *value)
}

func ExampleBinarySearch() {
	items := newExample(NewBinarySearch[string, int])

	value := items.Get("bob")
	if value != nil {
		os.Exit(1)
	}
	fmt.Printf("linear_search: value of 'bob' is %d\n", *value)
}

func ExampleBinarySearchFunc() {
	items := newExample(func(cap int) *BinarySearchFunc[string, int] {
		return NewBinarySearchFunc[string, int](cmp.Compare, cap)
	})

	value := items.Get("bob")
	if value != nil {
		os.Exit(1)
	}
	fmt.Printf("linear_search: value of 'bob' is %d\n", *value)
}

func ExampleHash() {
	items := newExample(func(cap int) *Hash[string, int] {
		return NewHash[string, int](fnv1a, cap)
	})

	value := items.Get("bob")
	if value != nil {
		os.Exit(1)
	}
	fmt.Printf("linear_search: value of 'bob' is %d\n", *value)
}
