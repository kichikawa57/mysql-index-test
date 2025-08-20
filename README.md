# MySQL Index Performance Test

このプロジェクトは、MySQLでのインデックスの効果を測定するためのツールです。

## 概要

5つの異なるクエリパターンについて、インデックスありとなしの性能を比較します：

1. **単一行検索** - emailによる検索
2. **範囲検索** - 年齢の範囲検索
3. **フィルタ検索** - 都市による絞り込み
4. **JOIN クエリ** - ユーザーと注文のJOIN
5. **ORDER BY クエリ** - ステータス絞り込み + 日付ソート

## クイックスタート

```bash
# リポジトリに移動
cd mysql-index-test

# テスト実行（推奨）
make test
```

## 主要コマンド

### 基本操作
```bash
make up          # 環境起動
make down        # 環境停止
make test        # パフォーマンステスト実行
make help        # 全コマンド一覧表示
```

### データベースリセット
```bash
make reset       # データベース完全リセット（推奨）
make reset-all   # 全体リセット（コンテナ再ビルド込み）
make reset-data  # テーブルデータのみリセット（高速）
```

### ユーティリティ
```bash
make mysql       # MySQLシェルに接続
make info        # データベース状況確認
make logs        # コンテナログ表示
make status      # コンテナ状況確認
```

## 手動実行（上級者向け）

```bash
# スクリプトを使用
./run.sh

# またはDocker Composeを直接使用
docker-compose up -d
sleep 30
docker-compose exec golang go run main.go
docker-compose down
```

## 構成

- **MySQL 8.0** - テスト用データベース
- **Golang** - パフォーマンステストアプリケーション
- **テストデータ**
  - users テーブル: 100,000レコード
  - orders テーブル: 500,000レコード

## 測定内容

各クエリについて以下を測定：

- インデックスなしの実行時間
- インデックスありの実行時間
- 性能向上率（%）

## 期待される結果

インデックスにより以下のような性能向上が期待されます：

- 単一行検索: 90%以上の向上
- 範囲検索: 70-80%の向上
- JOIN クエリ: 80-90%の向上
- ORDER BY: 50-70%の向上

実際の結果は、データの分布やクエリの複雑さによって変わります。

## トラブルシューティング

### データベースが正常に起動しない
```bash
make reset
```

### テストデータが正しく挿入されない
```bash
make reset-data
make test
```

### 全てをクリーンアップしたい
```bash
make clean  # 注意: 全データが削除されます
```

### MySQLに直接接続してデータを確認
```bash
make mysql
# MySQL内で以下を実行
SELECT COUNT(*) FROM users;
SELECT COUNT(*) FROM orders;
```