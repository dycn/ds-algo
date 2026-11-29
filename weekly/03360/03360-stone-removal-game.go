// ============================================================================
// 题号: 3360
// 题目: Stone Removal Game
// 难度: Easy
// 分类: Math, Simulation
// 链接: https://leetcode.cn/problems/stone-removal-game/
// 每日一题日期: 2026-11-26
// ============================================================================

// ============================================================================
// 题目描述(中文)
// ============================================================================
// Alice 和 Bob 在玩一个游戏，他们俩轮流从一堆石头中移除石头，Alice 先进行操作。
//
// Alice 在第一次操作中移除 恰好 10 个石头。
//
// 接下来的每次操作中，每位玩家移除的石头数 恰好 为另一位玩家上一次操作的石头数减 1 。
//
// 第一位没法进行操作的玩家输掉这个游戏。
//
// 给你一个正整数 n 表示一开始石头的数目，如果 Alice 赢下这个游戏，请你返回 true ，否则返回 false 。
//
// 示例 1：
//
// 输入：n = 12
//
// 输出：true
//
// 解释：
//
// Alice 第一次操作中移除 10 个石头，剩下 2 个石头给 Bob 。
//
// Bob 无法移除 9 个石头，所以 Alice 赢下游戏。
//
// 示例 2：
//
// 输入：n = 1
//
// 输出：false
//
// 解释：
//
// Alice 无法移除 10 个石头，所以 Alice 输掉游戏。
//
// 提示：
//
// 1 <= n <= 50
// ============================================================================

// ============================================================================
// 题目描述(英文)
// ============================================================================
// Alice and Bob are playing a game where they take turns removing stones from a pile, with Alice going first.
//
// Alice starts by removing exactly 10 stones on her first turn.
//
// For each subsequent turn, each player removes exactly 1 fewer stone than the previous opponent.
//
// The player who cannot make a move loses the game.
//
// Given a positive integer n, return true if Alice wins the game and false otherwise.
//
// Example 1:
//
// Input: n = 12
//
// Output: true
//
// Explanation:
//
// Alice removes 10 stones on her first turn, leaving 2 stones for Bob.
//
// Bob cannot remove 9 stones, so Alice wins.
//
// Example 2:
//
// Input: n = 1
//
// Output: false
//
// Explanation:
//
// Alice cannot remove 10 stones, so Alice loses.
//
// Constraints:
//
// 1 <= n <= 50
// ============================================================================

package leetcode

func canAliceWin(n int) bool {
    
}
