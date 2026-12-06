# 設計: サウナ施設の予約とサ活ログ

Laravel Go（`go.laravel.com` v0.2.0）の機能をひととおり使うためのサンプルアプリの設計です。データモデルと実装の計画をまとめます。

## 概要

サウナ施設の時間枠やロウリュのイベントを予約できて、利用者が自分のサウナ体験（サ活）を記録できるサービスです。

- **ユーザー向け**: 施設の情報、時間枠とイベントの予約、キャンセル待ち、混雑や水風呂の温度のリアルタイム表示、サ活ログ、バッジ
- **管理向け**: 施設・設備・時間枠・イベントの管理、予約者の一覧と受付状況、利用状況の集計と CSV 出力
- **REST API**: 受付端末の QR 受付、センサーからの温度や人数の受け取り
- **ジョブと定期実行**: 予約メール、前日のリマインド、写真の縮小、時間枠の自動生成、月ごとのサ活レポート、キャンセル待ちの繰り上げ

## 方針: データは複数施設に対応、画面は1施設向け

最初は1つの施設だけで運用し、あとで複数の施設に広げます。

あとから移行するときの手間を小さくするため、データは最初から複数施設に対応した形にしておきます。画面と機能は1施設向けに作ります（施設を選ぶ画面は出しません）。

本当に1施設だけの前提で作ると、移行のときに次の作業がすべて必要になります。

- 全テーブルへの `facility_id` の追加と、既存データへの値の埋め込み（マイグレーションは前に進めるだけで、戻す処理を書かないので、何段階かに分ける必要がある）
- 重複の禁止の制約を「施設ごと」に変える
- URL の変更（メールのリンクや QR に入れた URL にも影響する）
- 権限の判定の作り直し
- 一覧や集計への施設の条件の付け忘れによる、よその施設のデータの漏れ
- キャッシュのキー、配信のチャンネル名、API トークン、設定値の施設ごとへの変更
- テストの書き直し

### 複数施設に対応しておくための決まり

1. 施設に属するデータには、すべて `facility_id` を持たせる。重複の禁止も施設ごとにする。
2. 「今の施設」を取り出す処理を1か所にまとめる。最初は唯一の施設を返し、あとで URL の slug から取る形に変える。
3. 権限の判定（ポリシー）は「この施設のメンバーか・オーナーか」で書く。`users.is_admin` は全体の管理者として常に許可する。
4. 配信のチャンネル名、キャッシュのキー、API トークンには、施設の ID を入れる（例: `facility.1.crowd`）。
5. 営業や定員の設定は `.env` に書かず、テーブルに持たせる。

サ活ログとバッジはユーザーに属するデータなので、施設にはひもづけません。最初から複数の施設をまたいで記録できるようにしておきます。

## データモデル

列の型や外部キーの書き方は、同梱ドキュメントの `schema.md` と `models.md` にあるものを使います。

### 全体の関係

```
users ─┬─< facility_members >─ facilities ─┬─< sauna_rooms
       │                                   ├─< water_baths
       │                                   ├─< slot_templates ──(生成)──> time_slots
       │                                   ├─< time_slots ─────┐
       │                                   ├─< events ─────────┤
       ├─< reservations >──────────────────┴───────────────────┘ （枠かイベントのどちらか一方）
       ├─< sauna_logs >── facilities（NULL 可）
       ├─< user_badges >── badges
       └─< exports
facilities ─< sensor_readings
facilities ─< api_tokens
```

`─<` は「1対多」です。`facility_members` は users と facilities の「多対多」をつなぐテーブルです。

### 施設と、その設備

#### facilities（施設）

最初は1件だけ入れます。

| 列 | 型 | 備考 |
|---|---|---|
| id | ID | |
| slug | String, unique | 将来の URL 用（`/facilities/{slug}`） |
| name | String | |
| description | Text | |
| address | String | |
| latitude, longitude | Decimal(9,6) | 天気 API に使う |
| timezone | String | 初期値 `Asia/Tokyo` |
| has_outdoor_rest | Boolean | 外気浴スペースの有無 |
| status | Enum(draft, published) | 複数施設にしたときの掲載審査にも使う |
| cover_image_path | String, NULL 可 | |
| created_at, updated_at | Timestamps | |

#### facility_members（施設と人のつながり）

最初から作ります。権限の判定を最初から「この施設のメンバーかどうか」で書けるようにするためです。

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| user_id | ForeignID | |
| role | Enum(owner, staff) | |
| | | unique(facility_id, user_id) |

#### sauna_rooms（サウナ室）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | |
| kind | Enum(dry, steam, finnish) | |
| temperature_c | SmallInteger | 設定温度 |
| capacity | SmallInteger | |
| self_loyly | Boolean | セルフロウリュの可否 |

#### water_baths（水風呂）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | |
| temperature_c | Decimal(3,1) | |
| depth_cm | SmallInteger, NULL 可 | |

### 予約できる枠

#### slot_templates（枠のひな形）

曜日ごとの「何時から何分、定員何人、男女どちらか」を持ちます。毎日動く定期実行が、ここから time_slots を4週間先まで作ります。

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| weekday | TinyInteger | 0（日）〜6（土） |
| start_time | Time | |
| duration_minutes | SmallInteger | |
| capacity | SmallInteger | |
| gender | Enum(male, female, mixed) | |
| active | Boolean | |

#### time_slots（実際の時間枠）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| starts_at, ends_at | Timestamp | |
| capacity | SmallInteger | ひな形からコピーし、その枠だけ変えることもできる |
| gender | Enum(male, female, mixed) | |
| status | Enum(open, closed) | |
| | | unique(facility_id, starts_at, gender) |

#### events（ロウリュ、熱波師、貸切）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| sauna_room_id | ForeignID, NULL 可 | |
| kind | Enum(aufguss, guest, private) | ロウリュ、ゲストの熱波師、貸切 |
| title | String | |
| description | Text | |
| starts_at, ends_at | Timestamp | |
| capacity | SmallInteger | |
| requires_approval | Boolean | 貸切は true（申請 → 承認） |
| status | Enum(draft, published, cancelled) | |
| cover_image_path | String, NULL 可 | |

### 予約

#### reservations（予約）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | 枠やイベントからたどれるが、施設ごとの絞り込みを1つの条件で確実にするため持たせる |
| user_id | ForeignID | |
| time_slot_id | ForeignID, NULL 可 | `event_id` とどちらか一方だけが入る（CHECK 制約） |
| event_id | ForeignID, NULL 可 | 同上 |
| party_size | SmallInteger, 初期値 1 | |
| status | Enum | 下記参照 |
| offered_until | Timestamp, NULL 可 | キャンセル待ちから繰り上げたときの返事の期限 |
| code | ULID, unique | 受付の QR に入れる値 |
| checked_in_at | Timestamp, NULL 可 | |
| cancelled_at | Timestamp, NULL 可 | |
| created_at, updated_at | Timestamps | |

`status` の値:

| 値 | 意味 |
|---|---|
| pending_approval | 承認待ち（貸切） |
| confirmed | 確定 |
| waitlisted | キャンセル待ち |
| offered | 繰り上げの返事待ち |
| cancelled | キャンセル |
| checked_in | 受付済み |
| no_show | 来なかった |

- 時間枠とイベントの区別には、種類と ID を組で持つ書き方（ポリモーフィック、`Morphs`）を使いません。外部キーによる整合性のチェックが効かなくなるためです。
- 予約の確定は、トランザクションの中で枠の行を `LockForUpdate` でロックしてから行います。こうすると、同時に申し込まれても定員を超えません（`queries.md`）。
- 「同じ人が同じ枠に、有効な予約を2つ持てない」ことも、同じトランザクションの中で確認します。
- 予約を確定する処理は1か所にまとめます。キャンセル待ちの繰り上げでも同じ処理を使います。

### サ活ログとバッジ

#### sauna_logs（サ活ログ）

| 列 | 型 | 備考 |
|---|---|---|
| user_id | ForeignID | |
| facility_id | ForeignID, NULL 可 | 施設が消えたら NULL にする（`NullOnDelete`）。このサービスに載っていない施設の記録も残せる |
| reservation_id | ForeignID, NULL 可 | 予約から記録したとき |
| visited_on | Date | |
| sets | SmallInteger | セット数 |
| sauna_temp_c | SmallInteger, NULL 可 | |
| water_temp_c | Decimal(3,1), NULL 可 | |
| totonoi_score | TinyInteger | 1〜5（CHECK 制約） |
| note | Text, NULL 可 | |
| created_at, updated_at | Timestamps | |

#### badges（バッジの種類）

| 列 | 型 | 備考 |
|---|---|---|
| code | String, unique | |
| name | String | |
| description | String | |

シーダーで入れます。

#### user_badges（もらったバッジ）

| 列 | 型 | 備考 |
|---|---|---|
| user_id | ForeignID | |
| badge_id | ForeignID | |
| awarded_at | Timestamp | |
| | | unique(user_id, badge_id) |

### API とセンサー

#### api_tokens（受付端末やセンサー用のトークン）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | 例: 「受付タブレット1」 |
| token_hash | String, unique | SHA-256。トークンそのものは保存しない（`authentication.md` の推奨） |
| abilities | JSON | `["checkin"]`、`["readings"]` など、できることを限定する |
| created_by | ForeignID → users | |
| last_used_at | Timestamp, NULL 可 | |
| revoked_at | Timestamp, NULL 可 | |

#### sensor_readings（センサーの値）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| kind | Enum(sauna_temp, water_temp, occupancy) | |
| sauna_room_id | ForeignID, NULL 可 | |
| water_bath_id | ForeignID, NULL 可 | |
| value | Decimal(5,1) | |
| measured_at | Timestamp | |
| | | index(facility_id, kind, measured_at)。古い値は定期実行で消す |

実機のセンサーは想定しません。値を送るスクリプトや、管理画面からの手入力で代わりにします。

### そのほか

#### exports（CSV 出力の状態）

ジョブの進み具合を画面に出すために使います。

| 列 | 型 | 備考 |
|---|---|---|
| user_id | ForeignID | |
| facility_id | ForeignID | |
| kind | String | |
| status | Enum(queued, running, done, failed) | |
| file_path | String, NULL 可 | |
| finished_at | Timestamp, NULL 可 | |

#### users に足す列

| 列 | 型 | 備考 |
|---|---|---|
| is_admin | Boolean, 初期値 false | 全体の管理者 |

users、cache、jobs などの既存のテーブルは、スケルトンのものをそのまま使います。

## 実装の計画

1つの段階を1つの PR にし、それぞれにテストを付けて進めます。

| 段階 | 内容 | 主に使う Laravel Go の機能 | 完了の目安 |
|---|---|---|---|
| 0. 準備 | GitHub Actions で CI を用意する（`go vet`、PostgreSQL を立てての `go test`、`npm run check` と `npm run build`） | テスト | PR ごとに CI が通る |
| 1. 会員機能 | 会員登録、ログイン、ログアウト、パスワードリセット、メール確認。`share` でログイン中のユーザーを全ページに渡す。`is_admin` を追加 | 認証、入力チェック、メール（ログに出す） | 登録 → ログイン → ログアウトのテストが通る |
| 2. 施設の土台 | facilities、facility_members、sauna_rooms、water_baths。施設ページ（設備と温度）、管理画面での編集、施設のシーダー | モデル、マイグレーション、ファクトリ、ポリシー、Inertia | メンバーだけが施設を編集できる |
| 3. 枠と予約 | slot_templates、time_slots、reservations。ひな形から枠を作る定期実行。予約とキャンセル、マイページ、管理画面の予約者一覧 | 定期実行、トランザクションとロック、ページ分け | 同時に申し込んでも定員を超えないテストが通る |
| 4. 非同期の処理 | 予約完了メール、前日のリマインド、施設写真のアップロードと縮小、予約者の CSV 出力 | キュー、ジョブ、メール、ファイル保存、画像、署名付き URL（キャンセル用リンク） | ジョブを個別に試すテストが通る |
| 5. サ活ログとバッジ | 記録、一覧、月ごとの振り返り。記録したときにバッジを判定。毎月のレポートメール | イベントとリスナー、定期実行、集計 | バッジ判定のテストが通る |
| 6. API | api_tokens の発行画面。受付 API（QR の code で受付済みにする）、センサー API（値の受け取り） | トークン認証（リクエストガード）、回数制限、`api` グループ | 権限のないトークンは拒否される |
| 7. リアルタイム | 混雑、水風呂の温度、残りの枠数のリアルタイム配信 | 配信、WebSocket、Inertia の自動更新 props | センサーに値を送ると画面が変わる |
| 8. イベントとワークフロー | ロウリュや熱波師のイベント。キャンセル待ちの繰り上げ（返事の期限が切れたら次の人へ）。貸切の申請 → 承認。オーナーへの Slack 通知 | ワークフロー、通知、Slack | 繰り上げと期限切れのテストが通る |
| 9. 外部連携と仕上げ | 天気 API で「外気浴日和」を表示（結果はキャッシュ）。機能フラグ。トレース | 外部 API 呼び出し、並行処理、キャッシュ、機能フラグ | |
| 10. 複数施設へ | 施設の一覧と検索、`/facilities/{slug}/...` の URL、オーナーの招待、掲載の審査 | 検索、ポリシーの拡張 | 2つ目の施設を足しても、互いのデータが見えないテストが通る |

### 注意点

- **段階1:** スケルトンには認証の画面がないので、ここで作るログイン・会員登録・ログアウトの画面と処理が、以降すべての土台になります。
- **段階3:** 山場は定員の処理です。予約を確定する処理を1か所にまとめておき、段階8のキャンセル待ちや繰り上げでもそのまま使います。
- **段階7:** WebSocket のサーバーを別に立てる必要があるかどうかを、`websockets.md` と `broadcasting.md` で確かめてから着手します。必要なら `compose.yaml` に足します。
- **メール:** 段階4までは `MAIL_MAILER=log`（ログに出すだけ）で十分です。画面で確認したくなったら、Mailpit のようなメール確認用のツールを `compose.yaml` に足します。
- **API の名前:** この文書に書いた機能名は設計段階のものです。実装するときは、同梱ドキュメントで正確な API を確認してから書きます（`AGENTS.md` の決まりどおり）。

## まだ決めていないこと

- 予約の状態を7種類のままにするか、減らすか
- 時間枠とイベントを別のテーブルのままにするか、1つにまとめるか
- バッジの条件をコードに書くか、データとして持つか
