package main

import (
	"fmt"
)

// 本来は .proto ファイルから自動生成される構造体のイメージ
type UserRequest struct {
	UserID string
}

type UserResponse struct {
	Name string
	Age  int
}

// サーバー側の実装イメージ
type UserServiceServer struct{}

func (s *UserServiceServer) GetUser(req *UserRequest) (*UserResponse, error) {
	// ここにDBアクセスなどのロジックを書く
	fmt.Printf("[Server] GetUser called for ID: %s\n", req.UserID)

	// モックデータを返す
	return &UserResponse{
		Name: "Gopher Architect",
		Age:  15,
	}, nil
}

func main() {
	fmt.Println("gRPC サーバー/クライアントのシミュレーション")

	server := UserServiceServer{}

	// クライアント側からの呼び出しをシミュレート
	request := &UserRequest{UserID: "U001"}
	response, err := server.GetUser(request)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("[Client] Response received: Name=%s, Age=%d\n", response.Name, response.Age)
}

/*
Column: Go's Strength - 高速なコード生成
通常、gRPC開発では以下のようなコマンドを打ちます:
protoc --go_out=. --go-grpc_out=. user.proto

これにより、通信のための面倒なシリアル化・受信処理がすべて自動生成されます。
開発者は「ビジネスロジック（GetUserの中身）」だけに集中できるのがGo×gRPCの魅力です。
*/
