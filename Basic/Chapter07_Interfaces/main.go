package main

import (
	"fmt"
)

// --- メソッドの例 ---
type Counter struct {
	Count int
}

// ポインタレシーバ: 内部の値を変更する
func (c *Counter) Increment() {
	c.Count++
}

// 値レシーバ: 値を参照するだけ
func (c Counter) Show() {
	fmt.Println("Count:", c.Count)
}

// --- インターフェースの例 ---
// Animal インターフェースは、Soundメソッドを持っているものを指す
type Animal interface {
	Sound()
}

type Dog struct {
	Name string
}

func (d Dog) Sound() {
	fmt.Println(d.Name, "はワンと鳴く")
}

type Cat struct {
	Name string
}

func (c Cat) Sound() {
	fmt.Println(c.Name, "はニャーと鳴く")
}

// どんなAnimalでも受け取って鳴かせる関数
func MakeNoise(a Animal) {
	a.Sound()
}

func main() {
	// 1. メソッド
	c := Counter{Count: 0}
	c.Increment()
	c.Increment()
	c.Show()

	// 2. インターフェース
	pochi := Dog{Name: "Pochi"}
	tama := Cat{Name: "Tama"}

	MakeNoise(pochi)
	MakeNoise(tama)

	// --- 演習 ---
	fmt.Println("\n--- 演習課題 ---")
	// Rectangle struct ...
	// Circle struct ...
	// Shape interface ...
}
