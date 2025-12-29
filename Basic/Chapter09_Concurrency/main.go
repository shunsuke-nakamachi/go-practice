package main

import (
	"fmt"
	"sync"
	"time"
)

// 1秒ごとにメッセージを表示する関数
func worker(name string, wg *sync.WaitGroup) {
	defer wg.Done() // 関数終了時にDoneを呼び出す

	for i := 1; i <= 3; i++ {
		fmt.Printf("%s: working %d...\n", name, i)
		time.Sleep(1 * time.Second) // 1秒待つ
	}
	fmt.Printf("%s: finished!\n", name)
}

func main() {
	var wg sync.WaitGroup

	// --- 1. GoroutineとWaitGroup ---
	fmt.Println("--- Start ---")

	wg.Add(2) // 2つのゴルーチンを待つ設定

	// Worker A を並行起動
	go worker("Worker A", &wg)

	// Worker B を並行起動
	go worker("Worker B", &wg)

	// ここで待たないとmainがすぐに終わってしまう
	fmt.Println("Waiting for workers...")
	wg.Wait() // 両方が終わるまで待機
	fmt.Println("All done!")

	// --- 2. Channel ---
	fmt.Println("\n--- Channel Demo ---")

	resultCh := make(chan int)

	go func() {
		sum := 0
		for i := 1; i <= 10; i++ {
			sum += i
		}
		// 計算結果をチャネルに送信
		resultCh <- sum
	}()

	// チャネルから結果を受信
	result := <-resultCh
	fmt.Println("Sum 1..10 =", result)

	// --- 演習課題 ---
	fmt.Println("\n--- 演習課題 ---")
	// 課題コードを書いてみましょう
}
