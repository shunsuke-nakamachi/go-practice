package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
)

// コンテキストにトレースIDを入れて引き回すシミュレーション
func main() {
	// JSON形式のハンドラー設定 (Go 1.21 で導入された slog)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// リクエストごとにユニークなIDを想定
	traceID := "req-abc-123"
	ctx := context.WithValue(context.Background(), "trace_id", traceID)

	fmt.Println("構造化ログのデモ:")
	processUser(ctx, "User_007")
}

func processUser(ctx context.Context, username string) {
	// コンテキストからIDを取り出す（本来はミドルウェアなどでやる）
	traceID := ctx.Value("trace_id").(string)

	slog.Info("processing user",
		"username", username,
		"trace_id", traceID,
		"status", "started",
	)

	// 何か処理...

	slog.Info("user processed successfully",
		"username", username,
		"trace_id", traceID,
		"status", "done",
	)
}

/*
Column: Go's Strength - slog パッケージ
Go 1.21 から標準ライブラリに `log/slog` が追加されました。
これにより、外部ライブラリを使わずとも、クラウドネイティブな開発に不可欠な
「構造化ログ（JSON等）」を高速かつ標準的な方法で出力できるようになりました。
*/
