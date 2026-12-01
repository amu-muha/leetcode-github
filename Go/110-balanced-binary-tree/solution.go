/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func maxDepth(root *TreeNode)int{
    if root == nil{
        return 0
    }

    left:= maxDepth(root.Left)
    right:= maxDepth(root.Right)

    if left > right {
        return left + 1
    }

    return right +1 

}

func isBalanced(root *TreeNode) bool {
    if root == nil{
        return true
    }

    left := maxDepth(root.Left)
    right := maxDepth(root.Right)

    if left - right > 1 || right - left > 1{
        return false
    }


    return isBalanced(root.Left) && isBalanced(root.Right)
}