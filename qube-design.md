# qube - project = OS

## 概要

qubeは、プロジェクトごとに隔離された開発環境（OS）を提供するCLIツール。
1つのYAMLファイルでプロジェクトに必要なすべてを宣言し、`qube up` で即座に使える状態にする。

**思想:** プロジェクトのディレクトリに入ったら、そのプロジェクト専用の世界がある。ホストは汚さない。

---

## 設定ファイル

```yaml
# qube.yaml - これがプロジェクトの全て
name: my-saas
packages:
  - go@1.22
  - node@20
  - postgres@15
  - redis@7
```

### ルール

- ファイル名は `qube.yaml`
- 必須フィールドは `name` と `packages` のみ
- packages にはツール（go, node, protoc等）もサービス（postgres, redis等）も区別なく書く
- qubeがパッケージの種類を自動判別し、ツールはPATHに、サービスはデーモンとして起動する
- ポート、ENV、ユーザー/パスワードはすべて自動で決定される
- 外部API（Stripe等）の接続情報はqubeの管轄外。アプリが自由に管理する

---

## 自動生成ディレクトリ

`qube up` 実行時に `.qube/` ディレクトリが生成される。

```
.qube/
  env              # 自動生成された接続情報（qubeが起動したサービスのみ）
  status.json      # 起動状態
  generated/       # バックエンド固有の生成物（docker-compose.yml, flake.nix等）
```

### .qube/env の例

```bash
# .qube/env (自動生成)
# postgres@15
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=qube
POSTGRES_PASSWORD=qube
POSTGRES_DB=my_saas_dev
DATABASE_URL=postgres://qube:qube@localhost:5432/my_saas_dev

# redis@7
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_URL=redis://localhost:6379
```

### 責任範囲

| 担当 | 内容 |
|------|------|
| qubeが管理 | qubeが起動したサービスの接続情報、ポート、ツールのPATH |
| アプリが管理 | 外部APIキー、アプリ固有の設定、.env等 |

---

## CLIコマンド

### ライフサイクル

| コマンド | 説明 |
|---------|------|
| `qube init` | qube.yaml を生成 |
| `qube up` | OS起動（パッケージ解決 → サービス起動 → シェル突入） |
| `qube down` | OS停止（全サービス停止） |
| `qube destroy` | OS削除（データ含め完全消去） |

### 日常操作

| コマンド | 説明 |
|---------|------|
| `qube shell` | 起動済みのOSに入る（別ターミナルから） |
| `qube status` | 起動状態を確認 |
| `qube run [cmd]` | OS内でワンショット実行 |

### パッケージ管理

| コマンド | 説明 |
|---------|------|
| `qube add [pkg@ver]` | パッケージ追加（qube.yaml に書き込み） |
| `qube remove [pkg]` | パッケージ削除 |
| `qube list` | インストール済み一覧 |
| `qube search [query]` | 利用可能パッケージを検索 |

### 使用例

```bash
# 新規プロジェクト
$ mkdir my-saas && cd my-saas
$ qube init
$ qube add go@1.22 node@20 postgres@15 redis@7
$ qube up

# 翌日
$ cd my-saas
$ qube up

# 別ターミナルで
$ cd my-saas
$ qube shell

# チームメンバーが clone したとき
$ git clone ...
$ cd my-saas
$ qube up          # 同じ環境が立ち上がる

# ワンショット実行
$ qube run go test ./...
$ qube run psql -c "SELECT 1"

# 状態確認
$ qube status
  my-saas (running)
  ─────────────────────────
  tools:
    go       1.22.5    ✓
    node     20.14.0   ✓
  services:
    postgres 15.7      ✓  localhost:5432
    redis    7.2.5     ✓  localhost:6379
  env:
    .qube/env          (auto-generated)
```

---

## アーキテクチャ

### バックエンド

qubeは Docker と Nix の両方をバックエンドとしてサポートする。
バックエンドの選択は自動検出（Docker優先）またはqube.yamlで明示指定可能。

```
qube.yaml
   │
   ▼
┌─────────┐
│  qube   │  パッケージ解決・分類
│  core   │  (tool or service?)
└────┬────┘
     │
     ├──── Docker backend ──→ docker-compose.yml 生成 → docker compose up
     │
     └──── Nix backend ────→ flake.nix 生成 → nix develop
```

### パッケージの自動分類

| パッケージ | 種類 | 挙動 |
|-----------|------|------|
| go, node, python, rust | tool | PATHに追加 |
| postgres, mysql, redis, mongo | service | デーモン起動 + 接続情報生成 |
| protoc, golangci-lint, pnpm | tool | PATHに追加 |

分類はパッケージレジストリ（内蔵）で定義。

---

## 実装言語・技術

- **言語:** Go
- **CLIフレームワーク:** cobra
- **YAML解析:** gopkg.in/yaml.v3
- **Docker操作:** docker/docker client SDK
- **ライセンス:** MIT（予定）

---

## 原則

1. **ホストを汚さない** - すべてコンテナまたはNixの隔離環境内で動作する
2. **1ファイルで完結** - qube.yaml だけがプロジェクトの環境定義
3. **規約ベース** - パッケージ名を書くだけでポート・ENV・ヘルスチェックはデフォルト付与
4. **qubeの外は自由** - 外部APIキーやアプリ固有設定はアプリが管理する
5. **git clone → qube up** - チームの誰でも同じ環境を再現できる
