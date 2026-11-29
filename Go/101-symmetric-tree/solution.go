/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSymmetric(root *TreeNode) bool {

    if root == nil{
        return false
    }

   
return isMirror(root.Left,root.Right)

}
 func isMirror(left *TreeNode, right *TreeNode) bool{
    if left == nil && right == nil{
        return true
    }

    if left == nil || right == nil{
        return false
    }

    if left.Val != right.Val{
        return false
    }
   
return isMirror(left.Right,right.Left) && isMirror(left.Left,right.Right)
    }