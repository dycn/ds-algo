// ============================================================================
// 题号: 1992
// 题目: Find All Groups of Farmland
// 难度: Medium
// 分类: Depth-First Search, Breadth-First Search, Array, Matrix
// 链接: https://leetcode.cn/problems/find-all-groups-of-farmland/
// 每日一题日期: 2026-12-15
// ============================================================================

// ============================================================================
// 题目描述(中文)
// ============================================================================
// 给你一个下标从 0 开始，大小为 m x n 的二进制矩阵 land ，其中 0 表示一单位的森林土地，1 表示一单位的农场土地。
//
// 为了让农场保持有序，农场土地之间以矩形的 农场组 的形式存在。每一个农场组都 仅 包含农场土地。且题目保证不会有两个农场组相邻，也就是说一个农场组中的任何一块土地都 不会 与另一个农场组的任何一块土地在四个方向上相邻。
//
// land 可以用坐标系统表示，其中 land 左上角坐标为 (0, 0) ，右下角坐标为 (m-1, n-1) 。请你找到所有 农场组 最左上角和最右下角的坐标。一个左上角坐标为 (r1, c1) 且右下角坐标为 (r2, c2) 的 农场组 用长度为 4 的数组 [r1, c1, r2, c2] 表示。
//
// 请你返回一个二维数组，它包含若干个长度为 4 的子数组，每个子数组表示 land 中的一个 农场组 。如果没有任何农场组，请你返回一个空数组。可以以 任意顺序 返回所有农场组。
//
// 示例 1：
//
// 输入：land = [[1,0,0],[0,1,1],[0,1,1]]
// 输出：[[0,0,0,0],[1,1,2,2]]
// 解释：
// 第一个农场组的左上角为 land[0][0] ，右下角为 land[0][0] 。
// 第二个农场组的左上角为 land[1][1] ，右下角为 land[2][2] 。
//
// 示例 2：
//
// 输入：land = [[1,1],[1,1]]
// 输出：[[0,0,1,1]]
// 解释：
// 第一个农场组左上角为 land[0][0] ，右下角为 land[1][1] 。
//
// 示例 3：
//
// 输入：land = [[0]]
// 输出：[]
// 解释：
// 没有任何农场组。
//
// 提示：
//
// m == land.length
//
// n == land[i].length
//
// 1 <= m, n <= 300
//
// land 只包含 0 和 1 。
//
// 农场组都是 矩形 的形状。
// ============================================================================

// ============================================================================
// 题目描述(英文)
// ============================================================================
// You are given a 0-indexed m x n binary matrix land where a 0 represents a hectare of forested land and a 1 represents a hectare of farmland.
//
// To keep the land organized, there are designated rectangular areas of hectares that consist entirely of farmland. These rectangular areas are called groups. No two groups are adjacent, meaning farmland in one group is not four-directionally adjacent to another farmland in a different group.
//
// land can be represented by a coordinate system where the top left corner of land is (0, 0) and the bottom right corner of land is (m-1, n-1). Find the coordinates of the top left and bottom right corner of each group of farmland. A group of farmland with a top left corner at (r1, c1) and a bottom right corner at (r2, c2) is represented by the 4-length array [r1, c1, r2, c2].
//
// Return a 2D array containing the 4-length arrays described above for each group of farmland in land. If there are no groups of farmland, return an empty array. You may return the answer in any order.
//
// Example 1:
//
// Input: land = [[1,0,0],[0,1,1],[0,1,1]]
// Output: [[0,0,0,0],[1,1,2,2]]
// Explanation:
// The first group has a top left corner at land[0][0] and a bottom right corner at land[0][0].
// The second group has a top left corner at land[1][1] and a bottom right corner at land[2][2].
//
// Example 2:
//
// Input: land = [[1,1],[1,1]]
// Output: [[0,0,1,1]]
// Explanation:
// The first group has a top left corner at land[0][0] and a bottom right corner at land[1][1].
//
// Example 3:
//
// Input: land = [[0]]
// Output: []
// Explanation:
// There are no groups of farmland.
//
// Constraints:
//
// m == land.length
//
// n == land[i].length
//
// 1 <= m, n <= 300
//
// land consists of only 0's and 1's.
//
// Groups of farmland are rectangular in shape.
// ============================================================================

package leetcode

func findFarmland(land [][]int) [][]int {
    
}
