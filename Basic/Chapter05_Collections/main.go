package main

import "fmt"

func main() {
	// 【1. 配列とスライス】
	// 配列 (固定長)
	var arr [3]string = [3]string{"A", "B", "C"}
	fmt.Println("配列:", arr)

	// スライス (可変長)
	slice := []int{10, 20, 30}
	fmt.Println("スライス(初期):", slice)

	// 要素の追加
	slice = append(slice, 40)
	fmt.Println("スライス(追加後):", slice)

	// Rangeループ
	for i, v := range slice {
		fmt.Printf("index: %d, value: %d\n", i, v)
	}

	// 【2. マップ】
	currencies := map[string]string{
		"Japan": "Yen",
		"USA":   "Dollar",
		"UK":    "Pound",
	}

	fmt.Println("--- Map Demo ---")
	// 追加
	currencies["China"] = "Yuan"

	// 取得と存在チェック
	country := "France"
	currency, ok := currencies[country]
	if ok {
		fmt.Println(country, "の通貨は", currency)
	} else {
		fmt.Println(country, "のデータはありません")
	}

	// 削除
	delete(currencies, "UK")

	// マップのループ (順序はランダム)
	for k, v := range currencies {
		fmt.Printf("%s -> %s\n", k, v)
	}

	// --- 演習 ---
	fmt.Println("\n--- 演習課題 ---")
	// 1. 平均点の計算
	// scores := map[string]int{"UserA": 10, ...}
	// ...

	// 2. 偶数の抽出
	// numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// evens := []int{}
	// ... (forとifを使ってevensに追加)
}
