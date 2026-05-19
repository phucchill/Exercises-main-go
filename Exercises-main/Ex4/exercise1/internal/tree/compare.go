package tree

import "reflect"

func CompareSlices(a, b []int) bool {
	return reflect.DeepEqual(a, b)
}
