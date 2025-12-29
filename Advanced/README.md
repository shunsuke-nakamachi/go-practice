# Advanced: 発展編：マイクロサービス開発

ここでは、Go言語の真価が発揮される「マイクロサービス」について学びます。
なぜGoがGoogleやMercari、Netflixなどの大規模なシステムで採用されているのか、その理由をコードを通じて理解しましょう。

## 学習内容

- **通信**: 高速なサービス間通信を実現する gRPC
- **制御**: 分散システムを安定させる Context とタイムアウト
- **設計**: 変更に強くテストしやすい クリーンアーキテクチャ
- **運用**: サービスの状態を可視化する オブザーバビリティ
- **実践**: 複数サービスを連携させたシステムの構築

## 目次

1. [Chapter 21: マイクロサービス概論](Chapter21_Architecture/README.md)
   - Goがマイクロサービスに向いている理由
2. [Chapter 22: gRPCとProtocol Buffers](Chapter22_gRPC/README.md)
   - RESTを超えた高速通信の基礎
3. [Chapter 23: Contextパッケージの活用](Chapter23_Context/README.md)
   - タイムアウトとキャンセル伝播
4. [Chapter 24: クリーンアーキテクチャとDI](Chapter24_CleanArchitecture/README.md)
   - 疎結合なコンポーネント設計
5. [Chapter 25: サービス間通信](Chapter25_Communication/README.md)
   - Sync vs Async
6. [Chapter 26: 観測可能性 (Observability)](Chapter26_Observability/README.md)
   - ログ、メトリクス、トレース
7. [Chapter 27: 最終課題: ミニ・マイクロサービス](Chapter27_FinalProject/README.md)
   - 実践演習

---
Goの強みを使いこなし、プロの開発者の視点を身につけましょう！
