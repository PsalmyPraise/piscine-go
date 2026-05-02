package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBinary(root, "", "")
}

func isBinary(root *TreeNode, min string, max string) bool {
	if root == nil {
		return true
	}
	if max != "" && root.Data >= max {
		return false
	}
	if min != "" && root.Data < min {
		return false
	}
	return isBinary(root.Left, min, root.Data) &&
		isBinary(root.Right, root.Data, max)
}
