package piscine

func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyInorder(root.Left, f)  // 1. visit all left (smaller) nodes first
	f(root.Data)                     // 2. apply f to current node
	BTreeApplyInorder(root.Right, f) // 3. visit all right (bigger) nodes last
}
