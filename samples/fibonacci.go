package main

//斐波那契数列的几种实现，用于测试 Go 代码高亮。

import "fmt"

// FibRecursive 递归实现（简洁但慢，O(2^n)）
func FibRecursive(n int) int {
	if n < 2 {
		return n
	}
	return FibRecursive(n-1) + FibRecursive(n-2)
}

// FibIterative 迭代实现（O(n)，推荐）
func FibIterative(n int) int {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}

// FibMemo 记忆化递归（O(n)，空间换时间）
func FibMemo(n int) int {
	cache := map[int]int{0: 0, 1: 1}
	var fib func(int) int
	fib = func(k int) int {
		if v, ok := cache[k]; ok {
			return v
		}
		cache[k] = fib(k-1) + fib(k-2)
		return cache[k]
	}
	return fib(n)
}

func main() {
	for _, n := range []int{10, 20, 30} {
		fmt.Printf("fib(%d) = %d (iterative)\n", n, FibIterative(n))
	}
}
