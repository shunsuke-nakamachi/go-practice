package main

import "fmt"

// 構造体の定義
type User struct {
	Name  string
	Email string
}

func main() {
	// 構造体の使用
	u1 := User{Name: "Taro", Email: "taro@example.com"}
	fmt.Printf("User: %+v\n", u1)

	// ポインタの基本
	number := 10
	fmt.Println("Before:", number)

	// 値渡し (変更されない)
	resetValue(number)
	fmt.Println("After Value Reset:", number)

	// ポインタ渡し (変更される)
	resetPointer(&number)
	fmt.Println("After Pointer Reset:", number)

	// --- 演習 ---
	fmt.Println("\n--- 演習課題 ---")
	// 1. 値を2倍にする関数
	// val := 5
	// double(&val)

	// 2. Book構造体の割引
	// b := Book{Title: "Go入門", Price: 3000}
	// Discount(&b) ...
}

func resetValue(val int) {
	val = 0
}

func resetPointer(val *int) {
	*val = 0
}

// 演習用の関数や構造体をここに定義しましょう
