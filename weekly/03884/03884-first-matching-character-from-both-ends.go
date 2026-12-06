// ============================================================================
// 题号: 3884
// 题目: First Matching Character From Both Ends
// 难度: Easy
// 分类: Two Pointers, String
// 链接: https://leetcode.cn/problems/first-matching-character-from-both-ends/
// 每日一题日期: 2026-12-04
// ============================================================================

// ============================================================================
// 题目描述(中文)
// ============================================================================
// 给你一个长度为 n 的字符串 s，其中只包含小写英文字母。
//
// 返回最小的下标 i，使得 s[i] == s[n - i - 1]。
//
// 如果不存在这样的下标，返回 -1。
//
// 示例 1：
//
// 输入： s = "abcacbd"
//
// 输出： 1
//
// 解释：
//
// 在下标 i = 1 处，s[1] 和 s[5] 的值均为 'b'。
//
// 没有更小的下标满足条件，因此答案是 1。
//
// 示例 2：
//
// 输入： s = "abc"
//
// 输出： 1
//
// 解释：
//
// ​​​​​​​在下标 i = 1 处，左右对应位置重合，因此字符均为 'b'。
//
// 没有更小的下标满足条件，因此答案是 1。
//
// 示例 3：
//
// 输入： s = "abcdab"
//
// 输出： -1
//
// 解释：
//
// ​​​​​​​对于每个下标 i，位置 i 和 n - i - 1 的字符均不相同。
//
// 因此，不存在有效下标，答案是 -1。
//
// 提示：
//
// 1 <= n == s.length <= 100
//
// s 仅包含小写英文字母。
// ============================================================================

// ============================================================================
// 题目描述(英文)
// ============================================================================
// You are given a string s of length n consisting of lowercase English letters.
//
// Return the smallest index i such that s[i] == s[n - i - 1].
//
// If no such index exists, return -1.
//
// Example 1:
//
// Input: s = "abcacbd"
//
// Output: 1
//
// Explanation:
//
// At index i = 1, s[1] and s[5] are both 'b'.
//
// No smaller index satisfies the condition, so the answer is 1.
//
// Example 2:
//
// Input: s = "abc"
//
// Output: 1
//
// Explanation:
//
// ​​​​​​​At index i = 1, the two compared positions coincide, so both characters are 'b'.
//
// No smaller index satisfies the condition, so the answer is 1.
//
// Example 3:
//
// Input: s = "abcdab"
//
// Output: -1
//
// Explanation:
//
// ​​​​​​​For every index i, the characters at positions i and n - i - 1 are different.
//
// Therefore, no valid index exists, so the answer is -1.
//
// Constraints:
//
// 1 <= n == s.length <= 100
//
// s consists of lowercase English letters.
// ============================================================================

package leetcode

func firstMatchingIndex(s string) int {
    
}
