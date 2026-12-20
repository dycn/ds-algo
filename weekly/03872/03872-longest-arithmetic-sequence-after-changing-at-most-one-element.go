// ============================================================================
// 题号: 3872
// 题目: Longest Arithmetic Sequence After Changing At Most One Element
// 难度: Medium
// 分类: Array, Enumeration
// 链接: https://leetcode.cn/problems/longest-arithmetic-sequence-after-changing-at-most-one-element/
// 每日一题日期: 2026-12-17
// ============================================================================

// ============================================================================
// 题目描述(中文)
// ============================================================================
// 给你一个整数数组 nums。
//
// 如果子数组中相邻元素的差值是一个常数，那么这个子数组被称为 等差子数组。
//
// 你可以将 nums 中的 最多 一个元素替换为任意一个 整数。然后，从 nums 中选择一个等差子数组。
//
// 返回一个整数，该整数表示你可以选择的 最长 等差子数组的长度。
//
// 子数组 是数组中一段连续的元素序列。
//
// 示例 1：
//
// 输入： nums = [9,7,5,10,1]
//
// 输出： 5
//
// 解释：
//
// 将 nums[3] = 10 替换为 3，数组变为 [9, 7, 5, 3, 1]。
//
// 选择子数组 [9, 7, 5, 3, 1]，它是等差数组，相邻元素的公差为 -2。
//
// 示例 2：
//
// 输入： nums = [1,2,6,7]
//
// 输出： 3
//
// 解释：
//
// 将 nums[0] = 1 替换为 -2，数组变为 [-2, 2, 6, 7]。
//
// 选择子数组 [-2, 2, 6, 7]，它是等差数组，相邻元素的公差为 4。
//
// 提示：
//
// 4 <= nums.length <= 105
//
// 1 <= nums[i] <= 105
// ============================================================================

// ============================================================================
// 题目描述(英文)
// ============================================================================
// You are given an integer array nums.
//
// A subarray is arithmetic if the difference between consecutive elements in the subarray is constant.
//
// You can replace at most one element in nums with any integer. Then, you select an arithmetic subarray from nums.
//
// Return an integer denoting the maximum length of the arithmetic subarray you can select.
//
// Example 1:
//
// Input: nums = [9,7,5,10,1]
//
// Output: 5
//
// Explanation:
//
// Replace nums[3] = 10 with 3. The array becomes [9, 7, 5, 3, 1].
//
// Select the subarray [9, 7, 5, 3, 1], which is arithmetic because consecutive elements have a common difference of -2.
//
// Example 2:
//
// Input: nums = [1,2,6,7]
//
// Output: 3
//
// Explanation:
//
// Replace nums[0] = 1 with -2. The array becomes [-2, 2, 6, 7].
//
// Select the subarray [-2, 2, 6, 7], which is arithmetic because consecutive elements have a common difference of 4.
//
// Constraints:
//
// 4 <= nums.length <= 105
//
// 1 <= nums[i] <= 105
// ============================================================================

package leetcode

func longestArithmetic(nums []int) int {
    
}
