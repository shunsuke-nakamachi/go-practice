package main

import (
	"chapter04/calc" // go.modで定義したモジュール名/ディレクトリ名
	"fmt"
)

func main() {
	a := 10
	b := 5

	// calcパッケージのAdd関数を使う
	result := calc.Add(a, b)
	fmt.Println("足し算:", result)

	// 演習: calcパッケージに追加した関数を呼び出してみよう
	// sub := calc.Subtract(a, b)
	// fmt.Println("引き算:", sub)

	// 複数戻り値の例
	q, r := divMod(10, 3)
	fmt.Printf("10 ÷ 3 = %d あまり %d\n", q, r)
}

// 複数の値を返す関数
func divMod(a, b int) (int, int) {
	return a / b, a % b
}
