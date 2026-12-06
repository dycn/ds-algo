// ============================================================================
// 题号: 2086
// 题目: Minimum Number of Food Buckets to Feed the Hamsters
// 难度: Medium
// 分类: Greedy, String, Dynamic Programming
// 链接: https://leetcode.cn/problems/minimum-number-of-food-buckets-to-feed-the-hamsters/
// 每日一题日期: 2026-12-07
// ============================================================================

// ============================================================================
// 题目描述(中文)
// ============================================================================
// 给你一个下标从 0 开始的字符串 hamsters ，其中 hamsters[i]  要么是：
//
// 'H' 表示有一个仓鼠在下标 i ，或者
//
// '.' 表示下标 i 是空的。
//
// 你将要在空的位置上添加一定数量的食物桶来喂养仓鼠。如果仓鼠的左边或右边至少有一个食物桶，就可以喂食它。更正式地说，如果你在位置 i - 1 或者 i + 1 放置一个食物桶，就可以喂养位置为 i 处的仓鼠。
//
// 在 空的位置 放置食物桶以喂养所有仓鼠的前提下，请你返回需要的 最少 食物桶数。如果无解请返回 -1 。
//
// 示例 1：
//
// 输入：hamsters = "H..H"
// 输出：2
// 解释：
// 我们可以在下标为 1 和 2 处放食物桶。
// 可以发现如果我们只放置 1 个食物桶，其中一只仓鼠将得不到喂养。
//
// 示例 2：
//
// 输入：street = ".H.H."
// 输出：1
// 解释：
// 我们可以在下标为 2 处放置一个食物桶。
//
// 示例 3：
//
// 输入：street = ".HHH."
// 输出：-1
// 解释：
// 如果我们如图那样在每个空位放置食物桶，下标 2 处的仓鼠将吃不到食物。
//
// 提示：
//
// 1 <= hamsters.length <= 105
//
// hamsters[i] 要么是 'H' ，要么是 '.' 。
// ============================================================================

// ============================================================================
// 题目描述(英文)
// ============================================================================
// You are given a 0-indexed string hamsters where hamsters[i] is either:
//
// 'H' indicating that there is a hamster at index i, or
//
// '.' indicating that index i is empty.
//
// You will add some number of food buckets at the empty indices in order to feed the hamsters. A hamster can be fed if there is at least one food bucket to its left or to its right. More formally, a hamster at index i can be fed if you place a food bucket at index i - 1 and/or at index i + 1.
//
// Return the minimum number of food buckets you should place at empty indices to feed all the hamsters or -1 if it is impossible to feed all of them.
//
// Example 1:
//
// Input: hamsters = "H..H"
// Output: 2
// Explanation: We place two food buckets at indices 1 and 2.
// It can be shown that if we place only one food bucket, one of the hamsters will not be fed.
//
// Example 2:
//
// Input: hamsters = ".H.H."
// Output: 1
// Explanation: We place one food bucket at index 2.
//
// Example 3:
//
// Input: hamsters = ".HHH."
// Output: -1
// Explanation: If we place a food bucket at every empty index as shown, the hamster at index 2 will not be able to eat.
//
// Constraints:
//
// 1 <= hamsters.length <= 105
//
// hamsters[i] is either'H' or '.'.
// ============================================================================

package leetcode

func minimumBuckets(hamsters string) int {
    
}
