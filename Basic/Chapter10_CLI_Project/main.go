package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SearchResult は検索結果を保持する構造体
type SearchResult struct {
	FilePath string
	LineNum  int
	Line     string
}

func main() {
	// 1. 引数のチェック
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go [keyword] [directory]")
		return
	}

	keyword := os.Args[1]
	rootPath := os.Args[2]

	fmt.Printf("Searching for '%s' in '%s'...\n", keyword, rootPath)

	// 2. ディレクトリの走査
	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// ディレクトリはスキップ
		if d.IsDir() {
			return nil
		}

		// 3. ファイルの中身を検索
		results, err := searchInFile(path, keyword)
		if err != nil {
			fmt.Printf("Error reading %s: %v\n", path, err)
			return nil // エラーがあっても探索は続ける
		}

		// 4. 結果の表示
		for _, r := range results {
			fmt.Printf("Found: %s:%d: %s\n", r.FilePath, r.LineNum, strings.TrimSpace(r.Line))
		}

		return nil
	})

	if err != nil {
		fmt.Println("Error walking directory:", err)
	}
}

// ファイルを開いてキーワードを検索する関数
func searchInFile(path string, keyword string) ([]SearchResult, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []SearchResult
	scanner := bufio.NewScanner(file)
	lineNum := 1

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, keyword) {
			results = append(results, SearchResult{
				FilePath: path,
				LineNum:  lineNum,
				Line:     line,
			})
		}
		lineNum++
	}

	return results, scanner.Err()
}
