# systemd-networkd-yaml 実装計画

## 概要

単一の YAML ファイルから systemd-networkd の設定ファイル群を生成する CLI ツール。

## 現状

- cobra による CLI スキャフォールドのみ実装済み
- サブコマンド・ビジネスロジック未実装

---

## フェーズ 1: コアライブラリ実装

### 1-1. YAML パーサー (`internal/config`)

#### config: 入力 YAML フォーマット

```yaml
10-br0.netdev:
  NetDev:
    Name: br0
    Kind: bridge
10-br0.network:
  Match:
    Name: br0
  Network:
    Address:
      - 192.168.1.1/24
```

#### config: 仕様

- ルートキー = 出力ファイル名（例: `10-br0.netdev`）
- 第 2 レベルキー = セクション名（例: `[NetDev]`）
- 第 3 レベルキー = 設定値キー
- 値がリストの場合、同一キーを複数行出力（systemd-networkd の複数値指定に対応）

#### config: 実装対象

```text
internal/config/
  config.go      # NetworkConfig 型定義・YAML 読み込み
  config_test.go
```

---

### 1-2. systemd-networkd ファイル生成 (`internal/generator`)

#### 出力フォーマット（INI 形式）

```ini
[NetDev]
Name=br0
Kind=bridge
```

#### generator: 仕様

- セクション順は YAML の記述順を維持
- キーの重複（リスト値）は同一キーを複数行展開
- 末尾改行あり

#### generator: 実装対象

```text
internal/generator/
  generator.go      # YAML → INI 変換ロジック
  generator_test.go
```

---

### 1-3. ファイルシステム操作 (`internal/network`)

#### network: 仕様

- 対象ディレクトリ: `/etc/systemd/network/`（デフォルト、変更可能）
- 既存ファイルの読み込み
- ファイルへの書き込み
- sync モード時の既存ファイル削除

#### network: 実装対象

```text
internal/network/
  network.go      # ディレクトリ読み書き
  network_test.go
```

---

## フェーズ 2: サブコマンド実装

### 2-1. `diff` コマンド (`cmd/diff.go`)

```text
networkctl-yaml diff [YAMLファイル]
```

#### diff: 仕様

1. YAML ファイルを読み込む
2. 設定ファイルを生成する（メモリ上）
3. `/etc/systemd/network/` の既存ファイルと比較
4. unified diff 形式で差分を標準出力へ表示
5. 差分がない場合は何も表示しない（終了コード 0）
6. 差分がある場合は終了コード 1 を返す（CI での利用を想定）

#### diff: 出力例

```diff
--- /etc/systemd/network/10-br0.netdev
+++ (generated) 10-br0.netdev
@@ -1,4 +1,4 @@
 [NetDev]
 Name=br0
-Kind=brid
+Kind=bridge
```

---

### 2-2. `apply` コマンド (`cmd/apply.go`)

```text
networkctl-yaml apply [--sync] [YAMLファイル]
```

#### apply: フラグ

| フラグ   | 説明 |
| -------- | ---- |
| `--sync` | 適用前に `/etc/systemd/network/` の既存ファイルを全て削除 |

#### apply: 仕様

1. YAML ファイルを読み込む
2. `--sync` 指定時: 対象ディレクトリ内の既存ファイルを削除
3. 生成した設定ファイルを対象ディレクトリへ書き込む
4. 書き込んだファイル名を標準出力へ表示

---

## フェーズ 3: CLI 整備

### 3-1. root コマンド更新 (`cmd/root.go`)

- `Short` / `Long` を実際の説明に更新
- 不要な `toggle` フラグ・viper 設定の削除
- コマンド名を `networkctl-yaml` に設定

### 3-2. 共通フラグ

| フラグ  | 説明 |
| ------- | ---- |
| `--dir` | 対象ディレクトリ（デフォルト: `/etc/systemd/network/`） |

---

## ディレクトリ構成（最終形）

```text
systemd-networkd-yaml/
├── main.go
├── cmd/
│   ├── root.go
│   ├── diff.go
│   └── apply.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   ├── generator/
│   │   ├── generator.go
│   │   └── generator_test.go
│   └── network/
│       ├── network.go
│       └── network_test.go
├── docs/
│   └── implementation-plan.md
├── go.mod
├── go.sum
└── README.md
```

---

## 実装順序

```text
フェーズ 1-1 (config) → フェーズ 1-2 (generator) → フェーズ 1-3 (network)
     ↓
フェーズ 2-1 (diff) → フェーズ 2-2 (apply)
     ↓
フェーズ 3 (CLI 整備)
```

各フェーズは TDD で実装する（テスト先行）。

---

## 依存パッケージ

| パッケージ                      | 用途               | 既存 |
| ------------------------------- | ------------------ | ---- |
| `go.yaml.in/yaml/v3`            | YAML パース        | ✅   |
| `github.com/spf13/cobra`        | CLI フレームワーク | ✅   |
| `github.com/pmezard/go-difflib` | unified diff 生成  | 追加 |
