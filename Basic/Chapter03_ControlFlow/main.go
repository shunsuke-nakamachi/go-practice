package main

import "fmt"

func main() {
	// 1. if文
	number := 10
	if number%2 == 0 {
		fmt.Println(number, "は偶数です")
	} else {
		fmt.Println(number, "は奇数です")
	}

	// 2. for文
	fmt.Println("--- カウントアップ ---")
	for i := 1; i <= 3; i++ {
		fmt.Println(i)
	}

	// 3. switch文
	fmt.Println("--- 信号機 ---")
	signal := "blue"
	switch signal {
	case "red":
		fmt.Println("止まれ")
	case "yellow":
		fmt.Println("注意")
	case "green", "blue":
		fmt.Println("進め")
	}

	// 4. defer
	fmt.Println("--- Defer Demo ---")
	defer fmt.Println("すべての処理が終わりました (defer)") // main関数の最後に実行される

	// 演習: FizzBuzz
	fmt.Println("--- FizzBuzz Challenge ---")
	for i := 1; i <= 20; i++ {
		// ここにif文を追加してFizzBuzzを完成させてください
		// ヒント: 15の倍数 (i % 15 == 0) を最初にチェックするか、
		// 3の倍数かつ5の倍数で判定します。

		fmt.Println(i) // そのまま数字を表示（条件に合わせて書き換えてね）
	}
}
