package piscine

func BTreeApplyPostorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyPostorder(root.Left, f)  // 1. finish entire left subtree
	BTreeApplyPostorder(root.Right, f) // 2. finish entire right subtree
	f(root.Data)                       // 3. NOW apply f to current node
}
