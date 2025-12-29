package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"
)

// --- Domain ---
type User struct {
	ID   string
	Name string
}

// OrderUsecase はビジネスロジックを担当
type OrderUsecase struct {
	userClient ExternalUserClient // 依存性注入(DI)
}

// ExternalUserClient は他のサービスとの通信を抽象化するインターフェース
type ExternalUserClient interface {
	CheckUser(ctx context.Context, id string) (*User, error)
}

// --- Implementation ---

// MockUserServiceClient は User Service の代わり
type MockUserServiceClient struct{}

func (m *MockUserServiceClient) CheckUser(ctx context.Context, id string) (*User, error) {
	// 通信の遅延をシミュレート
	select {
	case <-time.After(500 * time.Millisecond):
		slog.Info("User Service: check user success", "user_id", id)
		return &User{ID: id, Name: "Gopherさん"}, nil
	case <-ctx.Done():
		slog.Warn("User Service: request canceled/timeout")
		return nil, ctx.Err()
	}
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, userID string, item string) error {
	traceID := ctx.Value("trace_id").(string)

	slog.Info("Order Service: Creating order", "item", item, "user_id", userID, "trace_id", traceID)

	// User Service を呼び出す (300ms 制限をつけてみる)
	childCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()

	user, err := u.userClient.CheckUser(childCtx, userID)
	if err != nil {
		slog.Error("Order Service: failed to check user", "error", err, "trace_id", traceID)
		return fmt.Errorf("user validation failed: %w", err)
	}

	slog.Info("Order Service: order completed!", "user", user.Name, "trace_id", traceID)
	return nil
}

// --- Main ---

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// セットアップ
	userClient := &MockUserServiceClient{}
	orderService := OrderUsecase{userClient: userClient}

	// リクエストのシミュレーション
	fmt.Println("=== マイクロサービス連携シミュレーション開始 ===")

	ctx := context.WithValue(context.Background(), "trace_id", "T-1000")

	// 1. 成功するケース (タイムアウトを短くしてわざと失敗させてみよう)
	err := orderService.CreateOrder(ctx, "U1", "Go Official T-shirt")
	if err != nil {
		fmt.Printf("\n結果: 失敗 (%v)\n", err)
	} else {
		fmt.Println("\n結果: 成功！")
	}

	fmt.Println("\n=== シミュレーション終了 ===")
}
