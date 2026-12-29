<div align="center">
  <img src="./assets/cqlai-logo.svg" alt="CQLAI Logo" width="400">

  # CQLAI - モダンなCassandra® CQLシェル

  [![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
  [![Go Version](https://img.shields.io/github/go-mod/go-version/axonops/cqlai)](https://golang.org/)
  [![GitHub Issues](https://img.shields.io/github/issues/axonops/cqlai)](https://github.com/axonops/cqlai/issues)
  [![GitHub Discussions](https://img.shields.io/github/discussions/axonops/cqlai)](https://github.com/axonops/cqlai/discussions)
  [![GitHub Stars](https://img.shields.io/github/stars/axonops/cqlai)](https://github.com/axonops/cqlai/stargazers)
</div>

**CQLAI**は、Goで構築された高速でポータブルなCassandra(CQL)対話型ターミナルです。高度なターミナルUI、クライアント側コマンドパース、生産性向上機能を備えた、`cqlsh`の最新で使いやすい代替ツールを提供します。

**AI機能は完全にオプションです** - CQLAIはAI設定やAPIキーなしでも、スタンドアロンのCQLシェルとして完璧に動作します。

**MCPサーバー内蔵** - `cqlai mcp` を使うと、Claude CodeなどのAIアシスタントが [Model Context Protocol](https://modelcontextprotocol.io) を通してクラスタを読み取れます。データやスキーマを変更することはありません。変更は提案され、実行するのはあなたです。[MCPサーバー](#mcpサーバー)を参照してください。

<div align="center">
  <video src="https://github.com/user-attachments/assets/334bd302-3152-4f48-9d2d-ed617e8d86d3" controls width="100%" style="max-width: 800px;">
    Your browser does not support the video tag.
  </video>
</div>

<div align="center">
  <img src="./assets/cqlai-mcp.png" alt="cqlai mcpを通してAIアシスタントがクラスタのキースペースを一覧表示している様子" width="100%" style="max-width: 800px;">
</div>

<div align="center">

### 100% 無料 & オープンソース
**隠れたコストなし • プレミアム層なし • ライセンスキー不要**

完全な透明性を持つコミュニティ主導の開発

</div>

元々のcqlshコマンドは[Apache Cassandra](https://cassandra.apache.org/)プロジェクトでPythonで書かれており、システムにPythonのインストールが必要です。cqlaiは単一の実行可能バイナリにコンパイルされ、外部依存関係を必要としません。このプロジェクトは以下のプラットフォーム向けのバイナリを提供しています:

- Linux x86-64
- macOS x86-64
- Windows x86-64
- Linux aarch64
- macOS arm64


美しいターミナルUIには[Bubble Tea](https://github.com/charmbracelet/bubbletea)、[Bubbles](https://github.com/charmbracelet/bubbles)、[Lip Gloss](https://github.com/charmbracelet/lipgloss)が使用されています。最新のCassandra機能を実装しているcassandra gocqlドライバーチーム[gocql](https://github.com/apache/cassandra-gocql-driver)に感謝します。

## 目次

- [プロジェクトの状況](#プロジェクトの状況)
- [機能](#機能)
- [インストール](#インストール)
- [使用方法](#使用方法)
- [利用可能なコマンド](#利用可能なコマンド)
- [設定](#設定)
  - [設定の優先順位](#設定の優先順位)
  - [CQLSHRC互換性](#cqlshrc互換性)
  - [CQLAI JSON設定](#cqlai-json設定)
  - [CQLAI内から設定を編集する](#cqlai内から設定を編集する)
  - [設定ファイルの場所](#設定ファイルの場所)
  - [環境変数](#環境変数)
- [AI駆動のクエリ生成](#ai駆動のクエリ生成)
- [MCPサーバー](#mcpサーバー)
- [Apache Parquetサポート](#apache-parquetサポート)
- [既知の制限事項](#既知の制限事項)
- [開発](#開発)
- [技術スタック](#技術スタック)
- [謝辞](#謝辞)
- [コミュニティ & サポート](#コミュニティ--サポート)
- [ライセンス](#ライセンス)
- [法的通知](#法的通知)

---

## プロジェクトの状況

**CQLAIは本番環境対応**であり、Cassandraクラスタを使用した開発、テスト、本番環境で活発に使用されています。このツールは、拡張機能とパフォーマンスを備えた`cqlsh`の完全で安定した代替品を提供します。

### 動作機能
- すべてのコアCQL操作とクエリ
- 完全なメタコマンドサポート(`DESCRIBE`、`SHOW`、`CONSISTENCY`など)
- クライアント側コマンドパース(軽量、ANTLRに依存しない)
- `COPY TO/FROM`によるデータインポート/エクスポート(CSVおよびParquet形式)
- SSL/TLS接続と認証
- ユーザー定義型(UDT)と複雑なデータ型
- スクリプトと自動化のためのバッチモード
- 効率的なデータ交換のためのApache Parquet形式サポート
- 文全体を組み立てるタブ補完 - テーブルプロパティ、すべての `CREATE`、DML - および補完できない名前には何を入力するかを提示
- スキーマブラウザ(`F3`): クラスタのキースペースとテーブルを定義とともに表示し、他のウィンドウで加えられた変更も検知
- 保存された接続: クラスタなしで起動し、`FILE` メニューから名前付きの接続に接続
- シェル内から `cqlai.json` を編集する `PREFERENCES` ウィンドウ
- 全面的なマウス対応: クリックできるタブと設定、ドラッグで選択してコピー、`FILE` メニュー
- AIアシスタントが、設定した権限の範囲でクラスタを読み取れるMCPサーバー(`cqlai mcp`)。データやスキーマは変更しません
- **オプション**: 平易な言葉からCQLを書き、クエリトレースを読み、テーブル定義をレビューするAI([OpenAI](https://openai.com/)、[Anthropic](https://www.anthropic.com/)、[Google Gemini](https://ai.google.dev/)、[Ollama](https://ollama.ai/)、[OpenRouter](https://openrouter.ai/))

**今すぐCQLAIをお試しください**。開発にご協力いただければ幸いです！フィードバックと貢献は、CassandraコミュニティにとってベストなCQLシェルを作るために非常に貴重です。[問題を報告](https://github.com/axonops/cqlai/issues)するか、[貢献](https://github.com/axonops/cqlai/pulls)してください。

---

## 機能

- **対話型CQLシェル:** Cassandraクラスタがサポートする任意のCQLクエリを実行できます。
- **リッチターミナルUI:**
    - オルタネートスクリーンバッファを使用したマルチレイヤー・フルスクリーンターミナルアプリケーション(ターミナル履歴を保持)。
    - 自動データロード機能付きの仮想化スクロール可能テーブルで、大規模クエリによるメモリオーバーロードを防止。
    - vimスタイルのキーボードショートカットによる高度なナビゲーションモード。
    - ホイールスクロールとテキスト選択を含む完全なマウスサポート。
    - 接続詳細、クエリレイテンシ、セッションステータス(一貫性、トレース)を表示するスティッキーフッター/ステータスバー。
    - 履歴、ヘルプ、コマンド補完のためのモーダルオーバーレイ。
- **Apache Parquetサポート:**
    - 分析と機械学習ワークフロー向けの高性能カラムナーデータ形式。
    - `COPY TO`コマンドでCassandraテーブルをParquetファイルにエクスポート。
    - 自動スキーマ推論でParquetファイルをCassandraにインポート。
    - Hiveスタイルのディレクトリ構造を持つパーティション分割データセット。
    - インテリジェントな時間ベースパーティショニングのためのTimeUUID / timestamp仮想カラム。
    - UDT、コレクション、ベクトルを含むすべてのCassandraデータ型のサポート。
- **オプションのAI駆動クエリ生成:**
    - AIプロバイダー([OpenAI](https://openai.com/)、[Anthropic](https://www.anthropic.com/)、[Google Gemini](https://ai.google.dev/)、[Synthetic](https://synthetic.new/))を使用した自然言語からCQLへの変換。
    - 自動コンテキスト付きのスキーマ認識クエリ生成。
    - 実行前の安全なプレビューと確認。生成されたCQLのウィンドウは `Edit` が選ばれた状態で開き、ステートメントをプロンプトに入れて読めるようにします。`Enter` だけで実行されることはありません。
    - DDLおよびDMLを含む複雑な操作のサポート。
    - **APIキーの設定が必要** - コア機能には不要です。
- **設定:**
    - 現在のディレクトリの`cqlai.json`、または`cqlshrc`と同じ場所の`~/.cassandra/cqlai.json`による簡単な設定。
    - 証明書認証付きSSL/TLS接続のサポート。
- **単一バイナリ:** 外部依存関係なしの単一静的バイナリとして配布。高速起動と小さなフットプリント。

## インストール

`cqlai`はいくつかの方法でインストールできます。パッケージマネージャー(APT、YUM)やDockerを含む詳細な手順については、[インストールガイド](docs/INSTALLATION_jp.md)を参照してください。

### プリコンパイルバイナリ

お使いのOSとアーキテクチャに適したバイナリを[**Releases**](https://github.com/axonops/cqlai/releases)ページからダウンロードしてください。


### Goを使用する

```bash
go install github.com/axonops/cqlai/cmd/cqlai@latest
```

### ソースから

```bash
git clone https://github.com/axonops/cqlai.git
cd cqlai
go build -o cqlai cmd/cqlai/main.go
```

### Dockerを使用する

```bash
# イメージをビルド
docker build -t cqlai .

# コンテナを実行
docker run -it --rm --name cqlai-session cqlai --host your-cassandra-host
```

## 使用方法

### 対話モード

Cassandraホストに接続:
```bash
# コマンドラインでパスワードを指定(推奨されません - psで表示されます)
cqlai --host 127.0.0.1 --port 9042 --username cassandra --password cassandra

# パスワードプロンプトを使用(安全 - パスワードは隠されます)
cqlai --host 127.0.0.1 --port 9042 -u cassandra
# Password: [hidden input]

# 環境変数を使用(スクリプト/コンテナ向けに安全)
export CQLAI_PASSWORD=cassandra
cqlai --host 127.0.0.1 -u cassandra
```

または設定ファイルを使用:
```bash
# サンプルから設定を作成
cp cqlai.json.example cqlai.json
# cqlai.jsonを編集して設定を変更し、実行:
cqlai
```

### コマンドラインオプション

```bash
cqlai [options] [host [port]]
```

**注意:** `cqlsh`互換性のため、位置引数がサポートされています。`cqlai 192.168.1.100 9042`は`cqlai --host 192.168.1.100 --port 9042`と同等です。

#### 接続オプション
| オプション | 短縮 | 説明 |
|--------|-------|-------------|
| `--host <host>` | | Cassandraホスト(設定を上書き) |
| `--port <port>` | | Cassandraポート(設定を上書き) |
| `--keyspace <keyspace>` | `-k` | デフォルトのキースペース(設定を上書き) |
| `--username <username>` | `-u` | 認証用のユーザー名 |
| `--password <password>` | `-p` | 認証用のパスワード* |
| `--vault-path <path>` | | VaultまたはOpenBaoからユーザー名とパスワードを読み取る(例: `database/creds/myrole`、下記参照) |
| `--ssl` | | SSL/TLS接続を有効化 |
| `--consistency <level>` | | デフォルトの整合性レベル（例: ONE、QUORUM、LOCAL_QUORUM） |
| `--no-confirm` | | 破壊的コマンド(DROP、DELETE、TRUNCATE)の確認プロンプトを無効化 |
| `--connect-timeout <seconds>` | | 接続タイムアウト(デフォルト: 10) |
| `--request-timeout <seconds>` | | リクエストタイムアウト(デフォルト: 10) |
| `--debug` | | デバッグログを有効化。パスワード (`cqlshrc` 内のもの、`CREATE`/`ALTER ROLE` 内のもの) は `***` と書かれます |

*\*注意: パスワードは3つの方法で提供できます:*
1. *`-p`でコマンドライン指定(推奨されません - プロセスリストに表示されます)*
2. *`-u`を`-p`なしで使用した場合の対話型プロンプト(推奨)*
3. *環境変数`CQLAI_PASSWORD`(自動化に適しています)*

#### VaultまたはOpenBaoからの認証情報

データベースシークレットエンジンを使うと、保存したパスワードの代わりに短期間の
認証情報を取得できます:

```bash
export BAO_ADDR=https://openbao.example.com:8200   # またはVAULT_ADDR
export BAO_TOKEN=$(bao login -method=oidc -field=token) # またはVAULT_TOKEN
cqlai --vault-path database/creds/reader cassandra.example.com
```

cqlaiは接続前にパスを一度読み取り、そのユーザー名とパスワードが`-u`/`-p`より
優先され、パスワードは尋ねられません。リースは終了時(`kill`やハングアップを含む)
に取り消されます。トークンに取り消しの権限がない場合や、cqlaiが`SIGKILL`で
終了した場合、リースはTTLで期限切れになります。cqlaiはリースを更新しません。
期限が切れるとVaultがユーザーを削除し、セッションは使えなくなります。

| 変数 | 用途 |
|---|---|
| `BAO_ADDR` / `VAULT_ADDR` | サーバーのアドレス(必須) |
| `BAO_TOKEN` / `VAULT_TOKEN` | トークン。未設定なら`~/.vault-token` |
| `BAO_CACERT` / `VAULT_CACERT` | サーバーのTLS用CA証明書 |
| `BAO_NAMESPACE` / `VAULT_NAMESPACE` | ネームスペース(Vault Enterprise) |

両方が設定されている場合は`BAO_`の変数が優先されます。

パスは`CQLAI_VAULT_PATH`、または`cqlai.json`の`vaultPath`(トップレベルまたは
保存済みの接続)でも指定できます。

#### バッチモードオプション
| オプション | 短縮 | 説明 |
|--------|-------|-------------|
| `--execute <statement>` | `-e` | CQLステートメントを実行して終了 |
| `--file <file>` | `-f` | ファイルからCQLを実行して終了 |
| `--format <format>` | | 出力形式: ascii, json, csv, table |
| `--output <path>` | | バッチ出力を標準出力ではなく新規ファイルに書き込む |
| `--no-header` | | カラムヘッダーを出力しない(CSV) |
| `--field-separator <sep>` | | CSVのフィールド区切り文字(デフォルト: ,) |
| `--page-size <n>` | | バッチあたりの行数(デフォルト: 100) |

#### 一般オプション
| オプション | 短縮 | 説明 |
|--------|-------|-------------|
| `--help` | `-h` | ヘルプメッセージを表示 |
| `--version` | `-V` | バージョンを表示して終了 |

### バッチモードの例

CQLステートメントを非対話的に実行(cqlshと互換性があります):

```bash
# 単一のステートメントを実行
cqlai -e "SELECT * FROM system_schema.keyspaces;"

# ファイルから実行
cqlai -f script.cql

# パイプ入力
echo "SELECT * FROM users;" | cqlai

# 出力形式を制御
cqlai -e "SELECT * FROM users;" --format json
cqlai -e "SELECT * FROM users;" --format csv --no-header

# ページサイズを制御
cqlai -e "SELECT * FROM large_table;" --page-size 50
```

ステートメントが失敗すると、実行はそこで止まり、0以外の終了ステータスを返します。
Cassandraからのエラーだけでなく、CQLAI自身が拒否したもの (打ち間違えたコマンドや、
存在しないテーブルの `DESCRIBE` など) も同じです。ファイルやパイプからの入力は、
シェルに入力したときと同じようにステートメントに分けられます。文字列やコメントの中の
セミコロンでステートメントは終わらず、`BEGIN BATCH` は `APPLY BATCH;` で終わります。

### 基本コマンド

- **CQLを実行:** 任意のCQLステートメントを入力してEnterキーを押します。
- **メタコマンド:**
  ```sql
  DESCRIBE KEYSPACES;
  USE my_keyspace;
  DESCRIBE TABLES;
  CONSISTENCY QUORUM;
  TRACING ON;
  PAGING 50;
  EXPAND ON;  -- 垂直出力モード
  SOURCE 'script.cql';  -- CQLスクリプトを実行
  ```
  `USE MyKs;` は `myks` を選択します。大文字と小文字を区別するには `USE "MyKs";` を使います。
- **AI駆動のクエリ生成:**
  ```sql
  .ai What keyspaces are there?
  .ai What columns does the users table have?
  .ai create a table for storing product inventory
  .ai delete orders older than 1 year from the orders table
  ```

### キーボードショートカット

#### ナビゲーション＆コントロール
| ショートカット | アクション | macOS代替 |
|----------|--------|-------------------|
| `↑`/`↓` | コマンド履歴をナビゲート | 同じ |
| `Ctrl+P`/`Ctrl+N` | コマンド履歴の前/次 | 同じ |
| `Alt+N` | 履歴の次の行に移動 | `Option+N` |
| `Tab` | コマンドとテーブル/キースペース名の自動補完 | 同じ |
| `Ctrl+C` | 入力をクリア / ページネーションをキャンセル / 操作をキャンセル(2回で終了) | `⌘+C` または `Ctrl+C` |
| `Ctrl+D` | アプリケーションを終了 | `⌘+D` または `Ctrl+D` |
| `Ctrl+Q` | 終了(確認あり)。`FILE > QUIT` と同じ | `Ctrl+Q`(`⌘+Q` はターミナル自体が受け取ります) |
| `Ctrl+R` | コマンド履歴を検索 | `⌘+R` または `Ctrl+R` |
| `Esc` | ナビゲーションモードを切り替え / ページネーションをキャンセル / モーダルを閉じる | 同じ |
| `Enter` | コマンドを実行 / 次のページをロード(ページネーション中) | 同じ |

#### テキスト編集
| ショートカット | アクション | macOS代替 |
|----------|--------|-------------------|
| `Ctrl+A` | 行の先頭にジャンプ | 同じ |
| `Ctrl+E` | 行の末尾にジャンプ | 同じ |
| `Ctrl+Left`/`Ctrl+Right` | 単語ごとにジャンプ(または20文字) | 同じ |
| `PgUp`/`PgDn` (入力時) | 長いクエリで左/右にページ移動 | `Fn+↑`/`Fn+↓` |
| `Ctrl+K` | カーソルから行末までカット | 同じ |
| `Ctrl+U` | 行頭からカーソルまでカット | 同じ |
| `Ctrl+W` | 単語を後方にカット | 同じ |
| `Alt+D` | 単語を前方に削除 | `Option+D` |
| `Ctrl+Y` | 以前にカットしたテキストを貼り付け | 同じ |

#### ビュー切り替え

タブは左から右に並び、キーもその順に並びます。

| ショートカット | アクション |
|----------|--------|
| `F2` | コンソール(入力したコマンドと結果の記録) |
| `F3` | スキーマ(クラスタのキースペースとテーブル、およびその定義) |
| `F4` | 結果(直前のクエリの出力、`OUTPUT`の形式で表示) |
| `F5` | トレース(`RESULTS` 内のもう一つのタブ。トレース有効時) |
| `F6` | Chat(AI会話) |

#### FILEメニュー

タブ行の `FILE` (Alt+F)を開くと、ファイルに関する操作がまとまっています。

```
╭──────────────╮
│ CONNECT      │
│──────────────│
│ SAVE RESULTS │
│ SOURCE       │
│ COPY TO      │
│ COPY FROM    │
│──────────────│
│ AUTOSAVE     │
│ PREFERENCES  │
│──────────────│
│ QUIT         │
╰──────────────╯
```

`CONNECT` は接続先を尋ねます。ウィンドウは左右に分かれ、左側に保存済みの接続一覧
(その上に `+ Create New Connection`)、右側に選択中の接続の設定(ホスト、ポート、
キースペース、ユーザー名、パスワード、2つのタイムアウト、SSL設定)が並びます。
`←` `→` で両者を行き来します。

接続には名前があり、一覧にはその名前が表示されます。空のままならホスト名が使われ
ます。一覧の先頭がCQLAIの起動時に使う接続で `(default)` と表示されます。現在接続中
のものには `(connected)` と表示され、ウィンドウはその接続を開いた状態で始まります。

ファイル先頭の接続設定は、デフォルト接続を書き出したものです(手で `cqlai.json` を
読むものがホストを見つけられるように)。決めるのは一覧のほうで、変更すると先頭も
それに従います。`Save and Connect` は `cqlai.json` の `connections` に保存し、次回起動時の
接続先にします。`Connect` は保存せずに接続します。接続に失敗した場合は理由を表示
したままウィンドウが残るので、項目を直して再試行できます。

```json
{
  "host": "10.0.0.1",
  "connections": [
    { "name": "production", "host": "10.0.0.1", "port": 9042 },
    { "name": "staging", "host": "10.0.1.1", "keyspace": "trial" }
  ]
}
```

CQLAIはクラスタに接続できなくても起動します。接続していない場合はその旨と理由を
表示し、クラスタを必要とするタブは淡色表示になります。`CONNECT` から接続します。

`SAVE RESULTS` は画面に表示されている結果を書き出します(何もない場合はその旨を
表示します)。`AUTOSAVE` は以降の各クエリを保存し、`SOURCE` はファイル内のCQLを
実行、`COPY TO`/`COPY FROM` はテーブル全体を出し入れします。1本目の線の下の
`PREFERENCES` は起動時の設定を編集し、2本目の下の `QUIT` は確認したうえで終了
します。

パスを尋ねるウィンドウ(`SAVE RESULTS`、`AUTOSAVE`、および3つのフォームの `File`
欄)は、ホームディレクトリのファイルブラウザを開いた状態で始まります。Tabで補完、
`..` で1つ上へ移動、ホイールで一覧をスクロールできます。

`COPY TO` と `COPY FROM` の `File` 欄にはフォルダも指定でき、パーティション分割された
Parquet データセットとして扱われます。`COPY TO` では `FORMAT` を `parquet` にし、
`event_id.year,event_id.month` のような `PARTITION` を指定します。`COPY FROM` では
`FORMAT` だけが必要です。フォルダには形式を判断する拡張子がないためです。

#### スキーマブラウザ

タブ行の `SCHEMA` (F3)は、クラスタのキースペースとテーブルをツリーとして左側に、
選択したものの定義を右側に表示します。キースペースをクリックすると定義が表示され、
展開されます。もう一度クリックすると折りたたまれます。テーブルをクリックすると
その `CREATE TABLE` が表示されます。

展開したキースペースには、含まれるオブジェクトの種類ごとにグループがあり、それぞれの数が
表示されます。テーブル、マテリアライズドビュー、インデックス、型、関数、集約、トリガーです。
1つもない種類は表示されません。テーブルのグループは展開されているので、テーブルはこれまでと
同じ場所にあります。ほかのグループはキースペースと同じように展開します。オブジェクトを
選ぶと、`DESCRIBE` と同じ `CREATE` 文が表示されます。グループを選ぶと、その中身の一覧が
表示されます。

ペインより幅の広い定義は横にスクロールできます。`Alt+←`/`Alt+→`、トラックパッドの横
スクロール、または `Shift` を押しながらホイールを使います。`←` と `→` だけなら、これまで
どおりツリーを開閉します。

```
▾ shop
  ▾ Tables (2)
      customers
      orders
  ▸ Materialized views (1)
  ▸ Indexes (2)
  ▸ Types (1)
  ▸ Functions (1)
  ▸ Aggregates (1)
```

矢印キーでツリーを移動し(右で展開、左で折りたたみ)、ホイールはポインタのある側の
ペインをスクロールします。`Alt+↑`/`Alt+↓` は定義をスクロールします。それ以外の
キーはプロンプトに送られるので、テーブルの定義を見ながらクエリを入力できます。
`F3` をもう一度押すと、スキーマをクラスタから取得し直します。

ツリーの見出しはフィルタです。ツリーの先頭行で `↑` を押すか、プロンプトが空のときに
`/` を押すか、見出しをクリックして入力すると、名前に入力した文字列を含むキースペースとテーブルだけが表示されます
(大文字と小文字は区別しません)。テーブルはそのキースペースの下に表示されるので、
先にキースペースを展開する必要はありません。最初に一致したものが選択されます。
`↓` または `Enter` でツリーに戻り、キー入力はプロンプトに戻ります。
フィルタはそのまま残ります。`Esc` でフィルタを消してツリー全体に戻り、見つけたものは
選択されたままです。

タブを開くまで何も取得しません。最初に使うときにキースペース、最初に展開したときに
そのテーブル、最初に表示するときに定義を取得し、以降は保持します。

スキーマの変更は、どこで行われたかにかかわらず検知します(CQLAI内、cqlsh、別の
CQLAI、アプリケーション)。Cassandraはスキーマが変わるたびに変化するスキーマ
バージョンを保持しており、これは `nodetool describe cluster` の「Schema
versions」に表示される値です。CQLAIは5秒ごとにこの1行を読み、前回と違っていれば
スキーマブラウザとタブ補完の両方を取得し直します。ツリーを見ている最中であれば
その場で、そうでなければ次にタブを開いたときに更新されます。`F3` を押せばその場で
取得します。

#### スクロール＆テーブルナビゲーション
| ショートカット | アクション | macOS代替 |
|----------|--------|-------------------|
| `PgUp`/`PgDn` | ビューポートをページ単位でスクロール / 利用可能な場合はデータをロード | `Fn+↑`/`Fn+↓` |
| `Space` | より多くのデータが利用可能な場合は次のページをロード | 同じ |
| `Enter` (空の入力) | より多くのデータが利用可能な場合は次のページをロード | 同じ |
| `Alt+↑`/`Alt+↓` | ビューポートを1行ずつスクロール(行境界を尊重) | `Option+↑`/`Option+↓` |
| `Alt+←`/`Alt+→` | 水平スクロール(幅広いテーブル、`SCHEMA` の幅広い定義) | `Option+←`/`Option+→` |
| `↑`/`↓` | テーブルビューとトレースビューでは結果をスクロール。通常ビューではコマンド履歴をたどる。`Ctrl+P`はどのビューからでも履歴を呼び出す | 同じ |

#### ナビゲーションモード(テーブル/トレースビュー)
テーブルまたはトレースを表示しているときに`Esc`を押してナビゲーションモードを切り替えます。

| ショートカット | ナビゲーションモードでのアクション |
|----------|---------------------------|
| `j` / `k` | 1行ずつ下/上にスクロール |
| `d` / `u` | 半ページずつ下/上にスクロール |
| `g` / `G` | 結果の先頭/末尾にジャンプ |
| `<` / `>` | 10カラムずつ左/右にスクロール |
| `{` / `}` | 50カラムずつ左/右にスクロール |
| `0` / `$` | 最初/最後のカラムにジャンプ |
| `Esc` | ナビゲーションモードを終了 / ページネーションがアクティブな場合はキャンセル |

#### マウスサポート
cqlaiはマウスボタンを端末に任せます。そのためテキスト選択、右クリック貼り付け、
ミドルクリック貼り付けは、他のプログラムとまったく同じように動作します。修飾キー
は不要です。

ホイールは代替スクロールモード経由で受け取ります。このモードでは端末がホイールの
回転を`↑`/`↓`のキー入力に変換します。つまりホイールは`↑`と`↓`がスクロールするもの
をスクロールします。テーブルビューでは結果、トレースビューではトレース、AIビュー
では会話です。

| アクション | 機能 |
|--------|----------|
| マウスホイール | 自動データロード付きで垂直スクロール |
| クリック+ドラッグ | テキスト選択(端末自身の選択機能) |
| 右クリック | 貼り付け(端末がそう割り当てている場合) |
| ミドルクリック | 選択バッファから貼り付け(Linux/Unix) |

幅の広いテーブルや、`SCHEMA` の幅の広い定義を水平にスクロールするには
`Alt+←`/`Alt+→`、トラックパッドの横スクロール、または `Shift` を押しながらホイールを
使います。ナビゲーションモードでは `<` と `>` も使えます。ホイールにはマウスが有効で
ある必要があります。`MOUSE OFF` を使っていなければ有効です。

**macOSユーザーへの注意:**
- ほとんどの`Ctrl`ショートカットはmacOSでもそのまま動作しますが、代替として`⌘`(Command)キーも使用できます
- `Alt`キーはMacキーボードでは`Option`と表示されます
- macOSは標準で`Option`を特殊文字の入力に使うため、`Option+F`は`Alt+F`ではなく`ƒ`を入力します。
  CQLAIは`ƒ`、`˙`、`∂`、`∫`を`Alt+F`、`Alt+H`、`Alt+D`、`Alt+B`として読むので、この4つは設定なしで動作します。
  `å`はデンマーク語、ノルウェー語、スウェーデン語の文字なのでそのまま入力され、`Option+A`でAIは開きません。
- すべての`Alt`ショートカットを使うには、ターミナルで`Option`が`Alt`(Meta)を送るように設定してください:
  - iTerm2: Settings > Profiles > Keys > Left Option key: `Esc+`
  - Terminal.app: Settings > Profiles > Keyboard > Use Option as Meta key
  - Ghostty: `macos-option-as-alt = true`
- ファンクションキー(F1-F6)は、Macの設定によっては`Fn`キーを押す必要がある場合があります

### タブ補完

CQLAIは、ワークフローを高速化するためのインテリジェントなコンテキスト対応タブ補完を提供します。任意のポイントで`Tab`を押すと、利用可能な補完が表示されます。

#### 補完可能なもの

**CQLキーワード＆コマンド:**
- すべてのCQLキーワード: `SELECT`、`INSERT`、`CREATE`、`ALTER`、`DROP`など
- メタコマンド: `DESCRIBE`、`CONSISTENCY`、`COPY`、`SHOW`など
- データ型: `TEXT`、`INT`、`UUID`、`TIMESTAMP`など
- 一貫性レベル: `ONE`、`QUORUM`、`ALL`、`LOCAL_QUORUM`など

**スキーマオブジェクト:**
- キースペース名
- テーブル名(現在のキースペース内)
- カラム名(コンテキストが許可する場合)
- ユーザー定義型名
- 関数と集約名
- インデックス名

**ステートメントの形:**

CREATE TABLE、INDEX、MATERIALIZED VIEW、TYPE、FUNCTION、AGGREGATE、TRIGGER、
KEYSPACE、ROLE、USERは、キーワード、括弧、オプションを通して1語ずつ補完されます。
`CREATE FUNCTION`なら引数リストから`CALLED ON NULL INPUT`、言語まで提示します。

SELECT、INSERT、UPDATE、DELETE、BATCHも同様です。WHERE句のカラムの後には演算子
(`=`、`IN`、`CONTAINS KEY`、`BETWEEN`、`LIKE`、`IS NOT NULL`)、テーブルの後には
続けられる句を記述順に提示し、文が完成したら何も提示しません。

**コンテキスト対応補完:**
```sql
-- SELECT後、カラム名とキーワードを提案
SELECT <Tab>           -- 表示: *, カラム名, DISTINCT, JSON など

-- FROM後、テーブル名を提案
SELECT * FROM <Tab>    -- 表示: 現在のキースペース内の利用可能なテーブル

-- USE後、キースペース名を提案
USE <Tab>              -- 表示: 利用可能なキースペース

-- DESCRIBE後、オブジェクトタイプを提案
DESCRIBE <Tab>         -- 表示: KEYSPACE, TABLE, TYPE など

-- 一貫性コマンド後
CONSISTENCY <Tab>      -- 表示: ONE, QUORUM, ALL など

-- WITHの後はテーブルオプション、続いてその値
... WITH <Tab>                        -- 表示: compaction = , gc_grace_seconds = など
... WITH compaction = {<Tab>          -- 表示: マップが取るキー
... WITH compaction = {'class': <Tab> -- 表示: コンパクション戦略
... WITH gc_grace_seconds = <Tab>     -- 表示: <seconds>
... WITH CLUSTERING ORDER BY (b <Tab> -- 表示: ASC, DESC

-- インデックスは対象、実装、オプションまで補完されます
CREATE INDEX i ON t (<Tab>           -- 表示: keys(, values(, entries(, full(, <column name>
... (email) USING <Tab>              -- 表示: 'sai', 'StorageAttachedIndex' など
... USING 'sai' WITH OPTIONS = {<Tab> -- 表示: そのインデックスが取るオプション
```

**ファイルパス補完:**
```sql
-- ファイルパスを受け入れるコマンド用
SOURCE '<Tab>          -- 表示: 現在のディレクトリのファイル
SOURCE '/path/<Tab>    -- 表示: /path/のファイル
```

#### 補完動作

- **大文字小文字を区別しない:** `sel<Tab>`と入力すると`SELECT`が得られます
- **部分マッチ:** 単語の一部を入力してTabを押します
- **複数のマッチ:** 複数の補完が利用可能な場合:
  - 最初のTab: 一意の場合はインライン補完を表示
  - 2回目のTab: モーダルですべての利用可能なオプションを表示
- **スマートフィルタリング:** 補完は現在のコンテキストに基づいてフィルタリングされます
- **Escでキャンセル:** `Esc`を押して補完モーダルを閉じます
- **何を入力するか:** 次の語を自分で決める場所 - キースペース名、テーブル名、カラム名、値 - では、リストが空になる代わりにそれを示します: `<table name>`、`<column name>`、`<value>`。この注記はイタリックで表示され、プロンプトには挿入されません。
- **引用符付きの名前:** 大文字を含む名前、数字やアンダースコアで始まる名前、`order` のような予約語、またはCQLが小文字に変換したり受け付けなかったりする文字を含むキースペース名、テーブル名、カラム名は、二重引用符付きで挿入されます。`SELECT * FROM My<Tab>` は `"MyKeyspace".` になり、続くテーブルは `"MyKeyspace"."TableA"` になります。引用符がないと、CQLは名前を `mykeyspace` と読みます。開き引用符を自分で入力しても補完できます。

#### 例

```sql
-- テーブル名を補完
SELECT * FROM us<Tab>
-- 補完結果: SELECT * FROM users

-- 一貫性レベルを補完
CONSISTENCY LOC<Tab>
-- 表示: LOCAL_ONE, LOCAL_QUORUM, LOCAL_SERIAL

-- SELECT後のカラム名を補完
SELECT id, na<Tab> FROM users
-- 補完結果: SELECT id, name FROM users

-- SOURCEコマンドのファイルパスを補完
SOURCE 'sche<Tab>
-- 補完結果: SOURCE 'schema.cql'

-- COPYコマンドオプションを補完
COPY users TO 'file.csv' WITH <Tab>
-- 表示: HEADER, DELIMITER, NULLVAL, PAGESIZE など

-- 複数のテーブルが存在する場合にすべてのテーブルを表示
SELECT * FROM <Tab>
-- モーダルで表示: users, orders, products など
```

#### 効果的な使用のためのヒント

1. **Tabを自由に使う:** 補完システムはスマートでコンテキスト対応です
2. **最小限の文字を入力:** 多くの場合、2〜3文字で一意の補完が得られます
3. **発見に使用:** 空の入力でTabを押すと、利用可能なものが表示されます
4. **ファイルパス:** ファイルパス補完には引用符を含めることを忘れないでください
5. **補完のナビゲート:** 矢印キーを使用して複数のオプションから選択します。クリックするとその候補を使います。マウスホイールで一覧を移動できます

## 利用可能なコマンド

CQLAIは、拡張機能のための追加のメタコマンドに加えて、すべての標準CQLコマンドをサポートしています。

### CQLコマンド
Cassandraクラスタがサポートする任意の有効なCQLステートメントを実行:
- DDL: `CREATE`、`ALTER`、`DROP`(KEYSPACE、TABLE、INDEXなど)
- DML: `SELECT`、`INSERT`、`UPDATE`、`DELETE`
- DCL: `GRANT`、`REVOKE`
- その他: `USE`、`TRUNCATE`、`BEGIN BATCH`など

### メタコマンド

メタコマンドは、標準CQLを超える追加機能を提供します:

#### セッション管理
- **CONSISTENCY** `<level>` - 一貫性レベルを設定(ONE、QUORUM、ALLなど)
  ```sql
  CONSISTENCY QUORUM
  CONSISTENCY LOCAL_ONE
  ```

- **PAGING** `<size>` | OFF - 結果のページサイズを設定
  ```sql
  PAGING 1000
  PAGING OFF
  ```

- **TRACING** ON | OFF - クエリトレースを有効/無効化
  ```sql
  TRACING ON
  SELECT * FROM users;
  TRACING OFF
  ```

- **OUTPUT** [FORMAT] - 出力形式を設定
  ```sql
  OUTPUT          -- 現在の形式を表示
  OUTPUT TABLE    -- テーブル形式(デフォルト)
  OUTPUT JSON     -- JSON形式
  OUTPUT EXPAND   -- 拡張垂直形式
  OUTPUT ASCII    -- ASCIIテーブル形式
  ```

#### スキーマ記述
- **DESCRIBE** - スキーマ情報を表示
  ```sql
  DESCRIBE KEYSPACES                    -- すべてのキースペースをリスト
  DESCRIBE KEYSPACE <name>              -- キースペース定義を表示
  DESCRIBE TABLES                       -- 現在のキースペースのテーブルをリスト
  DESCRIBE TABLE <name>                 -- テーブル構造を表示
  DESCRIBE TYPES                        -- ユーザー定義型をリスト
  DESCRIBE TYPE <name>                  -- UDT定義を表示
  DESCRIBE FUNCTIONS                    -- ユーザー関数をリスト
  DESCRIBE FUNCTION <name>              -- 関数定義を表示
  DESCRIBE AGGREGATES                   -- ユーザー集約をリスト
  DESCRIBE AGGREGATE <name>             -- 集約定義を表示
  DESCRIBE MATERIALIZED VIEWS           -- マテリアライズドビューをリスト
  DESCRIBE MATERIALIZED VIEW <name>     -- ビュー定義を表示
  DESCRIBE INDEX <name>                 -- インデックス定義を表示
  DESCRIBE CLUSTER                      -- クラスタ情報を表示
  DESC <keyspace>.<table>               -- テーブル記述の短縮形
  ```

  名前はCQLと同じように読まれます。引用符がなければ小文字として扱われるため、大文字を含む
  名前は二重引用符で囲みます: `DESCRIBE TABLE "MyKeyspace"."TableA"`。数字やアンダー
  スコアで始まる名前、予約語も同様です。

#### データエクスポート/インポート
- **COPY TO** - テーブルデータをCSVまたはParquetファイルにエクスポート
  ```sql
  -- CSVへの基本的なエクスポート
  COPY users TO 'users.csv'

  -- Parquet形式へのエクスポート(拡張子から自動検出)
  COPY users TO 'users.parquet'

  -- 明示的な形式と圧縮でParquetにエクスポート
  COPY users TO 'data.parquet' WITH FORMAT='PARQUET' AND COMPRESSION='SNAPPY'

  -- 特定のカラムをエクスポート
  COPY users (id, name, email) TO 'users_partial.csv'

  -- オプション付きでエクスポート
  COPY users TO 'users.csv' WITH HEADER = TRUE AND DELIMITER = '|'

  -- 標準出力にエクスポート
  COPY users TO STDOUT WITH HEADER = TRUE

  -- 利用可能なオプション:
  -- FORMAT = 'CSV'/'PARQUET' -- 出力形式(デフォルト: CSV、自動検出)
  -- HEADER = TRUE/FALSE      -- カラムヘッダーを含める(CSVのみ)
  -- DELIMITER = ','          -- フィールド区切り文字(CSVのみ)
  -- NULLVAL = 'NULL'        -- NULL値に使用する文字列
  -- PAGESIZE = 1000         -- 大規模エクスポートのページあたりの行数
  -- COMPRESSION = 'SNAPPY'  -- Parquet用: SNAPPY, GZIP, ZSTD, LZ4, NONE
  -- CHUNKSIZE = 10000       -- Parquetのチャンクあたりの行数
  ```

  CSVファイルでは、各値はCassandraが書くとおりに書かれます。timestampはミリ秒と
  タイムゾーン付き (`2024-01-02 03:04:05.678+0000`)、dateは `2024-02-29`、
  durationは `1h30m`、blobは `0x...` です。list、set、map、tuple、ユーザー定義型は
  JSONで書かれます (`["a", "b"]`、`{"x": 1}`)。NULLは `NULLVAL` (設定しなければ
  `null`) と書かれるので、空文字列は空のまま残り、読み戻してもNULLになりません。
  ヘッダー行は列名だけです。途中で読み取りに失敗した場合や、ファイルに書けない場合は、
  エクスポート完了ではなくエラーとして報告されます。

- **COPY FROM** - CSVまたはParquetデータをテーブルにインポート
  ```sql
  -- CSVファイルからの基本的なインポート
  COPY users FROM 'users.csv'

  -- Parquetファイルからのインポート(自動検出)
  COPY users FROM 'users.parquet'

  -- 明示的な形式でParquetからインポート
  COPY users FROM 'data.parquet' WITH FORMAT='PARQUET'

  -- ヘッダー行付きでインポート(CSV)
  COPY users FROM 'users.csv' WITH HEADER = TRUE

  -- 特定のカラムをインポート
  COPY users (id, name, email) FROM 'users_partial.csv'

  -- 標準入力からインポート
  COPY users FROM STDIN

  -- カスタムオプション付きでインポート
  COPY users FROM 'users.csv' WITH HEADER = TRUE AND DELIMITER = '|' AND NULLVAL = 'N/A'

  -- 利用可能なオプション:
  -- HEADER = TRUE/FALSE      -- 最初の行にカラム名が含まれる
  -- DELIMITER = ','          -- フィールド区切り文字
  -- NULLVAL = 'NULL'        -- NULL値を表す文字列
  -- MAXROWS = -1            -- インポートする最大行数(-1 = 無制限)
  -- SKIPROWS = 0            -- スキップする初期行数
  -- MAXPARSEERRORS = -1     -- 許容される最大パースエラー数(-1 = 無制限)
  -- MAXINSERTERRORS = 1000  -- 許容される最大挿入エラー数
  -- MAXBATCHSIZE = 20       -- バッチ挿入あたりの最大行数
  -- MAXREQUESTS = 6         -- 並行バッチワーカー数（並列処理）
  -- MINBATCHSIZE = 2        -- バッチ挿入あたりの最小行数
  -- CHUNKSIZE = 5000        -- 進捗更新間の行数
  -- ENCODING = 'UTF8'       -- ファイルエンコーディング
  -- QUOTE = '"'             -- 文字列の引用文字
  ```

  CSVの各フィールドは、Cassandraがその列の型として読みます。そのため、text列の
  `02134` はテキストのままで、timestamp、blob、UUID、duration、コレクション、
  tuple、ユーザー定義型は `COPY TO` が書いた形のまま読まれます。ファイルにない列は
  NULLにはならず、そのまま残ります。

- **AUTOSAVE** - 実行のたびに各クエリの出力をディレクトリへ保存
  ```sql
  AUTOSAVE '/exports/'           -- 各クエリをテキストファイルとして保存
  AUTOSAVE JSON '/exports/'      -- クエリごとに1つのJSONファイル
  AUTOSAVE CSV '/exports/'       -- クエリごとに1つのCSVファイル
  SELECT * FROM users;
  AUTOSAVE OFF                   -- 停止
  ```

- **SAVE** - 表示されたクエリ結果をファイルに保存(再実行なし)
  ```sql
  -- まずクエリを実行
  SELECT * FROM users WHERE status = 'active';

  -- 次に表示された結果をさまざまな形式で保存:
  SAVE                                    -- 対話ダイアログ(形式とファイル名を選択)
  SAVE TO 'users.csv'                     -- CSVに保存(形式は自動検出)
  SAVE TO 'users.json'                    -- JSONに保存(形式は自動検出)
  SAVE TO 'users.parquet'                 -- Parquetに保存(形式は自動検出)
  SAVE TO 'data.out' AS CSV               -- 明示的に形式を指定

  -- AUTOSAVEとの主な違い:
  -- - SAVEは現在表示されている結果をエクスポート
  -- - クエリを再実行する必要なし
  -- - ターミナルに表示されているデータをそのまま保持
  -- - ページ分割された結果でも動作(ロードされたページのみ保存)
  -- PARQUETは結果のカラム型を必要とするため、クエリ結果では選択でき、
  -- 型を持たないDESCRIBEでは選択肢に現れません。
  ```

#### 情報表示
- **SHOW** - セッション情報を表示
  ```sql
  SHOW VERSION          -- Cassandraバージョンを表示
  SHOW HOST            -- 現在の接続詳細を表示
SHOW USER            -- ログインしているユーザーを表示
  SHOW SESSION         -- すべてのセッション設定を表示
  ```

- **EXPAND** ON | OFF - 拡張出力モードを切り替え
  ```sql
  EXPAND ON            -- 垂直出力(1行に1フィールド)
  SELECT * FROM users WHERE id = 1;
  EXPAND OFF           -- 通常のテーブル出力
  ```

#### スクリプト実行
- **SOURCE** - ファイルからCQLスクリプトを実行。ファイル内の `USE` は、その後の文とファイル実行後にも有効
  ```sql
  SOURCE 'schema.cql'           -- スクリプトを実行
  SOURCE '/path/to/script.cql'  -- 絶対パス
  ```
  ファイルは、シェルに入力したときと同じようにステートメントに分けられます。文字列や
  コメントの中のセミコロンでステートメントは終わらず、`BEGIN BATCH` はまとめて実行
  されます。自分自身を (直接または別のファイル経由で) SOURCEするファイルは拒否されます。

#### ヘルプ
- **HELP** - `F1` と同じヘルプウィンドウを開く。`HELP INSERT`、`HELP CREATE TABLE` などのコマンドを付けると、その書き方と例、[AxonOps CQLリファレンス](https://axonops.com/docs/data-platforms/cassandra/cql/)の該当ページへのリンクを表示。テキストをドラッグするとコピーできる。リンクを Ctrl+クリックするとブラウザで開く。ssh 経由などでブラウザを開けない場合は、リンクがコピーされる
  ```sql
  HELP                 -- すべてのコマンドを表示
  HELP DESCRIBE        -- 特定のコマンドのヘルプ
  HELP CONSISTENCY     -- 一貫性レベルのヘルプ
  ```

### AIコマンド
- **.ai** `<natural language query>` - 自然言語からCQLを生成
  ```sql
  .ai show all users with active status
  .ai create a table for storing user sessions
  .ai find orders placed in the last 30 days
  ```

## 設定

CQLAIは、既存のCassandraセットアップとの最大限の柔軟性と互換性のために、複数の設定方法をサポートしています。

### 設定の優先順位

設定ソースは次の順序でロードされます(後のソースが前のソースを上書きします):

1. **CQLSHRCファイル**(既存のcqlshセットアップとの互換性のため)
   - `~/.cassandra/cqlshrc`(標準の場所)
   - `~/.cqlshrc`(代替の場所)
   - `$CQLSH_RC`(環境変数が設定されている場合)

2. **CQLAI JSON設定ファイル**
   - `./cqlai.json`(現在のディレクトリ)
   - `~/.cassandra/cqlai.json`(`cqlshrc`と同じ場所。新規作成時はここ)
   - `~/.cqlai.json`(ユーザーホームディレクトリ。従来の場所)
   - `~/.config/cqlai/config.json`(XDG設定ディレクトリ)

3. **環境変数**
   - `CQLAI_HOST`、`CQLAI_PORT`、`CQLAI_KEYSPACE`など
   - `CASSANDRA_HOST`、`CASSANDRA_PORT`(互換性のため)

4. **コマンドラインフラグ**(最高優先度)
   - `--host`、`--port`、`--keyspace`、`--username`、`--password`など

### CQLAI内から設定を編集する

タブ行の `FILE > PREFERENCES` を選ぶと、CQLAI自身の設定項目
(結果の取得と表示、履歴ファイル、AIプロバイダ、認証プロバイダ)を
編集するウィンドウが開きます。入力して `Save` を押すと、読み込み元のJSONファイル、
どれも見つからなかった場合は `~/.cassandra/cqlai.json` に書き込みます。CQLAIが認識しない
キーがファイルにある場合はそのまま残されます。

`CHAT` にあるのは「どのプロバイダに尋ねるか」の一つだけです。APIキー、モデル、
接続先はプロバイダごとのものなので、その下の `CHAT - ANTHROPIC`、`CHAT - OLLAMA`
といったプロバイダ自身のセクションにあります。プロバイダを切り替えても入力し直す
必要はなく、誰のものか分からない欄にキーを入れることもありません。

接続先とその方法(ホスト、ポート、キースペース、認証情報、タイムアウト、SSL)は
CQLAIではなく接続に属するものなので、`FILE > CONNECT` で、その接続に対して
編集します。同じ設定を二つのウィンドウが書き込むのは、このプロジェクトが自らの
コードで繰り返し見つけてきた誤りです。

このウィンドウが編集するのは次回起動時の設定です。実行中のセッションは変更しません。
整合性レベル、ページサイズ、出力形式は、ステータス行または `CONSISTENCY`、
`PAGING`、`OUTPUT` で変更します。

### CQLSHRC互換性

CQLAIは、従来の`cqlsh`ツールで使用される標準のCQLSHRCファイルを読み取ることができ、移行をシームレスにします。

**サポートされるCQLSHRCセクション:**
- `[connection]` - hostname、port、ssl設定
- `[authentication]` - keyspace、認証情報ファイルパス
- `[auth_provider]` - 認証モジュールとusername
- `[ssl]` - SSL/TLS証明書設定

**CQLSHRCファイルの例:**
```ini
; ~/.cassandra/cqlshrc
[connection]
hostname = cassandra.example.com
port = 9042
ssl = true

[authentication]
keyspace = my_keyspace
credentials = ~/.cassandra/credentials

[ssl]
certfile = ~/certs/ca.pem
userkey = ~/certs/client-key.pem
usercert = ~/certs/client-cert.pem
validate = true
```

完全なCQLSHRC互換性の詳細については、[CQLSHRC_SUPPORT.md](docs/CQLSHRC_SUPPORT_jp.md)を参照してください。

### CQLAI JSON設定

高度な機能とAI設定のために、CQLAIは独自のJSON形式を使用します:

**`cqlai.json`の例:**
```json
{
  "host": "127.0.0.1",
  "port": 9042,
  "keyspace": "",
  "username": "cassandra",
  "password": "cassandra",
  "requireConfirmation": true,
  "consistency": "LOCAL_ONE",
  "pageSize": 100,
  "maxMemoryMB": 10,
  "connectTimeout": 10,
  "requestTimeout": 10,
  "debug": false,
  "historyFile": "~/.cassandra/cqlai_history",
  "aiHistoryFile": "~/.cassandra/cqlai_ai_history",
  "ssl": {
    "enabled": false,
    "certPath": "/path/to/client-cert.pem",
    "keyPath": "/path/to/client-key.pem",
    "caPath": "/path/to/ca-cert.pem",
    "hostVerification": true,
    "insecureSkipVerify": false
  },
  "ai": {
    "provider": "openai",
    "apiKey": "sk-...",
    "model": "gpt-6.2-sol"
  }
}
```

**注意:** `url`フィールドを使用してOpenAI互換APIのAPIエンドポイントを上書きできます:
```json
{
  "ai": {
    "provider": "openai",
    "apiKey": "your-api-key",
    "url": "https://api.synthetic.new/openai/v1",
    "model": "hf:Qwen/Qwen3-235B-A22B-Instruct-2507"
  }
}
```

**設定オプション:**

| オプション | 型 | デフォルト | 説明 |
|--------|------|---------|-------------|
| `host` | string | `127.0.0.1` | Cassandraホストアドレス |
| `port` | number | `9042` | Cassandraポート |
| `keyspace` | string | `""` | 使用するデフォルトキースペース |
| `username` | string | `""` | 認証ユーザー名 |
| `password` | string | `""` | 認証パスワード |
| `requireConfirmation` | boolean | `true` | 破壊的コマンド(DROP、DELETE、TRUNCATE)の確認を要求 |
| `consistency` | string | `LOCAL_ONE` | デフォルトの一貫性レベル (ANY, ONE, TWO, THREE, QUORUM, ALL, LOCAL_QUORUM, EACH_QUORUM, LOCAL_ONE) |
| `pageSize` | number | `100` | ページあたりの行数 |
| `maxMemoryMB` | number | `10` | クエリ結果の最大メモリ(MB) |
| `connectTimeout` | number | `10` | 接続タイムアウト(秒) |
| `requestTimeout` | number | `10` | リクエストタイムアウト(秒) |
| `historyFile` | string | `~/.cassandra/cqlai_history` | CQLコマンド履歴ファイルのパス(`~`展開をサポート)。最初に使うときに `~/.cqlai/history` から移されます |
| `aiHistoryFile` | string | `~/.cassandra/cqlai_ai_history` | AIコマンド履歴ファイルのパス(`~`展開をサポート)。最初に使うときに `~/.cqlai/ai_history` から移されます |
| `debug` | boolean | `false` | デバッグログを有効化 |

### 設定ファイルの場所

CQLAIは次の場所で設定ファイルを検索します:

**CQLSHRCファイル:**
1. `$CQLSH_RC`(環境変数が設定されている場合)
2. `~/.cassandra/cqlshrc`(標準のcqlshの場所)
3. `~/.cqlshrc`(代替の場所)

**CQLAI JSONファイル:**
1. `./cqlai.json`(現在の作業ディレクトリ)
2. `~/.cassandra/cqlai.json`(`cqlshrc`と同じ場所)
3. `~/.cqlai.json`(ユーザーホームディレクトリ)
4. `~/.config/cqlai/config.json`(Linux/macOSのXDG設定ディレクトリ)

### 環境変数

CQLAIがサポートするすべての環境変数です。`CQLAI_*`変数は`CASSANDRA_*`の同等変数より優先されます。

#### 接続
- `CQLAI_HOST`または`CASSANDRA_HOST` - Cassandraホスト
- `CQLAI_PORT`または`CASSANDRA_PORT` - Cassandraポート
- `CQLAI_KEYSPACE`または`CASSANDRA_KEYSPACE` - デフォルトのキースペース
- `CQLAI_USERNAME`または`CASSANDRA_USERNAME` - 認証ユーザー名
- `CQLAI_PASSWORD`または`CASSANDRA_PASSWORD` - 認証パスワード
- `CQLAI_VAULT_PATH` - ユーザー名とパスワードを読み取るVault/OpenBaoのパス
- `CQLAI_CONNECT_TIMEOUT` - 接続タイムアウト（秒単位、デフォルト: 10）
- `CQLAI_REQUEST_TIMEOUT` - リクエストタイムアウト（秒単位、デフォルト: 10）
- `CQLAI_NO_CONFIRM` - `true`または`1`に設定して破壊的コマンドの確認プロンプトを無効化
- `CQLAI_DEBUG` - `true`または`1`に設定してデバッグログを有効化

#### 設定
- `CQLAI_CONFIG_FILE` - JSON設定ファイルへのパス（デフォルトの場所を上書き）
- `CQLSH_RC` - カスタムCQLSHRCファイルへのパス

#### バッチモード
- `CQLAI_EXECUTE` - 実行するCQLステートメント（`-e`と同等）
- `CQLAI_FILE` - 実行するCQLファイル（`-f`と同等）
- `CQLAI_FORMAT` - 出力形式: ascii, json, csv, table（デフォルト: ascii）
- `CQLAI_NO_HEADER` - `true`または`1`に設定してカラムヘッダーを省略（CSV）
- `CQLAI_FIELD_SEPARATOR` - CSV出力のフィールド区切り文字（デフォルト: `,`）
- `CQLAI_PAGE_SIZE` - ページネーションサイズ（デフォルト: 100）
- `CQLAI_MAX_MEMORY_MB` - クエリ結果の最大メモリ（MB単位、デフォルト: 10）

#### AI設定
- `CQLAI_AI_PROVIDER`または`AI_PROVIDER` - AIプロバイダー名（mock, openai, anthropic, gemini, ollama, openrouter）
- `CQLAI_AI_API_KEY`または`AI_API_KEY` - 汎用AI APIキー
- `CQLAI_AI_MODEL`または`AI_MODEL` - 汎用AIモデル名
- `OPENAI_API_KEY` - OpenAI APIキー
- `OPENAI_MODEL` - OpenAIモデル名
- `ANTHROPIC_API_KEY` - Anthropic APIキー
- `ANTHROPIC_MODEL` - Anthropicモデル名
- `GEMINI_API_KEY` - Google Gemini APIキー
- `OLLAMA_URL` - OllamaサーバーURL（デフォルト: `http://localhost:11434/v1`）
- `OLLAMA_MODEL` - Ollamaモデル名
- `OPENROUTER_API_KEY` - OpenRouter APIキー
- `OPENROUTER_MODEL` - OpenRouterモデル名
- `OPENROUTER_URL` - OpenRouter API URL（デフォルト: `https://openrouter.ai/api/v1`）

### cqlshからの移行

`cqlsh`から移行する場合、CQLAIは既存の`~/.cassandra/cqlshrc`ファイルを自動的に読み取ります。既存のCassandra設定でCQLAIの使用を開始するための変更は必要ありません。

## AI駆動のクエリ生成

CQLAIには、自然言語をCQLクエリに変換する組み込みのAI機能が含まれています。リクエストの前に`.ai`を付けるだけです:

### 例

```sql
-- シンプルなクエリ
.ai show all users
.ai find products with price less than 100
.ai count orders from last month

-- 複雑な操作
.ai create a table for storing customer feedback with id, customer_id, rating, and comment
.ai update user status to inactive where last_login is older than 90 days
.ai delete all expired sessions

-- スキーマ探索
.ai what tables are in this keyspace
.ai describe the structure of the users table
```

### 動作の仕組み

1. **自然言語入力**: `.ai`に続けてプレーンな英語でリクエストを入力
2. **スキーマコンテキスト**: CQLAIは自動的に現在のスキーマを抽出してコンテキストを提供
3. **クエリ生成**: AIが構造化されたクエリプランを生成
4. **プレビュー＆確認**: 実行前に生成されたCQLを確認
5. **実行または編集**: クエリを実行、編集、またはキャンセルすることを選択

### サポートされるAIプロバイダー

`cqlai.json`で優先するAIプロバイダーを設定:

- **[OpenAI](https://openai.com/)** (GPT-6)
- **[Anthropic](https://www.anthropic.com/)** (Claude 3)
- **[Google Gemini](https://ai.google.dev/)**
- **[Synthetic](https://synthetic.new/)** (複数のオープンソースモデル)
- **[Ollama](https://ollama.ai/)** (ローカルモデルまたはOpenAI互換API)
- **[OpenRouter](https://openrouter.ai/)** (複数のモデルへのアクセス)
- **Mock** (デフォルト、APIキーなしでのテスト用)

#### Synthetic (複数のオープンソースモデル)

Syntheticを使用して、非常に合理的な価格で多数のオープンソースAIモデルにアクセスできます。SyntheticはOpenAI互換APIを提供し、さまざまなオープンソースモデルとの作業を容易にします。

- **開始:** [synthetic.new](https://synthetic.new/)
- **APIドキュメント:** [dev.synthetic.new/docs](https://dev.synthetic.new/docs)
- **推奨モデル:**
  - `hf:Qwen/Qwen3-235B-A22B-Instruct-2507` (推奨、ただしすべてのモデルを広範にテストしたわけではありません)
- **利用可能なモデル:** [Always-On Models](https://dev.synthetic.new/docs/api/models#always-on-models)を参照

**設定:**
```json
{
  "ai": {
    "provider": "openai",
    "apiKey": "your-synthetic-api-key",
    "url": "https://api.synthetic.new/openai/v1",
    "model": "hf:Qwen/Qwen3-235B-A22B-Instruct-2507"
  }
}
```

**主な利点:**
- さまざまなオープンソースモデルへのアクセス
- 費用対効果の高い価格設定
- 簡単な統合のためのOpenAI互換API
- ベンダーロックインなし

**注意:**
- Syntheticは OpenAI 互換インターフェースを提供するため、設定では `openai` プロバイダーを使用します
- `url` フィールドはデフォルトのOpenAIエンドポイントをSyntheticに向けるように上書きします
- OpenAI自体にはResponses APIで問い合わせ、OpenAI以外の`url`にはchat completionsで問い合わせます
- APIキーが必要です - [synthetic.new](https://synthetic.new/)から取得してください

### 安全機能

- **デフォルトで読み取り専用**: AIは明示的に変更を求められない限り、SELECTクエリを優先
- **危険な操作の警告**: DROP、DELETE、TRUNCATE操作は警告を表示
- **確認が必要**: 破壊的な操作には追加の確認が必要
- **スキーマ検証**: クエリは現在のスキーマに対して検証されます

### 確認プロンプトの無効化

自動化やスクリプト用に、破壊的コマンド(DROP、DELETE、TRUNCATE)の確認プロンプトを無効にする方法:

1. **コマンドラインフラグ**:
   ```bash
   cqlai --no-confirm -e "TRUNCATE my_table;"
   ```

2. **環境変数**:
   ```bash
   export CQLAI_NO_CONFIRM=true
   cqlai -e "DROP TABLE old_data;"
   ```

3. **設定ファイル** (`cqlai.json`):
   ```json
   {
     "requireConfirmation": false
   }
   ```

**注意**: 本番環境では注意して使用してください。これらの設定は、偶発的なデータ損失を防ぐための安全プロンプトを無効にします。

## MCPサーバー

`cqlai mcp` を使うと、AIアシスタントがCQLAIを通して1つのCassandraクラスタを扱えます。
アシスタントは [Model Context Protocol](https://modelcontextprotocol.io)(MCP)で接続します。
CQLAIが接続を持ち、ステートメントを実行し、結果をJSONで返します。

アシスタントがMCPクライアントです。このモードではCQLAIはAIプロバイダを呼ばないので、
プロバイダの設定は不要です。

サーバーがデータやスキーマを変更することはありません。変更が必要なときはモデルが提案し、
CQLAIがその影響を示し、実行するかどうかはあなたが決めます。

### 起動

起動のしかたは2つあります。

**`cqlai mcp`** はいつもどおりシェルを開き、そこから `http://127.0.0.1:7845/mcp` で
MCPを提供します(設定で変更できます)。`FILE > CONNECT` で選んだ接続を、その接続の設定で提供し、別の接続を
選べばそちらに切り替わります。クラスタに接続できなくても起動し、その場合は `CONNECT` を
開いて接続を選べるようにします。提供中はステータスバーに `MCP: :7845` と表示されます。

`FILE > MCP SERVER` で、クライアントの設定に追加する内容がコピーできる形で表示されます:

```json
{
  "mcpServers": {
    "cqlai": {
      "type": "http",
      "url": "http://127.0.0.1:7845/mcp"
    }
  }
}
```

**トークン。** オンにしない限りオフです。PREFERENCES の MCP SERVER で
`Require token` にチェックを入れるか、`cqlai.json` の `mcp` ブロックに
`"token": true` を書くか、`cqlai mcp --token` で起動するとオンになります。
オンのときはすべてのリクエストにトークンが必要で、上のクライアント設定に
トークンを入れた `headers` が加わります:

```json
"headers": { "Authorization": "Bearer <token>" }
```

トークンは、あなただけが読める `~/.cassandra/cqlai_mcp_token` にあります。
このファイルはトークンをオンにして最初に `cqlai mcp` を実行したときに作られ、シェルを起動するたびに同じ
トークンが使われるので、クライアントの設定は変わりません。取得する方法は2つあります:

- シェルで: `FILE > MCP SERVER` が、`Authorization` ヘッダーにトークンを入れた
  クライアント設定を表示します。
- ターミナルで: `cat ~/.cassandra/cqlai_mcp_token`

CQLAI 0.3.3 以前は、トークンを `~/.cqlai_mcp_token` に、監査ログを
`~/.cqlai_mcp_audit.log` に置いていました。どちらも次に使うときに `~/.cassandra`
へ移されるので、古いトークンで設定したクライアントはそのまま動きます。

トークンを持つ人はサーバーが許可する操作ができるので、パスワードと同じように扱い、
共有するものに含めないでください。変更するにはファイルを削除します。次の `cqlai mcp` が
新しいトークンを作るので、クライアントの設定も新しいトークンに更新してください。
あなた以外も読めるファイルは使われず、その旨が表示されます。
`chmod 600 ~/.cassandra/cqlai_mcp_token` で直せます。

**別のアドレスで、TLSで提供する。** 次の設定は PREFERENCES の MCP SERVER、
`cqlai.json` の `mcp` ブロック、`cqlai mcp` のオプションにあります。
`cqlai mcp` の起動時に適用されます。

| PREFERENCES | `cqlai.json` | オプション | 内容 |
|---|---|---|---|
| Listen on | `listen` | `--listen` | 提供するアドレス。未設定なら `127.0.0.1` |
| Port | `port` | `--port` | ポート。未設定なら `7845` |
| Require token | `token` | `--token` | すべてのリクエストにトークンを求める。未設定ならオフ |
| TLS certificate | `tlsCert` | `--tls-cert` | この証明書でHTTPSを提供する (PEM) |
| TLS key | `tlsKey` | `--tls-key` | 証明書の秘密鍵 (PEM) |
| TLS client CA | `tlsClientCA` | `--tls-client-ca` | 各クライアントに、このCAが署名した証明書を求める (PEM) |

このマシン自身のアドレス (`127.0.0.1`、`::1`、`localhost`) 以外では、ネットワーク
からサーバーに届きます。その場合はTLSと、トークンまたはクライアントCAが必要です。
ないときは起動せず、ステータスバーに `MCP: OFF` と表示され、`FILE > MCP SERVER`
に理由が表示されます。例:

```json
{
  "mcp": {
    "listen": "0.0.0.0",
    "token": true,
    "tlsCert": "/etc/cqlai/server.pem",
    "tlsKey": "/etc/cqlai/server.key"
  }
}
```

**`cqlai mcp --headless`** はシェルを開きません。CQLAIを自分で起動し、stdinとstdoutで
通信するクライアント向けです:

```json
{
  "mcpServers": {
    "cassandra-prod": {
      "command": "cqlai",
      "args": ["mcp", "--headless", "--connection", "prod"]
    }
  }
}
```

`--connection` で保存済みの接続を名前で指定します。指定しなければデフォルトの接続を
使います。パスワードは接続と一緒に保存したもの、または `CQLAI_PASSWORD` です。
クラスタに接続できなくても起動し、最初にツールが呼ばれたときに接続します。

| オプション | 内容 |
|---|---|
| `--headless` | シェルなし: stdinとstdoutでMCPを提供 |
| `--port N` | シェルがMCPを提供するポート(既定: 設定値、または7845) |
| `--listen アドレス` | シェルがMCPを提供するアドレス(既定: 設定値、または127.0.0.1) |
| `--token` | すべてのリクエストにトークンを求める(既定: 設定値、またはオフ) |
| `--tls-cert ファイル`, `--tls-key ファイル` | この証明書と鍵でHTTPSを提供 (PEM) |
| `--tls-client-ca ファイル` | 各クライアントに、このCAが署名した証明書を求める (PEM) |
| `--connection 名前` | ヘッドレス: 使う保存済みの接続 |
| `--vault-path パス` | ヘッドレス: このVault/OpenBaoのパスからユーザー名とパスワードを読み取る |
| `--permit SELECT,DESCRIBE` | 設定が許可するコマンドのうち、これだけを許可 |
| `--keyspaces ks1,ks2` | 設定が許可するキースペースのうち、これだけを見せる |
| `--max-rows N` | ページサイズ(設定より小さい場合) |
| `--audit-log パス` | 監査ログの場所。`-` で無効 |
| `--config-file パス` | 読み込む設定ファイル |

サーバーにできることを決めるオプションは、設定を狭めることしかできません。広げることは
できません。`--port`、`--listen`、`--token`、TLSのオプションは提供のしかたを決めるもので、
設定を置き換えます。

### ツール

| ツール | 内容 |
|---|---|
| `connection_info` | 接続先と、そこで何ができるか。モデルは最初に呼ぶべきです。 |
| `list_keyspaces` | 見えるキースペース(仮想キースペースを含む) |
| `list_tables` | キースペースのテーブルと、それぞれのパーティションキーとクラスタリングキー |
| `get_schema` | テーブルのキーと列 |
| `fuzzy_search` | 名前が単語に一致するキースペースとテーブル。綴りが同じもの、または母音や文字が抜けたり1文字違ったりしても音が似ているもの(`hyto` で `hayato` が見つかる)。一致した理由も示します。 |
| `describe` | キースペース、テーブル、型、インデックス、ビュー、関数、集約のCQL定義(`DESCRIBE` と同じ出力) |
| `query` | `SELECT` を1つ実行し、1ページ分の行と次のページのトークンを返す。`Auto fetch` がオンならすべての行 |
| `trace_query` | トレースを有効にして `SELECT` を1つ実行し、行とトレースを返す |
| `node_status` | ノードの設定、スレッドプール、接続中のクライアント、キャッシュ、コンパクション、ディスク使用量(仮想テーブルから。Cassandra 4.0以降)。秘密を含む設定は隠されます。 |
| `table_size` | テーブルのパーティション数と平均サイズのCassandraによる推定値 |
| `list_roles` | ロールの一覧と、指定したロールの権限。パスワードは決して返しません |
| `propose_change` | あなたが実行するための変更を提案します。CQLAIが実行することはありません。下記参照。 |

最初の4つは `CHAT` ビューのAIが使うのと同じツールです。ツールは、必要なものを設定が
許可している場合だけ提供されます。`SELECT` が許可されていなければ `query`、
`trace_query`、`node_status`、`table_size` は提供されません。

サーバーは次のものも提供します:

- **リソース:** 見える各キースペースの定義と、`cql://schema/{keyspace}/{table}` の
  各テーブルの定義。クライアントが読み込んで添付できます。スキーマが変わると、
  どこで変更されてもクライアントに通知されます。
- **プロンプト:** テーブル定義をレビューする `review_table` と、クエリをトレースして
  時間の使われ方を説明する `diagnose_query`。シェルの `Alt+A` と同じ指示を使います。

### 変更の提案

MCPサーバーが `INSERT`、`UPDATE`、`DELETE`、`BATCH`、`CREATE`、`ALTER`、`DROP`、
`TRUNCATE` を実行することはありません。変更したいモデルは、ステートメントを渡して
`propose_change` を呼びます。CQLAIはそれを確認し(1ステートメント、キースペース付きの
テーブル名、隠したテーブルを含まない)、実行せずに次を返します:

- コピーできる形のステートメント
- 実行される接続
- 何が起きるか: モデル自身の説明ではなく、ステートメントの種類ごとにCQLAIに書かれた
  警告。たとえば、`DROP TABLE` は全ノードのデータを削除し、スナップショットは
  `auto_snapshot` が有効なときだけ取られること。列の削除は元に戻せないこと。
  レプリケーションの変更はリペアするまでデータを移動しないこと。主キー全体を指定しない
  `DELETE` はパーティション全体を削除すること。`INSERT` は既存の行を上書きすること。

モデルには、ステートメントとすべての警告をあなたに示すよう伝えます。

`cqlai mcp` では、提案はシェルにも表示されます。警告はコンソールに、ステートメントは
実行されないままプロンプトに入ります。Enterを押すと実行されます。誰も入力していない
ステートメントなので、`Confirm changes` の設定に関係なく、シェルは必ずキャンセルを
選択した状態で確認します。編集すれば、それはあなたのステートメントとなり、入力した
ものと同じように確認されます。

### 拒否されたステートメントは返される

設定によって拒否されたとき(`SELECT` が許可されていない、隠したキースペースやテーブル、
値を隠す列、スキャンなど)、応答は「拒否」だけではありません。理由と正確なステートメントを
返し、あなたに示すようモデルに伝えるので、必要ならあなた自身が実行できます。設定が
提供していないツールも、実行するはずだったステートメントを同じように返します。
`describe` はその `DESCRIBE` を、`list_roles` はその `LIST ROLES` を返します。

`cqlai mcp` では、ステートメントは実行されないままプロンプトにも入り、理由はコンソールに
表示されます。実行の前には、提案された変更と同じように確認されます。

拒否とともにクラスタから返るものはありません。返るのはモデル自身のステートメントだけです。
`GRANT`、`REVOKE`、ロールとユーザーの変更、`USE`、そしてCQLAIが1つのステートメントとして
読めないものは、返されずに拒否されます。

### モデルにできること

`PREFERENCES` ウィンドウの2つのセクションで設定します:

- **MCP SERVER**: モデルに見えるキースペース、決して見えないテーブル、値を隠す列、
  スキャンを許可するか、各種の上限、監査ログの場所。
- **MCP SERVER - PERMITTED COMMANDS**: `SELECT`、`DESCRIBE`、`LIST` のそれぞれの許可。
  3つとも既定で許可されています。データやスキーマを変更するものは許可できず、提案される
  だけです。

`CONNECT` にも保存済みの接続ごとに同じ2つのセクションがあります。接続の設定は
`PREFERENCES` を狭めることしかできず、`PREFERENCES` が許可しないコマンドは薄く表示され、
チェックできません。

設定は `cqlai.json` の `mcp` に保存されます。シェルでは `PREFERENCES` か `CONNECT` を
保存した時点で有効になり、チェックを外したコマンドは再接続しなくても次の呼び出しから
拒否されます。ポートは次に `cqlai mcp` を起動したときに、ヘッドレスのサーバーは起動時に
設定を読み込みます。

### セキュリティ

モデルは信頼しません。間違えることがあり、クラスタから読んだテキストに誘導される
こともあるからです。そのため、すべての規則はモデルの依頼に関係なく、呼び出しごとに
CQLAIの中で適用されます。

- **1回の呼び出しに1ステートメント。** `SELECT ...; DROP ...` は拒否されます。
- **許可された読み取りだけを実行。** ステートメントはCQLAIが分類し、認識できないものは
  拒否されます。
- **変更は決して実行されない。** 影響とともに提案され、実行するのはあなたです。
  `GRANT`、`REVOKE`、ロールとユーザーの変更、`USE` は提案もされません。
- **テーブルは `キースペース.テーブル` で指定。** キースペースのない名前は拒否されます。
- **隠したものは隠れたまま。** 隠したキースペースとテーブルは一覧にも、定義にも、検索
  結果にも、エラーにも出ません。パスワードのハッシュを持つ `system_auth` は常に隠れています。
- **システムキースペース。** キースペースの一覧がないとき、`system`、`system_schema`、
  `system_traces` などの `system_` キースペースは、PREFERENCES の MCP SERVER で
  `System keyspaces` にチェックを入れたとき (`"systemKeyspaces": true`) だけ見えます。
  一覧があるときは、見せたいものを一覧に入れてください。`node_status` はどちらの場合も、
  deny に入っているか一覧から外れていない限り `system_views` を読みます。
- **システムテーブルは隠したものを除きます。** `system_schema`、`system.size_estimates`、
  一部の仮想テーブルには、キースペースとテーブルごとの行があります。deny、キースペースの一覧、
  システムキースペースを外すことで何かを隠しているときは、隠したものについての行は除かれ、
  そうしたテーブルへの `SELECT` は、行を確かめられるように `keyspace_name` (とテーブル名) を
  そのままの名前で返す必要があります。何も隠していないときは、そのまま読めます。
  `system_auth` のテーブルを説明する行は残ります。どのクラスタでも同じだからです。
  データは隠れたままです。
- **値を隠す列。** 値は `[redacted]` として返ります。そうした列を持つテーブルでは、
  `SELECT` は `*` か列名を使う必要があり、`JSON`、別名、関数、その列に対する条件は使えません。
- **マテリアライズドビューはテーブルに従う。** ビューはベーステーブルの行を持つので、
  テーブルに対するdenyや値の隠しは、そのテーブルのすべてのビューにも適用されます。
- **秘密の設定。** `system_views.settings` では、名前に `password`、`secret`、
  `credential` を含む設定の値は、`query` からでも `node_status` からでも `[redacted]`
  として返ります。そこへの `SELECT` は `*` か列名を使う必要があり、絞り込みは `name`
  でしかできません。
- **隠したものへの権限。** `list_roles` は、隠したキースペースやテーブルへの権限を
  除きます。その名前が分かってしまうからです。
- **スキャン。** `ALLOW FILTERING` とパーティションをまたぐ集約は、許可しない限り拒否されます。
- **ページ。** クエリは `Page size` で変えない限り1回100行を返します。クライアントが
  `page_size` で別の数を求めれば、その数がそのまま使われます。`Auto fetch` にチェックを
  入れると (`"autoFetch": true`)、クエリはページを自分で読み、すべての行を1回で返します。
  大きなテーブルでは大量になります。
- **上限。** 呼び出しは1つずつ、1分に60回まで。リソースやプロンプトの読み取りも
  1回の呼び出しに数えられ、PREFERENCESで上限を変えると次の呼び出しから適用されます。
  読む各ページにリクエストのタイムアウトが適用されます。長い値は切り詰められます。
- **資格情報なし。** ユーザー名やパスワードを受け取ったり返したりするツールはありません。
- **設定しない限りこのマシンだけ、Webページは常に拒否。** シェルは `Listen on` で
  変えない限り `127.0.0.1` でMCPを提供します。ブラウザのWebページからのリクエストは
  拒否されます。トークンはオンにしない限りオフで、その場合このマシン上のものは何でも
  サーバーが許可する操作ができます。それ以外のアドレスでは、TLSと、トークンまたは
  クライアント証明書が必要です。
- **専用のセッション。** サーバーはクラスタに専用のセッションで接続するので、モデルの
  クエリがシェルの一貫性レベルやトレース設定を変えることはありません。
- **監査ログ。** すべての呼び出しが拒否も含めて `~/.cassandra/cqlai_mcp_audit.log` に書かれます。
  ステートメントは値 (文字列、数値、UUID、真偽値) を `?` に置き換えて書かれ、値を
  繰り返すエラーからはその値が取り除かれます。行が書かれることはありません。
  読めるのはあなただけです。

最も強い制御は、CQLAIがログインするCassandraのロールです。MCPサーバーの接続には、
必要なものだけを読める専用のロールを使ってください:

```sql
CREATE ROLE mcp_reader WITH LOGIN = true AND PASSWORD = '...';
GRANT SELECT ON KEYSPACE shop TO mcp_reader;
GRANT SELECT ON KEYSPACE system_traces TO mcp_reader;  -- trace_query 用
GRANT DESCRIBE ON ALL ROLES TO mcp_reader;              -- LIST ROLES 用
```

CQLAIが制御できないこと: ツールが返すものはすべてモデルのプロバイダに届きます。
外に出してはいけないものは、見えるキースペースと値を隠す列で除いてください。

## Apache Parquetサポート

CQLAIは、Apache Parquet形式の包括的なサポートを提供し、モダンなデータエコシステムとの統合に最適です。

### 主な利点

- **効率的なストレージ**: 優れた圧縮を備えたカラムナー形式(CSVより50〜80%小さい)
- **高速分析**: Spark、Presto、その他のエンジンでの分析クエリ用に最適化
- **型の保持**: コレクションとUDTを含むCassandraデータ型を維持。`decimal`、`varint`、`duration` はテキスト (`-12.345`、`1mo2d1h30m`) として書かれるので、桁、月、日がすべて保たれ、`COPY FROM` は元の型として読み戻します
- **機械学習対応**: pandas、PyArrow、MLフレームワークと直接互換
- **ストリーミングサポート**: 大規模データセット用のメモリ効率の良いストリーミング。行は読んだそばからファイルに書かれ、最後まで溜め込まれません
- **パーティション分割エクスポート**: パーティション値の数に制限はありません。別のパーティションのために閉じたファイルは、新しい `part-NNNNN.parquet` で続きが書かれ、上書きされることはありません

### クイック例

```sql
-- Parquetにエクスポート(拡張子から自動検出)
COPY users TO 'users.parquet';

-- 圧縮付きでエクスポート
COPY events TO 'events.parquet' WITH FORMAT='PARQUET' AND COMPRESSION='ZSTD';

-- Parquetからインポート
COPY users FROM 'users.parquet';

-- 各クエリを独立したParquetファイルとして保存
AUTOSAVE PARQUET 'results/';
SELECT * FROM large_table WHERE condition = true;
AUTOSAVE OFF;
```

### サポートされる機能

- すべてのCassandraプリミティブ型(int、text、timestamp、uuidなど)
- コレクション型(list、set、map)
- ユーザー定義型(UDT)
- フローズンコレクション
- MLワークロード用のベクトル型(Cassandra 5.0+)
- 複数の圧縮アルゴリズム(Snappy、GZIP、ZSTD、LZ4)

詳細なドキュメントについては、[Parquetサポートガイド](docs/PARQUET_jp.md)を参照してください。

## 既知の制限事項

### JSON出力(AUTOSAVE JSONと--format json)

データをJSONとして出力する場合、基礎となるgocqlドライバーが動的型を処理する方法により、いくつかの制限があります:

#### NULL値
- **問題**: プリミティブカラム(int、boolean、textなど)のNULL値が`null`ではなくゼロ値(`0`、`false`、`""`)として表示されます
- **原因**: gocqlドライバーは、動的型(`interface{}`)にスキャンする際にNULLに対してゼロ値を返します
- **回避策**: `SELECT JSON`クエリを使用して、Cassandraサーバー側から適切なJSONを返します

#### ユーザー定義型(UDT)
- **問題**: JSON出力でUDTカラムが空のオブジェクト`{}`として表示されます
- **原因**: gocqlドライバーは、コンパイル時にその構造を知らないとUDTを適切にアンマーシャルできません
- **回避策**: 適切なUDTシリアライゼーションには`SELECT JSON`クエリを使用します

#### 例
```sql
-- 通常のSELECT(制限があります)
SELECT * FROM users;
-- 返却: {"id": 1, "age": 0, "active": false}  -- ageとactiveはNULLの可能性があります

-- SELECT JSONを使用(型を正しく保持)
SELECT JSON * FROM users;
-- 返却: {"id": 1, "age": null, "active": null}  -- NULLが適切に表現されます
```

**注意**: 複雑な型(list、set、map、vector)はJSON出力で適切に保持されます。

## 開発

`cqlai`で作業するには、Go(≥ 1.24)が必要です。

#### セットアップ

```bash
# リポジトリをクローン
git clone https://github.com/axonops/cqlai.git
cd cqlai

# 依存関係をインストール
go mod download
```

#### ビルド

```bash
# 標準バイナリをビルド
make build

# レース検出付きの開発バイナリをビルド
make build-dev
```

#### テストとリンターの実行

```bash
# すべてのテストを実行
make test

# カバレッジレポート付きでテストを実行
make test-coverage

# リンターを実行
make lint

# すべてのチェックを実行(format、lint、test)
make check
```


## 技術スタック

- **言語:** Go
- **TUIフレームワーク:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **TUIコンポーネント:** [Bubbles](https://github.com/charmbracelet/bubbles)
- **スタイリング:** [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Cassandraドライバー:** [gocql](https://github.com/gocql/gocql)

## 謝辞

CQLAIは、特にApache Cassandraをはじめとする複数のオープンソースプロジェクトの基盤の上に構築されています。分散データベースの分野への優れた仕事と貢献に対して、Apache Cassandraコミュニティに心から感謝いたします。

Apache Cassandraは、無料でオープンソースの分散型ワイドカラムストアNoSQLデータベース管理システムで、多数の汎用サーバー上で大量のデータを処理するように設計されており、単一障害点のない高可用性を提供します。

### Apache Cassandraリソース

- **公式ウェブサイト**: [cassandra.apache.org](https://cassandra.apache.org/)
- **ソースコード**: [GitHub](https://github.com/apache/cassandra)またはApache Gitリポジトリ（`gitbox.apache.org/repos/asf/cassandra.git`）で利用可能
- **ドキュメント**: [Apache Cassandraウェブサイト](https://cassandra.apache.org/)で包括的なガイドとリファレンスが利用可能

CQLAIは、さまざまなCassandraツールとユーティリティの機能を組み込み拡張し、CassandraデベロッパーとDBAに最新で効率的なターミナル体験を提供するために強化しています。

ユーザーには、メインのApache Cassandraプロジェクトを探索して貢献することをお勧めします。また、[GitHubディスカッション](https://github.com/axonops/cqlai/discussions)や[Issues](https://github.com/axonops/cqlai/issues)ページを通じて、CQLAIへのフィードバックや提案をお寄せください。

## コミュニティ & サポート

### 参加する
- **アイデアを共有**: [GitHubディスカッション](https://github.com/axonops/cqlai/discussions)で新機能を提案してください
- **問題を報告**: バグを見つけましたか？ [Issueを開く](https://github.com/axonops/cqlai/issues/new/choose)
- **貢献**: プルリクエストを歓迎します！ガイドラインについては[CONTRIBUTING.md](CONTRIBUTING.md)を参照してください
- **スターをつける**: CQLAIが役に立つと思ったら、リポジトリにスターをつけてください！

### つながりを保つ
- **ウェブサイト**: [axonops.com](https://axonops.com)
- **お問い合わせ**: サポートオプションについては当社のウェブサイトをご覧ください

## ライセンス

このプロジェクトはApache 2.0ライセンスの下でライセンスされています。詳細については[LICENSE](LICENSE)ファイルを参照してください。

サードパーティの依存関係ライセンスは、[THIRD-PARTY-LICENSES](THIRD-PARTY-LICENSES/)ディレクトリで入手できます。ライセンス帰属を再生成するには、`make licenses`を実行してください。

## 法的通知

*このプロジェクトには、プロジェクト、製品、またはサービスの商標またはロゴが含まれている場合があります。第三者の商標またはロゴの使用は、それらの第三者のポリシーに従います。*

- **AxonOps**はAxonOps Limitedの登録商標です。
- **Apache**、**Apache Cassandra**、**Cassandra**、**Apache Spark**、**Spark**、**Apache TinkerPop**、**TinkerPop**、**Apache Kafka**、**Kafka**は、Apache Software Foundationまたはその子会社のカナダ、米国および/またはその他の国における登録商標または商標です。
- **DataStax**は、DataStax, Inc.およびその子会社の米国および/またはその他の国における登録商標です。

---

<div align="center">
  <p><a href="https://axonops.com">AxonOps</a>チームがを込めて作成</p>
</div>
