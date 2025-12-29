# Chapter 03: 制御構文

プログラムの流れを変えるための**制御構文**（条件分岐や繰り返し）を学びます。
Go言語の制御構文は非常にシンプルで、種類が少ないのが特徴です。

## 1. 条件分岐 (`if`)

条件によって処理を分ける場合に使います。条件式を `()` で囲む必要はありません。

```go
score := 85

if score >= 80 {
    fmt.Println("Great!")
} else if score >= 60 {
    fmt.Println("Good")
} else {
    fmt.Println("Fight!")
}
```

## 2. 繰り返し (`for`)

Go言語には `while` 文がありません。繰り返し処理はすべて `for` を使います。

### 基本的な `for` ループ

```go
for i := 0; i < 5; i++ {
    fmt.Println(i)
}
```

### `while` のように使う `for`

条件式だけ書くと、他言語の `while` と同じ動きになります。

```go
count := 0
for count < 3 {
    fmt.Println(count)
    count++
}
```

### 無限ループ

条件を書かないと無限ループになります。 `break` で抜けます。

```go
for {
    // 処理
    break // ループを抜ける
}
```

## 3. 分岐 (`switch`)

特定の値によって処理を振り分ける場合に使います。 `case` ごとに `break` を書く必要はありません（自動で break されます）。

```go
day := "Sunday"

switch day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Weekday")
}
```

## 4. 遅延実行 (`defer`) **重要**

`defer` をつけると、その関数が終了する直前まで実行を遅らせることができます。
ファイルを閉じる処理や、後始末によく使われます。

```go
func main() {
    defer fmt.Println("終了") // 最後に実行される
    fmt.Println("開始")
}
// 出力:
// 開始
// 終了
```

## 演習課題 (main.go)

`main.go` に FizzBuzz問題の実装例があります。これを完成させてみましょう。

**FizzBuzzのルール:**
1. 1から20までの数字を順番に表示する。
2. 3の倍数のときは数字の代わりに "Fizz" と表示する。
3. 5の倍数のときは数字の代わりに "Buzz" と表示する。
4. 3と5の両方の倍数（15など）のときは "FizzBuzz" と表示する。
