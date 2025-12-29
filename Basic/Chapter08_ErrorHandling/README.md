# Chapter 08: エラーハンドリング

Go言語には「例外 (Exception)」がありません。代わりに、**値を戻り値として返す**ことでエラーを表現します。

## 1. エラーを返す関数

Goの関数は、結果と一緒に `error` 型の値を返すのが慣習です。

```go
import "errors"

func Divide(a, b int) (int, error) {
    if b == 0 {
        // エラーを作成して返す
        return 0, errors.New("cannot divide by zero")
    }
    return a / b, nil // エラーがない場合は nil を返す
}
```

## 2. エラーのチェック

関数を呼び出した側では、必ずエラーチェックを行います。

```go
result, err := Divide(10, 0)
if err != nil {
    // エラーが起きた場合の処理
    fmt.Println("エラーが発生しました:", err)
    return // 処理を中断するなど
}
// エラーがない場合の処理
fmt.Println("結果:", result)
```

## 3. エラーの作成

- `errors.New("メッセージ")`: シンプルなエラーメッセージ
- `fmt.Errorf("code %d failed", code)`: フォーマット付きのエラーメッセージ

## 演習課題

`main.go` で以下の課題を行ってください。

1. **エラー判定**: 数字を受け取り、もし負の数ならエラーを返す関数 `Sqrt(x float64) (float64, error)` を作ってみましょう（中身の計算は `math.Sqrt` を使うか、模擬的に計算するシミュレーションでもOKです）。
2. **実践**: ユーザー入力を受け取る想定で、不適切な入力に対してカスタムエラーを返す処理を書いてみましょう。
