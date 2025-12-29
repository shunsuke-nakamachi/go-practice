package main

import (
	"fmt"
	"time"
)

// メッセージを送るシミュレーション
func main() {
	fmt.Println("非同期タスク処理のシミュレーション")

	// メッセージキューをチャネルで代用
	queue := make(chan string, 10)

	// ワーカー（別のサービスだと思ってください）を起動
	go worker(queue)

	// APIリクエストを受けたつもりで、タスクをキューに投げる
	tasks := []string{"メール送信", "画像変換", "集計処理"}
	for _, t := range tasks {
		fmt.Printf("[API] タスク '%s' を受け付けました\n", t)
		queue <- t // キューに送信（一瞬で終わる）
	}

	fmt.Println("[API] メインのレスポンスを返しました (タスクは裏で実行中)")

	// しばらく待って終了
	time.Sleep(5 * time.Second)
}

func worker(queue chan string) {
	for task := range queue {
		fmt.Printf("  [Worker] タスク '%s' を実行中...\n", task)
		time.Sleep(1 * time.Second) // 重い処理
		fmt.Printf("  [Worker] タスク '%s' 完了！\n", task)
	}
}

/*
Column: Go's Strength - 内部的なキューイング
本格的なマイクロサービスではKafkaなどの外部ツールを使いますが、
Go自身が強力なキューとして機能する「Channel」を持っているため、
小〜中規模な非同期処理なら外部ツール無しでも非常に洗練された実装が可能です。
*/
