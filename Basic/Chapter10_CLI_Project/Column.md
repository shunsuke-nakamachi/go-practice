# Column: CLIツールのその先へ (Chapter 10)

## 本格的なCLIフレームワーク
今回のチャプターでは標準の `flag` パッケージを使いましたが、さらに複雑なサブコマンド（`git commit` `git push` のような）を持つツールを作るなら、サードパーティ製のライブラリが便利です。

- **Cobra** (`github.com/spf13/cobra`): 現在デファクトスタンダードと言えるライブラリ。KubernetesやHugo、GitHub CLIなど多くの有名ツールで使われています。
- **Urfave CLI** (`github.com/urfave/cli`): シンプルで使いやすいライブラリ。

## シングルバイナリの魅力
Go言語で作ったツールは、コンパイルすると（基本的には）依存ライブラリを含んだ1つの実行ファイルになります。
PythonやRubyのように実行環境（ランタイム）を相手のPCにインストールしてもらう必要がありません。
`GOOS=linux GOARCH=amd64 go build` のように環境変数を指定するだけで、MacからLinux用のバイナリを簡単に作れる（クロスコンパイル）のもGoの強力な武器です。
