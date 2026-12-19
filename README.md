# go-laravel-sample

[Laravel Go](https://laravel.com/go/docs)（Laravel 公式の Go 製フルスタックフレームワーク、`go.laravel.com`）のサンプルプロジェクトです。

## 取り込み元

公式スケルトン [laravel/go](https://github.com/laravel/go) のタグ `v0.2.0`（コミット `c4f6c763d9d013675c29e98d889e62d1be1d26ab`）を取り込んで始めました。フレームワーク本体は、その後 `go.laravel.com v0.4.0` に上げています。`.agents/skills` も、スケルトンのタグ `v0.4.0` のものに合わせています。

公式の Laravel CLI（`curl -fsSL https://laravel.com/install.sh | sh` → `laravel new <name> --go`）は使っていません。開発環境を Nix(home-manager) で管理しており、`~/.laravel` やシェルの PATH 設定を変更しない方針のためです。

## Go モジュール名が `app` である理由

`go.mod` のモジュール名は `github.com/sasatake/go-laravel-sample` ではなく `app` です。公式ドキュメントに「アプリケーションの Go モジュール名はプロジェクト名にかかわらず常に `app`」と書かれており、自前パッケージの import も `app/models`、`app/routes` のような形を前提にしています。Laravel CLI やコード生成もこの名前に依存しているため、公式の形のままにしています。

このリポジトリはライブラリとして `go get` される想定ではないので、モジュール名がリポジトリの URL と一致していなくても問題ありません。

## セットアップ（CLI を使わない場合）

前提: Go 1.27 以上、Node.js LTS、Docker（Docker Compose）

```shell
docker compose up -d --wait  # PostgreSQL を起動
cp .env.example .env
go run . key:generate      # APP_KEY を設定
npm ci && npm run build    # フロントエンドのビルド（public/build）
go run . migrate           # マイグレーション（PostgreSQL が必要）
go run . serve             # http://127.0.0.1:8000
```

開発時のホットリロードは `npm run dev`（air と Vite Plus を同時起動）を使います。ヘルスチェックは `GET /up` です。

### PostgreSQL（Docker Compose）

`compose.yaml` で PostgreSQL 18 を起動します。`.env.example` の `DATABASE_URL=postgres://postgres@127.0.0.1/laravel` にそのまま接続できるように、ユーザー `postgres`・データベース `laravel`・パスワードなし（`trust` 認証）にしています。パスワードなしで接続できるため、ポートは `127.0.0.1:5432` にだけ公開しています。ローカル開発専用の設定です。

```shell
docker compose up -d --wait  # 起動（ヘルスチェックが通るまで待つ）
docker compose down          # 停止（データは名前付きボリュームに残る）
docker compose down -v       # 停止してデータも削除
```

`go test ./...` もこの PostgreSQL を使います（テスト用に `laravel_test_1` のようなデータベースが自動で作られます）。

### DB の中身を見る（pgweb）

`docker compose up -d` を実行すると、PostgreSQL と一緒に [pgweb](https://github.com/sosedoff/pgweb) も起動します。ブラウザで http://127.0.0.1:8081 を開くと、テーブルの一覧と中身、SQL の実行結果を確認できます。PostgreSQL と同じく、ポートは `127.0.0.1` にだけ公開しています。

ターミナルで見るときは、`docker compose exec postgres psql -U postgres -d laravel` で psql に入れます。

## Laravel CLI（プロジェクト内だけで使う）

Laravel CLI は PC 全体にはインストールせず、このリポジトリの `bin/laravel` に置いて使います。`bin/` は `.gitignore` で Git 管理から外しています。公式インストーラと違い、`~/.laravel` やシェルの PATH、`~/.config/laravel-cli` には何も書き込みません。

`bin/laravel` は `scripts/install-laravel-cli.sh` で入れます。公式インストーラと同じリリースのバイナリを GitHub から取得し、スクリプトに書いたチェックサム（SHA-256）で検証してから `bin/` に置きます。対応しているのは macOS（arm64 / x86_64）と Linux（arm64 / x86_64）です。

バージョンを上げるときは `--upgrade` を使います。最新版（またはバージョンを指定したもの）の `sha256.sum` をリリースから取得し、スクリプト内の `VERSION` とチェックサムを書き換えたうえで `bin/laravel` を入れ替えます。書き換えはスクリプトの差分として残るので、`git diff` で確認してからコミットしてください。

```shell
./scripts/install-laravel-cli.sh --upgrade         # 最新版にする
./scripts/install-laravel-cli.sh --upgrade 0.6.0   # バージョンを指定する（下げることもできる）
```

チェックサムはバイナリと同じ GitHub のリリースから取るので、防げるのはダウンロードの破損や途中での差し替えまでです。リリースそのものが改ざんされた場合は見抜けません（公式インストーラも同じです）。

```shell
./scripts/install-laravel-cli.sh   # bin/laravel を入れる（同じバージョンが入っていれば何もしない）
./bin/laravel --version
./bin/laravel route:list
./bin/laravel migrate
./bin/laravel dev            # サーバー・キュー・Vite をまとめて起動
```

### direnv で `laravel` だけで呼ぶ

[direnv](https://direnv.net/) を使うと、このディレクトリに入っている間だけ `bin/` が PATH に入り、`./bin/laravel` を `laravel` と打てます。ディレクトリを出ると PATH は元に戻ります。設定は `.envrc`（`PATH_add bin` の1行）です。

direnv 本体はリポジトリに含めていないので、各自の環境に入れます。Nix(home-manager) なら `programs.direnv.enable = true;` を設定します。入れたあと、最初の1回だけ許可が必要です。

```shell
direnv allow
laravel --version
```

CLI がなくても、`go run . <command>`（例: `go run . migrate`）で同じアプリのコマンドを実行できます。

---

以下は公式スケルトンの README です。

<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
