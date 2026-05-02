package piscine

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if node.Left == nil {
		// Case 1: no left child — replace node with its right child
		root = BTreeTransplant(root, node, node.Right)
	} else if node.Right == nil {
		// Case 2: no right child — replace node with its left child
		root = BTreeTransplant(root, node, node.Left)
	} else {
		// Case 3: two children — find in-order successor
		successor := BTreeMin(node.Right)

		if successor.Parent != node {
			// successor is not the direct right child — pull it out first
			root = BTreeTransplant(root, successor, successor.Right)
			successor.Right = node.Right
			successor.Right.Parent = successor
		}

		// put successor in node's place
		root = BTreeTransplant(root, node, successor)
		successor.Left = node.Left
		successor.Left.Parent = successor
	}

	return root
}
