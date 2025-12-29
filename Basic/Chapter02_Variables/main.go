package main

import "fmt"

func main() {
	// 1. 変数の宣言方法
	var message string = "Goを学ぼう"
	fmt.Println(message)

	// 2. 短縮宣言 (よく使う)
	name := "初心者"
	level := 1
	fmt.Println("名前:", name)
	fmt.Println("レベル:", level)

	// 3. データ型と計算
	var x int = 10
	var y int = 20
	sum := x + y
	fmt.Println("合計:", sum)

	// 4. 定数
	const Title = "Go Programming"
	fmt.Println("タイトル:", Title)

	// 演習: ここに自分の課題コードを書いてみましょう

}
