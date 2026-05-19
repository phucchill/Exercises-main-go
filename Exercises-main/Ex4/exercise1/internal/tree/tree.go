package tree

type Node struct {
	Val         int
	Left, Right *Node
}

func Insert(root *Node, v int) *Node {
	if root == nil {
		return &Node{Val: v}
	}
	if v < root.Val {
		root.Left = Insert(root.Left, v)
	} else {
		root.Right = Insert(root.Right, v)
	}
	return root
}

func BuildBST(values []int) *Node {
	var root *Node
	for _, v := range values {
		root = Insert(root, v)
	}
	return root
}

func DescOrder(root *Node) []int {
	out := make([]int, 0)
	descOrder(root, &out)
	return out
}

func descOrder(root *Node, out *[]int) {
	if root == nil {
		return
	}
	descOrder(root.Right, out)
	*out = append(*out, root.Val)
	descOrder(root.Left, out)
}
