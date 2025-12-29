# Chapter 04: 関数とパッケージ

コードを部品化して再利用するための**関数**と、ファイルを整理するための**パッケージ**について学びます。

## 1. 関数の定義

関数は `func` キーワードで定義します。

```go
func add(x int, y int) int {
    return x + y
}
```
- 引数の型は後ろに書きます (`x int`)。
- 戻り値の型も関数の後ろに書きます。

### 複数の戻り値

Go言語の特徴として、関数は**複数の値**を返すことができます。これはエラーハンドリングなどで頻繁に使います。

```go
func swap(a, b string) (string, string) {
    return b, a
}

func main() {
    x, y := swap("hello", "world")
    fmt.Println(x, y) // world hello
}
```

## 2. パッケージ (Packages)

Goのプログラムはパッケージ単位で管理されます。

- **`package main`**: 実行可能なアプリケーションのエントリーポイントになります。
- **その他のパッケージ名**: ライブラリとして機能します。

### 自作パッケージの作り方

今回は `calc` というディレクトリを作って、そこに計算用の関数を置いてみましょう。
別のフォルダにあるパッケージを使うには、Go Modulesの仕組みを使うのが標準的です。

1. **Go Modulesの初期化**
   ルートディレクトリ（`Chapter04_Functions`）で以下のコマンドを実行します。
   ```bash
   go mod init chapter04
   ```
   これで `go.mod` ファイルが作られ、パッケージ管理ができるようになります。

2. **ディレクトリ構成**
   ```
   Chapter04_Functions/
   ├── go.mod
   ├── main.go      (package main)
   └── calc/
       └── calc.go  (package calc)
   ```

3. **公開ルール**
   Goでは、変数名や関数名の**先頭が大文字**だと「他のパッケージからアクセス可能（Public）」、**小文字**だと「パッケージ内のみ（Private）」になります。
   - `func Add(...)` -> OK (公開)
   - `func add(...)` -> NG (非公開)

## 演習課題

1. `calc` パッケージに `Subtract` (引き算) と `Multiply` (掛け算) の関数を追加してください。
2. `main.go` からそれらの関数を呼び出して計算結果を表示してください。
