package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// 2秒のタイムアウト付きコンテキストを作成
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 重い処理をシミュレート
	fmt.Println("重い処理を開始します...")
	result, err := heavyWork(ctx)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Result: %s\n", result)
}

func heavyWork(ctx context.Context) (string, error) {
	// 5秒かかる処理をシミュレート
	// 本来はSQLクエリやgRPC呼び出しが入る

	select {
	case <-time.After(5 * time.Second):
		// 処理が完了した場合
		return "Done!", nil

	case <-ctx.Done():
		// タイムアウトやキャンセルが発生した場合
		// ctx.Err() は context.DeadlineExceeded または context.Canceled を返す
		return "", ctx.Err()
	}
}

/*
Column: Go's Strength - シンプルな多重化
上記のように `select` 文の中で `ctx.Done()` チャネルを監視するだけで、
どんなに複雑な非同期処理でもきれいにキャンセル処理が書けます。
*/
