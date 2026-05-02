package piscine

func BTreeApplyPreorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	f(root.Data)                      // 1. apply f to current node FIRST
	BTreeApplyPreorder(root.Left, f)  // 2. then entire left subtree
	BTreeApplyPreorder(root.Right, f) // 3. then entire right subtree
}
