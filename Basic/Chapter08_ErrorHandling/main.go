package main

import (
	"errors"
	"fmt"
)

// 割り算を行う関数
// 成功時: 商, nil
// 失敗時: 0, error
func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("0で割ることはできません")
	}
	return a / b, nil
}

func main() {
	// 成功パターン
	val, err := safeDivide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", val)
	}

	// 失敗パターン
	val2, err2 := safeDivide(10, 0)
	if err2 != nil {
		fmt.Println("Error:", err2) // ここに入ります
	} else {
		fmt.Println("10 / 0 =", val2)
	}

	// fmt.Errorf の使用例
	err3 := fmt.Errorf("user %s not found (id: %d)", "UserA", 123)
	fmt.Println("Formatted Error:", err3)

	// --- 演習 ---
	fmt.Println("\n--- 演習課題 ---")
	// Sqrt関数の実装と呼び出し
	// ...
}
