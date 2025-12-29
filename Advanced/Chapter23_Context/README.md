# Chapter 23: Contextパッケージの活用

マイクロサービスにおいて最強の武器の一つである `context` パッケージについて学びます。

## 1. なぜ Context が必要なのか？

分散システムでは、あるサービス(A)が別のサービス(B)を呼び、さらにそれが(C)を呼ぶ…という連鎖が起きます。
もしサービス(C)が非常に重くて1分かかっているとき、ユーザーが途中でブラウザを閉じたり諦めたりしたらどうすべきでしょうか？

- **Contextなし**: 各サービスは重い処理を最後まで続けてしまい、CPUやメモリを無駄に消費します。
- **Contextあり**: 呼び出し元が「キャンセル」を発信すると、下流のすべてのサービスに一瞬で伝わり、即座に処理を中断できます。

### Go's Strength: キャンセルの伝播
Goの標準ライブラリの多く（HTTP, SQL, gRPCなど）は `context.Context` を第一引数に取るように設計されています。これにより、システム全体で足並みを揃えて処理を止めることができます。

## 2. Contextの主な機能

### タイムアウト (Timeout)
「この処理は3秒以内に終わらなければエラーにする」という設定ができます。

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel() // 終わったらリソースを解放
```

### キャンセル (Cancellation)
手動で処理を止めたい場合に使います。

```go
ctx, cancel := context.WithCancel(context.Background())
// ... 何かあったら ...
cancel()
```

## 3. 実装のポイント

Goの格言に **「Contextは関数の最初の引数に渡しなさい (Context flows through your program)」** というものがあります。

```go
func GetData(ctx context.Context, id string) error {
    // ctx を使って次の処理を呼ぶ
    return someAPI(ctx, id)
}
```

## 演習課題

1. なぜ `defer cancel()` を必ず呼ぶ必要があるのでしょうか？（ヒント：リソースリーク）
2. 3つのゴルーチンを同時に走らせ、どれか1つが成功したら残りをすべてキャンセルする、という構成にするにはどうすればいいか考えてみましょう。
