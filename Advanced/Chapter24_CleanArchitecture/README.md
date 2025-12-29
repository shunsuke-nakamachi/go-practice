# Chapter 24: クリーンアーキテクチャと依存性注入 (DI)

数年経ってもメンテナンスしやすく、テストが書きやすい「設計」について学びます。

## 1. クリーンアーキテクチャとは？

ビジネスルール（核となるロジック）を、外部の技術（DB、Webフレームワーク、外部API）から分離する設計手法です。

- **Entities**: ビジネスの純粋なデータ構造（例：User, Order）。
- **Usecases / Interactors**: ビジネスのロジック（例：User登録。DBに保存してメールを送る）。
- **Interfaces / Adapters**: DBや外部APIとの具体的なやり取り。

## 2. なぜ Go でこれが必要か？

マイクロサービスは、将来的に「DBをMySQLからAmazon DynamoDBに変えたい」といった変更が起きやすいです。
クリーンアーキテクチャを採用していると、**内部のロジックを1文字も変えずに、DBの接続部分だけを差し替える**ことができます。

### Go's Strength: Implicit Interfaces
Goのインターフェースは「明示的に `implements` と書かなくて良い」という特徴があります。これが設計に非常に役立ちます。

```go
// Usecaseが必要とする保存機能を定義
type UserRepository interface {
    Save(user *User) error
}

// Usecaseはこの「インターフェース」だけに依存する
type UserUsecase struct {
    repo UserRepository
}
```

## 3. 依存性注入 (DI)

「どのDBを使うか」などの具象クラスを外から渡してあげることを DI と呼びます。
これにより、テストのときは「本物のDB」ではなく「偽物のDB（モック）」を渡すことが非常に簡単になります。

## 演習課題

1. あなたが「注文システム」を作るなら、Entities、Usecases、Adapters にそれぞれ何を配置するか考えてみてください。
2. インターフェースを使わずに直接DBクライアントをロジックの中に書いてしまった場合、どのようなデメリットがあるか説明してください。
