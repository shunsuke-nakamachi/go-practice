# Chapter 05: コレクション (複合データ型)

複数のデータをまとめて扱うための型について学びます。
特に**スライス**と**マップ**はGo言語で非常に重要です。

## 1. 配列 (Array)

長さが固定された並びです。サイズを変更できないため、Goではあまり使われません。

```go
var a [5]int // 要素数5の整数配列。初期値はすべて0
a[0] = 10
```

## 2. スライス (Slice) **重要**

配列と似ていますが、**長さが可変**です。実務ではこちらをほぼ使います。

### 定義と初期化

```go
// []の中に数字を書かない
var numbers []int

// 初期値を与えて作成
fruits := []string{"Apple", "Banana"}
```

### 操作

- **追加**: `append` 関数を使います（元のスライスを変更するのではなく、新しいスライスを返します）。
  ```go
  fruits = append(fruits, "Orange")
  ```

- **長さと容量**: `len(s)` で長さ（要素数）を取得できます。

- **部分切り出し (Slice Operator)**: `s[start:end]`
  ```go
  nums := []int{1, 2, 3, 4, 5}
  part := nums[1:3] // index 1から3の直前まで -> {2, 3}
  ```

## 3. マップ (Map)

キーと値のペアを保存するデータ構造です（他言語の連想配列、辞書、Hash）。

### 定義と初期化

```go
// make関数で作るのが一般的
scores := make(map[string]int)
scores["Alice"] = 90
scores["Bob"] = 80

// リテラルで初期化
colors := map[string]string{
    "red": "#ff0000",
    "blue": "#0000ff",
}
```

### 操作

- **取得**: `value := map[key]`
- **削除**: `delete(map, key)`
- **存在確認**: 2つ目の戻り値で確認できます。
  ```go
  val, ok := scores["Charlie"]
  if !ok {
      fmt.Println("Charlieはいません")
  }
  ```

## 4. Rangeループ

コレクションの要素を順番に処理するには `range` を使います。

```go
for index, value := range fruits {
    fmt.Println(index, value)
}

for key, value := range scores {
    fmt.Println(key, value)
}
```

## 演習課題

`main.go` を使って以下の課題に取り組んでください。

1. **平均点の計算**: `map[string]int` を定義して、3人分のテストの点数を入れ、その平均点を計算して表示してください。
2. **スライスの操作**: 1から10までの整数が入ったスライスを作成し、そこから「偶数だけ」を取り出した新しいスライスを作成して表示してください。
