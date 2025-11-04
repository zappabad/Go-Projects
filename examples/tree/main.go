package main

import (
	"fmt"

	"golang.org/x/tour/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	if t == nil {
		return
	}
	Walk(t.Left, ch)
	ch <- t.Value
	Walk(t.Right, ch)
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
	ch_1, ch_2 := make(chan int), make(chan int)

	go func() {
		Walk(t1, ch_1)
		close(ch_1)
	}()

	go func() {
		Walk(t2, ch_2)
		close(ch_2)
	}()

	for v1 := range ch_1 {
		v2, ok := <-ch_2
		if !ok || v1 != v2 {
			return false
		}
	}
	_, ok := <-ch_2
	return !ok
}

func main() {
	fmt.Println("Starting tree comparison")
	t1 := tree.New(1)
	t2 := tree.New(1)
	fmt.Println("Trees are the same:", Same(t1, t2))

	t3 := tree.New(1)
	t4 := tree.New(2)
	fmt.Println("Trees are the same:", Same(t3, t4))

}
