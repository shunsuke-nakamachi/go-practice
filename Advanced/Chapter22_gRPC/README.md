# Chapter 22: gRPCとProtocol Buffers

マイクロサービス間を繋ぐ高速な「神経」である **gRPC** について学びます。

## 1. gRPCとは？

Googleが開発したRPC（Remote Procedure Call）フレームワークです。
「別のサーバーにある関数を、まるでローカルにある関数のように呼ぶ」ことができます。

### REST (HTTP/JSON) との違い

| | REST | gRPC |
| :--- | :--- | :--- |
| **形式** | JSON (テキスト) | Protocol Buffers (バイナリ) |
| **通信速度** | 普通（重い） | **爆速（軽い）** |
| **型** | 緩い（実行するまで不明） | **厳密（事前定義が必要）** |
| **ストリーミング** | 不向き | 得意 |

## 2. Protocol Buffers (Protobuf)

gRPCではデータの形を `.proto` という形式のファイルで定義します。これを **IDL (Interface Definition Language)** と呼びます。

```protobuf
syntax = "proto3";

package user;
option go_package = "./user";

service UserService {
  rpc GetUser (UserRequest) returns (UserResponse);
}

message UserRequest {
  string user_id = 1;
}

message UserResponse {
  string name = 1;
  int32 age = 2;
}
```

### Go's Strength: コード生成
この `.proto` ファイルから、Goの構造体や通信用のコードをコマンド一つで自動生成できます。
**人手で「APIドキュメント」を書く必要がなく、コードそのものがドキュメントになります。**

## 3. 実装の体験

実際には `protoc` というツールのインストールが必要ですが、ここでは雰囲気をつかむためのサンプルコードを `main.go` に用意しています。

- **サーバー側**: `.proto` で定義したメソッドの中身（ロジック）を書く。
- **クライアント側**: 自動生成されたコードを使って、サーバーを呼び出す。

## 演習課題

1. 上記の `message UserResponse` に `email` フィールドを追加するとしたら、タグ番号は何番にするべきでしょうか？
2. gRPCが「型に厳しい」ことが、なぜ大規模開発においてメリットになるのか考えてみてください。
