package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent == nil {
		// node is the root — replacement becomes the new root
		root = rplc
	} else if node == node.Parent.Left {
		// node is a left child — update parent's left pointer
		node.Parent.Left = rplc
	} else {
		// node is a right child — update parent's right pointer
		node.Parent.Right = rplc
	}

	if rplc != nil {
		rplc.Parent = node.Parent
	}

	return root
}
