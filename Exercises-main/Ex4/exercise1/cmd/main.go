package main

import (
	"fmt"

	"ex4/exercise1/internal/tree"
)

func main() {
	t1 := tree.BuildBST([]int{50, 30, 70, 20, 40, 60, 80})
	t2 := tree.BuildBST([]int{45, 25, 65, 15, 35, 55, 75})
	t3 := tree.BuildBST([]int{90, 70, 110, 60, 80, 100, 120})
	t4 := tree.BuildBST([]int{50, 20, 80, 10, 30, 70, 90})

	all := [][]int{
		tree.DescOrder(t1),
		tree.DescOrder(t2),
		tree.DescOrder(t3),
		tree.DescOrder(t4),
	}

	for i, v := range all {
		fmt.Printf("Tree %d DESC: %v\n", i+1, v)
	}

	fmt.Println("\nSo sánh 4 nhánh (pairwise):")
	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			fmt.Printf("Tree %d == Tree %d ? %v\n", i+1, j+1, tree.CompareSlices(all[i], all[j]))
		}
	}
}
