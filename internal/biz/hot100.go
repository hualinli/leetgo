package biz

import "fmt"

// AuthoringPreset 描述内嵌题单（Hot 100）中的一道标准算法题模板与 ACM 专项契约提示。
type AuthoringPreset struct {
	Rank       int32
	Slug       string
	Title      string
	Category   string
	Difficulty int16
	Tags       []string
	Archetype  string
	Prompt     string
	ExtraNotes string
}

type AuthoringPresetJobRef struct {
	JobID  string
	Status string
}

type AuthoringPresetItem struct {
	Preset              AuthoringPreset
	ExistingProblemSlug string
	LatestJobID         string
	LatestJobStatus     string
}

// Hot100GoldenSlugs 返回覆盖全部 5 类 ACM 难点题型的 10 道代表题（用于模型对照评测）。
func Hot100GoldenSlugs() []string {
	return []string{
		"two-sum",
		"group-anagrams",
		"three-sum",
		"lru-cache",
		"linked-list-cycle-ii",
		"binary-tree-level-order-traversal",
		"lowest-common-ancestor-of-a-binary-tree",
		"coin-change",
		"n-queens",
		"median-of-two-sorted-arrays",
	}
}

// Hot100Presets 返回完整的 100 道经典算法 Hot 100 结构化题单（按 17 个专题分组，均为 ACM 无歧义契约）。
func Hot100Presets() []AuthoringPreset {
	out := make([]AuthoringPreset, len(hot100Catalog))
	copy(out, hot100Catalog)
	return out
}

func preset(rank int32, slug, title, category string, diff int16, tags []string, archetype, prompt, hint string) AuthoringPreset {
	notes := fmt.Sprintf("preset_slug: %s\narchetype: %s\n%s", slug, archetype, hint)
	return AuthoringPreset{
		Rank:       rank,
		Slug:       slug,
		Title:      title,
		Category:   category,
		Difficulty: diff,
		Tags:       tags,
		Archetype:  archetype,
		Prompt:     prompt,
		ExtraNotes: notes,
	}
}

const (
	hintTreeLevelOrder = "树用层序序列化数组输入：先给 token 数 m，再给 m 个空格分隔的整数或 null（m=0 表示空树）。"
	hintListArray      = "链表用整数序列输入：先给节点数 n，再给 n 个节点值（n=0 表示空链表）；输出链表节点值空格分隔，空链表输出 EMPTY。"
	hintMultiSort      = "结果顺序无关时必须强制约定确定性排序输出（组内升序、组间按字典序升序），空结果输出 EMPTY。"
)

var hot100Catalog = []AuthoringPreset{
	// 一、哈希 (3)
	preset(1, "two-sum", "两数之和", "哈希", 1, []string{"哈希表", "数组"}, "standard",
		"给定整数数组和目标值 target，找出和为 target 的两个元素下标（0-based）",
		"若有多组解约定输出 i 最小（i 相同则 j 最小）的一对，无解输出 -1；注意 64 位和溢出；brute_max_n=80。"),
	preset(2, "group-anagrams", "字母异位词分组", "哈希", 2, []string{"哈希表", "字符串"}, "multi_answer",
		"给定若干小写字母字符串，将字母异位词分组并按规范顺序输出",
		"每组内字符串按字典序升序排列，各组按组内第一个字符串字典序升序排列，每组占一行空格分隔；brute_max_n=40。"),
	preset(3, "longest-consecutive-sequence", "最长连续序列", "哈希", 2, []string{"哈希表", "数组"}, "standard",
		"给定未排序整数数组，找出数字连续的最长序列长度，要求 O(n) 最优解",
		"包含重复元素、负数与 n=0/1 边界；输出单个整数；brute_max_n=80。"),

	// 二、双指针 (4)
	preset(4, "move-zeroes", "移动零", "双指针", 1, []string{"双指针", "数组"}, "standard",
		"将数组中所有 0 移动到末尾，同时保持非零元素的相对顺序",
		"包含全 0、无 0、负数、n=1 边界；输出一行空格分隔结果；brute_max_n=100。"),
	preset(5, "container-with-most-water", "盛最多水的容器", "双指针", 2, []string{"双指针", "贪心"}, "standard",
		"给定 n 条垂线高度数组，找两条线与 x 轴围成的最大储水面积",
		"答案用 64 位整数；包含全 0、高度相等、n=2 边界；brute_max_n=80。"),
	preset(6, "three-sum", "三数之和", "双指针", 2, []string{"双指针", "排序"}, "multi_answer",
		"找出数组中所有和为 0 且不重复的三元组",
		"每个三元组内部升序，所有三元组按字典序升序，每行输出 3 个整数；无解输出 EMPTY；brute_max_n=25。"),
	preset(7, "trapping-rain-water", "接雨水", "双指针", 3, []string{"双指针", "单调栈"}, "standard",
		"给定非负整数高度数组表示柱子宽度为 1 的地形，计算下雨后能接住的雨水总量",
		"结果使用 64 位整数；覆盖单调递增、单调递减、全 0、n<=2 边界；brute_max_n=80。"),

	// 三、滑动窗口 (2)
	preset(8, "longest-substring-without-repeating", "无重复字符的最长子串", "滑动窗口", 2, []string{"滑动窗口", "字符串"}, "standard",
		"给定仅含可见 ASCII 字符（无空白）的字符串，求不含重复字符的最长子串长度",
		"明确字符集为小写英文字母或可见非空白 ASCII，含全相同字符、全不同字符、长度为 1 边界；brute_max_n=60。"),
	preset(9, "find-all-anagrams-in-a-string", "找到字符串中所有字母异位词", "滑动窗口", 2, []string{"滑动窗口", "哈希表"}, "standard",
		"给定字符串 s 和模式串 p（均为小写字母），找出 s 中所有 p 的字母异位词子串的起始 0-based 下标",
		"按升序一行输出全部下标，无匹配输出 EMPTY；brute_max_n=60。"),

	// 四、子串 (3)
	preset(10, "subarray-sum-equals-k", "和为 K 的子数组", "子串", 2, []string{"前缀和", "哈希表"}, "standard",
		"给定包含负数的整数数组和整数 k，统计和为 k 的连续非空子数组个数",
		"结果用 64 位整数，覆盖全 0、负数、k=0 边界；brute_max_n=80。"),
	preset(11, "sliding-window-maximum", "滑动窗口最大值", "子串", 3, []string{"单调队列", "滑动窗口"}, "standard",
		"给定整数数组和窗口大小 k，输出每个长度为 k 的滑动窗口中的最大值",
		"一行输出 n-k+1 个整数；覆盖 k=1、k=n、全负数、单调序列；brute_max_n=80。"),
	preset(12, "minimum-window-substring", "最小覆盖子串", "子串", 3, []string{"滑动窗口", "哈希表"}, "standard",
		"给定仅含英文字母的字符串 s 和 t，找出 s 中涵盖 t 所有字符（含重数）的最短子串",
		"若存在多个最短子串，强制约定输出起始下标最小的那个；不存在输出 EMPTY；brute_max_n=40。"),

	// 五、普通数组 (5)
	preset(13, "maximum-subarray", "最大子数组和", "普通数组", 2, []string{"数组", "动态规划"}, "standard",
		"给定整数数组，找出具有最大和的连续非空子数组并输出最大和",
		"注意 64 位整数，必须包含全负数与 n=1 边界；brute_max_n=80。"),
	preset(14, "merge-intervals", "合并区间", "普通数组", 2, []string{"数组", "排序"}, "standard",
		"给定若干闭区间 [l, r]，合并所有重叠区间并按左端点升序输出",
		"先输出合并后的区间个数 m，再输出 m 行 l r；包含端点相接、完全包含、单个区间；brute_max_n=60。"),
	preset(15, "rotate-array", "轮转数组", "普通数组", 2, []string{"数组", "双指针"}, "standard",
		"将长度为 n 的整数数组向右轮转 k 步（k 可大于 n）并输出",
		"覆盖 k=0、k=n、k>n、n=1 边界；一行输出 n 个整数；brute_max_n=100。"),
	preset(16, "product-of-array-except-self", "除自身以外数组的乘积", "普通数组", 2, []string{"数组", "前缀和"}, "standard",
		"给定整数数组，计算除 nums[i] 之外其余各元素的乘积，结果对 10^9+7 取模（或限制元素范围确保 64 位不溢出）",
		"为避免 64 位溢出，明确约定对 1000000007 取非负模（或限制 |a_i|<=3, n<=30，推荐对 10^9+7 取模支持 n<=10^5 且允许含 0）；brute_max_n=60。"),
	preset(17, "first-missing-positive", "缺失的第一个正数", "普通数组", 3, []string{"数组", "哈希表"}, "standard",
		"给定未排序整数数组，找出其中没有出现的最小正整数",
		"覆盖全负数、全连续 1..n、重复元素、极大值 10^9；brute_max_n=80。"),

	// 六、矩阵 (4)
	preset(18, "set-matrix-zeroes", "矩阵置零", "矩阵", 2, []string{"矩阵", "数组"}, "standard",
		"给定 m×n 整数矩阵，若某元素为 0，则将其所在行和列的所有元素设为 0 并输出最终矩阵",
		"覆盖首行/首列含 0、全 0、无 0、1×1 矩阵；输出 m 行每行 n 个整数；brute_max_n=30。"),
	preset(19, "spiral-matrix", "螺旋矩阵", "矩阵", 2, []string{"矩阵", "模拟"}, "standard",
		"给定 m×n 整数矩阵，按顺时针螺旋顺序输出全部元素",
		"覆盖单行 1×n、单列 m×1、奇数/偶数方阵；一行空格分隔输出；brute_max_n=30。"),
	preset(20, "rotate-image", "旋转图像", "矩阵", 2, []string{"矩阵", "模拟"}, "standard",
		"给定 n×n 二维整数矩阵，将其顺时针旋转 90 度并输出",
		"覆盖 n=1、n=2、n=3 及负数元素；输出 n 行每行 n 个整数；brute_max_n=30。"),
	preset(21, "search-a-2d-matrix-ii", "搜索二维矩阵 II", "矩阵", 2, []string{"矩阵", "二分查找"}, "standard",
		"给定每行升序且每列升序的 m×n 矩阵以及若干查询 target（或单个 target），判断是否存在并输出 YES/NO",
		"输入矩阵及 q 个查询（或单次 target），每行输出 YES 或 NO；生成器严格保证行列有序；brute_max_n=30。"),

	// 七、链表 (14)
	preset(22, "intersection-of-two-linked-lists", "相交链表", "链表", 1, []string{"链表", "双指针"}, "linked_list",
		"判断两个无环单链表是否相交，若相交输出首个相交节点的值（或位置），否则输出 NONE",
		"输入格式约定：先给三段非负长度 lenA, lenB, lenC，再依次给链表 A 独有前缀(lenA 个值)、链表 B 独有前缀(lenB 个值)、公共后缀(lenC 个值)；lenC>0 时相交于公共后缀首节点（输出其值，否则输出 NONE），题目要求用双指针模拟两链表遍历；brute_max_n=60。"),
	preset(23, "reverse-linked-list", "反转链表", "链表", 1, []string{"链表"}, "linked_list",
		"给定单链表节点值序列，反转链表并输出反转后的序列",
		hintListArray+"；brute_max_n=100。"),
	preset(24, "palindrome-linked-list", "回文链表", "链表", 1, []string{"链表", "双指针"}, "linked_list",
		"判断给定单链表是否为回文链表，输出 true 或 false",
		hintListArray+"；空链表与单节点视为 true；brute_max_n=100。"),
	preset(25, "linked-list-cycle", "环形链表", "链表", 1, []string{"链表", "双指针"}, "linked_list",
		"给定单链表节点数 n、节点值及尾节点指向的 0-based 下标 pos（-1 表示无环），判断链表是否存在环并输出 true 或 false",
		"先给 n 和 pos，再给 n 个节点值（n=0 时 pos=-1）；两份解法均构造显式链表并用快慢指针/哈希表判定；brute_max_n=100。"),
	preset(26, "linked-list-cycle-ii", "环形链表 II", "链表", 2, []string{"链表", "双指针"}, "linked_list",
		"给定单链表节点数 n、节点值及尾节点指向的 0-based 下标 pos（-1 表示无环），求环入口节点的 0-based 下标（无环输出 -1）",
		"输入：第一行 n 和 pos，第二行 n 个节点值（n=0 时无第二行）；要求构造单链表节点并用快慢指针/集合找环入口下标，覆盖 pos=-1、pos=0、pos=n-1 边界；brute_max_n=100。"),
	preset(27, "merge-two-sorted-lists", "合并两个有序链表", "链表", 1, []string{"链表", "双指针"}, "linked_list",
		"将两个升序单链表合并为一个新的升序单链表并输出",
		"输入 n1、序列1、n2、序列2（允许任一或两者为空，空结果输出 EMPTY）；brute_max_n=100。"),
	preset(28, "add-two-numbers", "两数相加", "链表", 2, []string{"链表", "数学"}, "linked_list",
		"两个非空单链表逆序存储非负整数的各位数字，相加并以同样逆序单链表格式输出",
		"输入 n1、数字1（0~9）、n2、数字2（0~9），保证除数字 0 外无前导零；覆盖最高位进位（如 999+1）；brute_max_n=80。"),
	preset(29, "remove-nth-node-from-end-of-list", "删除链表的倒数第 N 个结点", "链表", 2, []string{"链表", "双指针"}, "linked_list",
		"给定单链表长度 len 和 k（1<=k<=len），删除倒数第 k 个节点并输出剩余序列",
		"删除后为空时输出 EMPTY；覆盖删除头节点、尾节点、len=1；brute_max_n=100。"),
	preset(30, "swap-nodes-in-pairs", "两两交换链表中的节点", "链表", 2, []string{"链表"}, "linked_list",
		"两两交换单链表中相邻节点并输出新链表序列",
		hintListArray+"；覆盖 n=0、n=1、奇数长度、偶数长度；brute_max_n=100。"),
	preset(31, "reverse-nodes-in-k-group", "K 个一组翻转链表", "链表", 3, []string{"链表"}, "linked_list",
		"每 k 个节点一组翻转单链表，不足 k 个的末尾节点保持原顺序",
		"输入 n 和 k，再给 n 个节点值；覆盖 k=1、k=n、k>n、不能整除；brute_max_n=100。"),
	preset(32, "copy-list-with-random-pointer", "随机链表的复制", "链表", 2, []string{"链表", "哈希表"}, "linked_list",
		"深拷贝带有 random 指针的单链表，并输出复制后每个节点的 val 与 random 目标 0-based 下标",
		"输入 n，随后 n 行每行 val random_idx（-1 表示 null）；要求在内存中构造节点并完成深拷贝，再按节点顺序输出 n 行 val random_idx（n=0 输出 EMPTY）；brute_max_n=60。"),
	preset(33, "sort-list", "排序链表", "链表", 2, []string{"链表", "归并排序"}, "linked_list",
		"给定无序单链表，将其按升序排序并输出",
		hintListArray+"；覆盖空链表、单节点、逆序、全相同与负数；brute_max_n=80。"),
	preset(34, "merge-k-sorted-lists", "合并 K 个升序链表", "链表", 3, []string{"链表", "堆"}, "linked_list",
		"将 k 个升序单链表合并为一个升序单链表并输出",
		"输入 k，随后 k 行每行先给长度 len_i 再给 len_i 个升序整数；全部为空时输出 EMPTY；brute_max_n=40。"),
	preset(35, "lru-cache", "LRU 缓存", "链表", 2, []string{"设计", "哈希表", "链表"}, "design",
		"实现容量为 capacity 的 LRU 缓存，支持 O(1) 的 GET key 与 PUT key value 操作",
		"指令流输入：第一行 capacity 和操作数 Q，接下来 Q 行每行 `GET k` 或 `PUT k v`；每遇到 `GET k` 输出一行结果（存在输出 value，不存在输出 -1），若全无 GET 输出 EMPTY；brute_max_n=60。"),

	// 八、二叉树 (15)
	preset(36, "binary-tree-inorder-traversal", "二叉树的中序遍历", "二叉树", 1, []string{"二叉树", "递归"}, "tree",
		"给定二叉树层序序列化数组，输出其中序遍历结果",
		hintTreeLevelOrder+" 空树输出 EMPTY，非空一行空格分隔输出；brute_max_n=100。"),
	preset(37, "maximum-depth-of-binary-tree", "二叉树的最大深度", "二叉树", 1, []string{"二叉树", "DFS"}, "tree",
		"给定二叉树层序序列化数组，求其最大深度",
		hintTreeLevelOrder+" 空树深度为 0；brute_max_n=100。"),
	preset(38, "invert-binary-tree", "翻转二叉树", "二叉树", 1, []string{"二叉树", "DFS"}, "tree",
		"左右翻转给定二叉树，并输出翻转后的前序遍历序列（或去除末尾 null 的层序序列化）",
		hintTreeLevelOrder+" 约定输出翻转后的前序与中序（或仅前序含 null 的确定序列化），推荐输出翻转后的中序遍历与前序遍历各一行确保唯一性，空树输出 EMPTY；brute_max_n=80。"),
	preset(39, "symmetric-tree", "对称二叉树", "二叉树", 1, []string{"二叉树", "BFS"}, "tree",
		"判断给定二叉树是否轴对称，输出 true 或 false",
		hintTreeLevelOrder+" 空树和单节点为 true；brute_max_n=80。"),
	preset(40, "diameter-of-binary-tree", "二叉树的直径", "二叉树", 1, []string{"二叉树", "DFS"}, "tree",
		"求二叉树中任意两节点之间最长路径的边数",
		hintTreeLevelOrder+" 覆盖空树(0)、单节点(0)、直径不经过根节点；brute_max_n=60。"),
	preset(41, "binary-tree-level-order-traversal", "二叉树的层序遍历", "二叉树", 2, []string{"二叉树", "BFS"}, "tree",
		"按层从左到右输出二叉树每层的节点值",
		hintTreeLevelOrder+" 每层占一行，节点值空格分隔；空树输出 EMPTY；brute_max_n=80。"),
	preset(42, "convert-sorted-array-to-binary-search-tree", "将有序数组转换为二叉搜索树", "二叉树", 1, []string{"二叉树", "分治"}, "tree",
		"将严格升序数组转为高度平衡二叉搜索树（约定偶数长度区间取左中点 mid=(l+r)/2），输出其前序遍历序列",
		"明确约定取 mid=(l+r)//2 使树结构唯一确定！输入 n 和 n 个升序整数，输出前序遍历；brute_max_n=80。"),
	preset(43, "validate-binary-search-tree", "验证二叉搜索树", "二叉树", 2, []string{"二叉树", "DFS"}, "tree",
		"判断给定二叉树是否为严格二叉搜索树（左子树所有值严格小于根，右子树严格大于根），输出 true 或 false",
		hintTreeLevelOrder+" 覆盖相等值陷阱、深层越界陷阱、64 位边界值；brute_max_n=60。"),
	preset(44, "kth-smallest-element-in-a-bst", "二叉搜索树中第 K 小的元素", "二叉树", 2, []string{"二叉树", "DFS"}, "tree",
		"给定合法二叉搜索树与正整数 k，求其中第 k 小的节点值（1-based）",
		hintTreeLevelOrder+" 第二行给 k（1<=k<=节点总数）；生成器必须生成严格合法 BST；brute_max_n=80。"),
	preset(45, "binary-tree-right-side-view", "二叉树的右视图", "二叉树", 2, []string{"二叉树", "BFS"}, "tree",
		"从二叉树右侧观察，按从顶到底顺序输出每层最右侧节点的值",
		hintTreeLevelOrder+" 一行空格分隔输出，空树输出 EMPTY；brute_max_n=80。"),
	preset(46, "flatten-binary-tree-to-linked-list", "二叉树展开为链表", "二叉树", 2, []string{"二叉树", "DFS"}, "tree",
		"将二叉树按前序顺序展开为单向右链，并输出展开后沿右指针遍历的节点值序列",
		hintTreeLevelOrder+" 一行输出展开后的节点值，空树输出 EMPTY；brute_max_n=80。"),
	preset(47, "construct-binary-tree-from-preorder-and-inorder", "从前序与中序遍历序列构造二叉树", "二叉树", 2, []string{"二叉树", "分治"}, "tree",
		"给定无重复元素二叉树的前序和中序遍历序列，还原二叉树并输出其后序遍历序列",
		"输入 n，第二行前序，第三行中序；输出一行后序遍历结果；生成器先造随机树再导出前序/中序保证合法；brute_max_n=60。"),
	preset(48, "path-sum-iii", "路径总和 III", "二叉树", 2, []string{"二叉树", "前缀和"}, "tree",
		"统计二叉树中所有向下路径（不必起于根、不必止于叶）节点值之和等于 targetSum 的路径条数",
		hintTreeLevelOrder+" 再给 targetSum；注意 64 位整数溢出和负数节点；brute_max_n=50。"),
	preset(49, "lowest-common-ancestor-of-a-binary-tree", "二叉树的最近公共祖先", "二叉树", 2, []string{"二叉树", "DFS"}, "tree",
		"给定节点值互不相同的二叉树以及两个一定存在的节点值 p 和 q，求最近公共祖先的值",
		hintTreeLevelOrder+" 再给一行 p q（保证节点值互异且 p!=q 均存在于树中）；输出 LCA 节点值；brute_max_n=60。"),
	preset(50, "binary-tree-maximum-path-sum", "二叉树中的最大路径和", "二叉树", 3, []string{"二叉树", "树形DP"}, "tree",
		"求非空二叉树中任意节点到任意节点（至少含一个节点）路径的最大节点值之和",
		hintTreeLevelOrder+" 保证非空树，覆盖全负数节点、单节点、跨根路径；用 64 位整数；brute_max_n=50。"),

	// 九、图论 (4)
	preset(51, "number-of-islands", "岛屿数量", "图论", 2, []string{"图论", "BFS", "DFS"}, "standard",
		"给定由 '0' 和 '1' 组成的 m×n 二维网格，统计四连通岛屿数量",
		"输入 m n 及 m 行长度为 n 的 01 字符串；覆盖全 0、全 1、1×1；brute_max_n=25。"),
	preset(52, "rotting-oranges", "腐烂的橘子", "图论", 2, []string{"图论", "BFS"}, "standard",
		"给定含 0(空)/1(新鲜)/2(腐烂) 的 m×n 网格，每分钟腐烂向四邻传播，求全部腐烂的最少分钟数，不可能则输出 -1",
		"覆盖初始无新鲜橘子(0)、无法全部腐烂(-1)、多源同时扩散；brute_max_n=20。"),
	preset(53, "course-schedule", "课程表", "图论", 2, []string{"图论", "拓扑排序"}, "standard",
		"给定 n 门课（0..n-1）及 m 条先修依赖，判断是否可能完成全部课程并输出 true 或 false",
		"覆盖无边、自环、多连通分量、有环与无环 DAG；brute_max_n=30。"),
	preset(54, "implement-trie-prefix-tree", "实现 Trie (前缀树)", "图论", 2, []string{"设计", "字典树"}, "design",
		"实现前缀树，支持 INSERT word、SEARCH word、STARTSWITH prefix 三种小写字母操作",
		"指令流输入：第一行操作数 Q，接下来 Q 行每行 `INSERT s` / `SEARCH s` / `STARTSWITH p`；对 SEARCH 和 STARTSWITH 各输出一行 true 或 false；brute_max_n=60。"),

	// 十、回溯 (8)
	preset(55, "permutations", "全排列", "回溯", 2, []string{"回溯", "递归"}, "multi_answer",
		"给定不含重复数字的整数数组，按字典序升序输出所有全排列",
		"数据范围 1<=n<=8；每行输出一个排列（空格分隔），所有排列按字典序升序；brute_max_n=6。"),
	preset(56, "subsets", "子集", "回溯", 2, []string{"回溯", "位运算"}, "multi_answer",
		"给定不含重复元素的整数数组，输出所有子集（含空集）",
		"数据范围 1<=n<=12；每个子集内部升序，全部子集按字典序升序输出，空集输出 EMPTY；brute_max_n=10。"),
	preset(57, "letter-combinations-of-a-phone-number", "电话号码的字母组合", "回溯", 2, []string{"回溯", "字符串"}, "multi_answer",
		"给定仅含数字 2~9 的字符串，按字典序升序输出所有可能的字母组合",
		"明确 2=abc..9=wxyz，输入长度 1<=len<=7（或用 - 表示空串输出 EMPTY）；每行输出一个字符串按字典序升序；brute_max_n=5。"),
	preset(58, "combination-sum", "组合总和", "回溯", 2, []string{"回溯", "数组"}, "multi_answer",
		"给定无重复正整数数组 candidates 和 target，元素可重复选取，找出所有和为 target 的不同组合",
		"数据范围控制组合总数 <= 500（如 candidates 值 >= 2，target <= 25）；每个组合升序、组间按字典序升序，无解输出 EMPTY；brute_max_n=8。"),
	preset(59, "generate-parentheses", "括号生成", "回溯", 2, []string{"回溯", "字符串"}, "multi_answer",
		"给定正整数 n，按字典序升序生成所有长度为 2n 的有效括号组合",
		"数据范围 1<=n<=9；每行输出一个有效括号串，按 ASCII 字典序升序；brute_max_n=6。"),
	preset(60, "word-search", "单词搜索", "回溯", 2, []string{"回溯", "矩阵"}, "standard",
		"给定 m×n 字母网格和目标单词 word，判断是否存在四连通不重复路径拼出 word，输出 true 或 false",
		"控制网格规模 m,n<=10 且 word 长度 <=15，覆盖找不到、单格、蛇形路径；brute_max_n=6。"),
	preset(61, "palindrome-partitioning", "分割回文串", "回溯", 2, []string{"回溯", "字符串"}, "multi_answer",
		"给定小写字母字符串 s，将 s 分割成若干回文子串，按字典序输出所有分割方案",
		"数据范围 1<=len<=12；每种方案用单个空格分隔各回文子串占一行，所有方案按整行字典序（或子串元组字典序，在题面明确约定一种）升序输出；brute_max_n=9。"),
	preset(62, "n-queens", "N 皇后", "回溯", 3, []string{"回溯"}, "multi_answer",
		"给定正整数 n，求 N 皇后问题的所有合法解并按规范格式输出",
		"为便于确定性比对：约定每个解表示为一行 n 个 0-based 列下标 c_0 c_1 ... c_{n-1}，全部解按字典序升序输出；无解（如 n=2,3）输出 EMPTY；数据范围 1<=n<=9；brute_max_n=6。"),

	// 十一、二分查找 (6)
	preset(63, "search-insert-position", "搜索插入位置", "二分查找", 1, []string{"二分查找", "数组"}, "standard",
		"给定严格升序整数数组和目标值 target，返回 target 的 0-based 下标或应插入的位置",
		"覆盖小于首元素、大于末元素、命中与未命中；brute_max_n=100。"),
	preset(64, "search-a-2d-matrix", "搜索二维矩阵", "二分查找", 2, []string{"二分查找", "矩阵"}, "standard",
		"给定行内升序且每行首元素大于上行末元素的 m×n 矩阵和 target，判断是否存在并输出 true 或 false",
		"生成器严格保证展平后升序；覆盖首尾元素、1×1；brute_max_n=30。"),
	preset(65, "find-first-and-last-position-in-sorted-array", "在排序数组中查找元素的第一个和最后一个位置", "二分查找", 2, []string{"二分查找", "数组"}, "standard",
		"给定非递减整数数组和 target，输出 target 首次和末次出现的 0-based 下标（不存在输出 -1 -1）",
		"覆盖全相同元素、仅出现一次、不存在、空数组；brute_max_n=100。"),
	preset(66, "search-in-rotated-sorted-array", "搜索旋转排序数组", "二分查找", 2, []string{"二分查找", "数组"}, "standard",
		"给定无重复元素的旋转升序数组和 target，返回其 0-based 下标，不存在输出 -1",
		"覆盖未旋转、旋转 1 位、n=1、目标在拐点两侧；brute_max_n=100。"),
	preset(67, "find-minimum-in-rotated-sorted-array", "寻找旋转排序数组中的最小值", "二分查找", 2, []string{"二分查找", "数组"}, "standard",
		"给定无重复元素的旋转升序数组，找出其中最小元素",
		"覆盖未旋转、完全有序、n=1、n=2、含负数；brute_max_n=100。"),
	preset(68, "median-of-two-sorted-arrays", "寻找两个正序数组的中位数", "二分查找", 3, []string{"二分查找", "分治"}, "float",
		"给定两个升序整数数组（至少一个非空），求合并后的中位数，要求 O(log(min(m,n))) 最优解",
		"为彻底消除浮点格式歧义，请约定输出中位数的两倍（即精确整数 2*median）或严格约定保留 1 位小数 %.1f（推荐输出精确 1 位小数 %.1f，Python f\"{ans:.1f}\" 与 Go fmt.Printf(\"%.1f\\n\", ans) 100% 一致）；覆盖一空一非空、奇偶总长、负数；brute_max_n=100。"),

	// 十二、栈 (5)
	preset(69, "valid-parentheses", "有效的括号", "栈", 1, []string{"栈", "字符串"}, "standard",
		"给定仅包含 ()[]{} 的字符串，判断括号是否有效匹配并输出 true 或 false",
		"覆盖嵌套、交叉、奇数长度、仅左/右括号；brute_max_n=80。"),
	preset(70, "min-stack", "最小栈", "栈", 2, []string{"栈", "设计"}, "design",
		"设计支持 PUSH x、POP、TOP、GETMIN 均 O(1) 的最小栈",
		"指令流输入：第一行 Q，接下来 Q 行指令（保证 POP/TOP/GETMIN 时栈非空）；每遇 TOP 或 GETMIN 输出一行整数；覆盖重复最小值与负数；brute_max_n=80。"),
	preset(71, "decode-string", "字符串解码", "栈", 2, []string{"栈", "字符串"}, "standard",
		"给定编码规则 k[encoded_string] 的合法编码串，输出解码后的字符串",
		"限制解码后总长度不超过 32 KiB 避免 OLE；覆盖多层嵌套、多位数重复次数、无括号纯字母；brute_max_n=30。"),
	preset(72, "daily-temperatures", "每日温度", "栈", 2, []string{"单调栈", "数组"}, "standard",
		"给定每日温度数组，输出每一天需要等待多少天才会遇到更高温度（不会则输出 0）",
		"覆盖严格递增、严格递减、全相等、n=1；一行空格分隔输出；brute_max_n=80。"),
	preset(73, "largest-rectangle-in-histogram", "柱状图中最大的矩形", "栈", 3, []string{"单调栈", "数组"}, "standard",
		"给定非负整数柱状图高度数组，求能勾勒出的最大矩形面积",
		"答案用 64 位整数；覆盖含 0、单调递增/递减、全相等、n=1；brute_max_n=80。"),

	// 十三、堆 (3)
	preset(74, "kth-largest-element", "数组中的第 K 个最大元素", "堆", 2, []string{"堆", "分治"}, "standard",
		"给定未排序整数数组和整数 k（1<=k<=n），求第 k 大的元素（排序后第 k 个，不去重）",
		"覆盖 k=1、k=n、大量重复元素、负数；brute_max_n=100。"),
	preset(75, "top-k-frequent-elements", "前 K 个高频元素", "堆", 2, []string{"堆", "哈希表"}, "multi_answer",
		"给定整数数组和 k，输出出现频率最高的 k 个不同整数",
		"约定若频率相同按数值升序优先，最终输出一行 k 个整数按（频率降序、值升序）或统一按数值升序，在题面写死一种确定规则；brute_max_n=80。"),
	preset(76, "find-median-from-data-stream", "数据流的中位数", "堆", 3, []string{"堆", "设计"}, "design",
		"支持向数据流动态添加整数并查询当前中位数",
		"指令流输入：第一行 Q，接下来 Q 行 `ADD x` 或 `FIND`（保证 FIND 时非空）；每遇 FIND 输出保留 1 位小数的中位数 %.1f（如 2.5 或 3.0）；brute_max_n=60。"),

	// 十四、贪心算法 (4)
	preset(77, "best-time-to-buy-and-sell-stock", "买卖股票的最佳时机", "贪心算法", 1, []string{"贪心", "数组"}, "standard",
		"给定每日股票价格数组，最多完成一次买入和卖出，求最大利润（无法获利输出 0）",
		"覆盖严格递减、n=1、全相等；brute_max_n=80。"),
	preset(78, "jump-game", "跳跃游戏", "贪心算法", 2, []string{"贪心", "数组"}, "standard",
		"给定非负整数数组 nums，nums[i] 表示最大跳跃步数，判断是否能从下标 0 跳到末尾并输出 true 或 false",
		"覆盖首元素为 0 且 n=1(true) 或 n>1(false)、中途 0 陷阱；brute_max_n=20。"),
	preset(79, "jump-game-ii", "跳跃游戏 II", "贪心算法", 2, []string{"贪心", "动态规划"}, "standard",
		"给定非负整数数组 nums（保证可到达末尾），求从下标 0 跳到末尾的最少跳跃次数",
		"生成器保证一定可达；覆盖 n=1(0 次)、每步只能跳 1；brute_max_n=30。"),
	preset(80, "partition-labels", "划分字母区间", "贪心算法", 2, []string{"贪心", "字符串"}, "standard",
		"给定小写字母字符串，将其划分为尽可能多的片段使同一字母最多出现在一个片段中，按顺序输出各片段长度",
		"覆盖全不同字符、首尾相同字符、长度 1；一行空格分隔输出；brute_max_n=40。"),

	// 十五、动态规划 (10)
	preset(81, "climbing-stairs", "爬楼梯", "动态规划", 1, []string{"动态规划"}, "standard",
		"每次可爬 1 或 2 级台阶，求爬到第 n 级台阶的方案数（结果对 10^9+7 取模，或限制 1<=n<=90 用 int64）",
		"推荐限制 1<=n<=10^5 且结果对 1000000007 取模（或 1<=n<=90）；brute_max_n=20。"),
	preset(82, "pascals-triangle", "杨辉三角", "动态规划", 1, []string{"动态规划", "数组"}, "standard",
		"给定正整数 numRows（1<=numRows<=30），输出杨辉三角前 numRows 行",
		"每行数字用单个空格分隔；brute_max_n=20。"),
	preset(83, "house-robber", "打家劫舍", "动态规划", 2, []string{"动态规划"}, "standard",
		"给定非负整数数组表示每间房屋金额，不能偷窃相邻两间，求能偷窃到的最高总金额",
		"结果用 64 位整数；覆盖 n=1、n=2、全 0；brute_max_n=18。"),
	preset(84, "perfect-squares", "完全平方数", "动态规划", 2, []string{"动态规划", "数学"}, "standard",
		"给定正整数 n（1<=n<=10^5），求构成和为 n 的完全平方数的最少数量",
		"覆盖 n=1、本身是平方数、需要 4 个平方数（如 7, 15）；brute_max_n=60。"),
	preset(85, "coin-change", "零钱兑换", "动态规划", 2, []string{"动态规划", "背包"}, "standard",
		"给定不同面额硬币数组（长度 m<=12）和总金额 amount，求凑成 amount 的最少硬币数（凑不出输出 -1）",
		"覆盖 amount=0(0)、无解(-1)、贪心反例（如面额 1,3,4 目标 6）；brute_max_n=12（暴力解严格用小 amount<=18 和小 m<=4 避免指数 TLE）。"),
	preset(86, "word-break", "单词拆分", "动态规划", 2, []string{"动态规划", "字符串"}, "standard",
		"给定非空小写字符串 s 和字典 wordDict，判断 s 是否可拆分为若干字典中单词的拼接，输出 true 或 false",
		"覆盖不可拆分、单词重复使用、前缀重叠陷阱；brute_max_n=14。"),
	preset(87, "longest-increasing-subsequence", "最长递增子序列", "动态规划", 2, []string{"动态规划", "二分查找"}, "standard",
		"给定整数数组，求严格递增子序列的最大长度，要求 O(n log n) 最优解",
		"覆盖全相等(1)、严格递减(1)、负数、n=1；brute_max_n=14。"),
	preset(88, "maximum-product-subarray", "乘积最大子数组", "动态规划", 2, []string{"动态规划", "数组"}, "standard",
		"给定整数数组（限制答案在 64 位有符号整数内，如元素绝对值<=10 且 n<=18 或含 0 分段），求非空连续子数组最大乘积",
		"明确约束保证任意子数组乘积在 64 位整数范围内（如 n<=10^5 但非零连续段长度<=15 且 |a_i|<=10，生成器严格遵守），覆盖全负数、含 0、单负数；brute_max_n=40。"),
	preset(89, "partition-equal-subset-sum", "分割等和子集", "动态规划", 2, []string{"动态规划", "背包"}, "standard",
		"给定只含正整数的非空数组，判断是否可分割为两个元素和相等的子集，输出 true 或 false",
		"覆盖奇数总和(false)、单元素(false)、最大值超过总和一半；brute_max_n=14。"),
	preset(90, "longest-valid-parentheses", "最长有效括号", "动态规划", 3, []string{"动态规划", "栈"}, "standard",
		"给定仅包含 '(' 和 ')' 的字符串，求最长有效（格式正确且连续）括号子串的长度",
		"覆盖全 '('、全 ')'、空/长度为 1、多段拼接与嵌套；brute_max_n=40。"),

	// 十六、多维动态规划 (5)
	preset(91, "unique-paths", "不同路径", "多维动态规划", 2, []string{"动态规划", "组合数学"}, "standard",
		"m×n 网格从左上角走到右下角，每次只能向右或向下，求总路径数（对 10^9+7 取模）",
		"输入 m n（1<=m,n<=1000），结果对 1000000007 取模；覆盖 1×n、m×1；brute_max_n=10。"),
	preset(92, "minimum-path-sum", "最小路径和", "多维动态规划", 2, []string{"动态规划", "矩阵"}, "standard",
		"给定 m×n 非负整数网格，求从左上角到右下角（只能向右或向下）的路径数字总和最小值",
		"结果用 64 位整数；覆盖 1×1、单行、单列、全 0；brute_max_n=9。"),
	preset(93, "longest-palindromic-substring", "最长回文子串", "多维动态规划", 2, []string{"动态规划", "字符串"}, "standard",
		"给定仅含英文字母/数字的非空字符串，求最长回文子串",
		"多解消歧：若有多个最长回文子串，强制约定输出起始下标最小的那个！覆盖全相同、长度为 1、偶长回文；brute_max_n=50。"),
	preset(94, "longest-common-subsequence", "最长公共子序列", "多维动态规划", 2, []string{"动态规划", "字符串"}, "standard",
		"给定两个小写字母字符串，求它们最长公共子序列的长度",
		"覆盖完全不同(0)、完全相同、长度 1；brute_max_n=10。"),
	preset(95, "edit-distance", "编辑距离", "多维动态规划", 2, []string{"动态规划", "字符串"}, "standard",
		"给定两个小写字母字符串 word1 和 word2，求将 word1 转为 word2 的最少插入/删除/替换次数",
		"覆盖相等(0)、完全不同、单字符；brute_max_n=8。"),

	// 十七、技巧 (5)
	preset(96, "single-number", "只出现一次的数字", "技巧", 1, []string{"位运算", "数组"}, "standard",
		"给定非空整数数组，除某个元素只出现一次外其余每个元素均出现两次，找出该唯一元素",
		"生成器严格保证奇数长度且仅 1 个元素出现一次、其余成对；覆盖 n=1、负数、0；brute_max_n=100。"),
	preset(97, "majority-element", "多数元素", "技巧", 1, []string{"数组", "摩尔投票"}, "standard",
		"给定长度为 n 的整数数组（保证存在出现次数严格大于 floor(n/2) 的元素），找出该多数元素",
		"生成器严格保证存在多数元素；覆盖 n=1、负数、全相同；brute_max_n=100。"),
	preset(98, "sort-colors", "颜色分类", "技巧", 2, []string{"双指针", "排序"}, "standard",
		"给定仅包含 0、1、2 的整数数组，将其按升序排列并输出（荷兰国旗问题）",
		"覆盖全 0/全 1/全 2、缺某色、n=1；一行空格分隔输出；brute_max_n=100。"),
	preset(99, "next-permutation", "下一个排列", "技巧", 2, []string{"数组", "双指针"}, "standard",
		"给定整数数组，输出其字典序更大的下一个排列；若已是最大排列则输出升序最小排列",
		"覆盖严格降序（回绕到升序）、含重复元素、n=1；一行空格分隔输出；brute_max_n=8。"),
	preset(100, "find-the-duplicate-number", "寻找重复数", "技巧", 2, []string{"双指针", "二分查找"}, "standard",
		"给定长度为 n+1、元素均在 1..n 范围内的整数数组，其中只有一个整数重复出现（可能出现多次），找出该重复数",
		"生成器严格保证仅 1 个数字重复（可重复 >=2 次）；覆盖 n=1([1,1])、全部为同一数字；brute_max_n=100。"),
}
