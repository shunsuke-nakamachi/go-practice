# Chapter 07: メソッドとインターフェース

Go言語におけるオブジェクト指向プログラミングの核となる機能です。

## 1. メソッド (Methods)

型に関連付けられた関数をメソッドと呼びます。

```go
type Dog struct {
    Name string
}

// Dog型に対するメソッドの定義
// (d Dog) の部分を「レシーバ」と呼びます
func (d Dog) Bark() {
    fmt.Println(d.Name + ": Bow wow!")
}

func main() {
    pochi := Dog{Name: "Pochi"}
    pochi.Bark() // メソッドの呼び出し
}
```

### ポインタレシーバと値レシーバ

- **値レシーバ** `(d Dog)`: 呼び出し時にコピーが発生します。メソッド内で値を変更しても元の変数には影響しません。
- **ポインタレシーバ** `(d *Dog)`: 元の変数を変更したい場合や、大きな構造体を扱う場合に使います。

```go
func (d *Dog) Rename(newName string) {
    d.Name = newName // 元の構造体のフィールドが書き換わる
}
```

## 2. インターフェース (Interfaces)

「何ができるか（メソッドの集まり）」を定義したものです。Goのインターフェースは**明示的に `implements` と書く必要がありません**（ダックタイピング）。

```go
// 「Speakメソッドを持つもの」という定義
type Speaker interface {
    Speak() string
}

type Cat struct{}
func (c Cat) Speak() string { return "Meow" }

type Robot struct{}
func (r Robot) Speak() string { return "Beep Boop" }

func main() {
    // Speaker型の変数には、Speakメソッドを持つどんな型でも入る
    var s Speaker
    
    s = Cat{}
    fmt.Println(s.Speak()) // Meow
    
    s = Robot{}
    fmt.Println(s.Speak()) // Beep Boop
}
```

## 演習課題

`main.go` で以下の課題を行ってください。

1. **基本メソッド**: `Rectangle` (長方形) 構造体 (Width, Height float64) を定義し、面積を計算する `Area()` メソッドを実装してください。
2. **インターフェース**: `Shape` インターフェース (Area() float64 を持つ) を定義し、`Rectangle` と `Circle` (円) の両方でこのインターフェースを実装してください。スライスの `[]Shape` を作ってループで面積を表示してみましょう。
