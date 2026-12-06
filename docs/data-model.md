# データモデル: サウナ施設の予約とサ活ログ

全体の方針（データは複数施設に対応、画面は1施設向け）と実装の計画は [design.md](design.md) を参照してください。

列の型や外部キーの書き方は、同梱ドキュメントの `schema.md` と `models.md` にあるものを使います。

## 全体の関係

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

## 施設と、その設備

### facilities（施設）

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

### facility_members（施設と人のつながり）

最初から作ります。権限の判定を最初から「この施設のメンバーかどうか」で書けるようにするためです。

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| user_id | ForeignID | |
| role | Enum(owner, staff) | |
| | | unique(facility_id, user_id) |

### sauna_rooms（サウナ室）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | |
| kind | Enum(dry, steam, finnish) | |
| temperature_c | SmallInteger | 設定温度 |
| capacity | SmallInteger | |
| self_loyly | Boolean | セルフロウリュの可否 |

### water_baths（水風呂）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | |
| temperature_c | Decimal(3,1) | |
| depth_cm | SmallInteger, NULL 可 | |

## 予約できる枠

### slot_templates（枠のひな形）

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

### time_slots（実際の時間枠）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| starts_at, ends_at | Timestamp | |
| capacity | SmallInteger | ひな形からコピーし、その枠だけ変えることもできる |
| gender | Enum(male, female, mixed) | |
| status | Enum(open, closed) | |
| | | unique(facility_id, starts_at, gender) |

### events（ロウリュ、熱波師、貸切）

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

## 予約

### reservations（予約）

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

## サ活ログとバッジ

### sauna_logs（サ活ログ）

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

### badges（バッジの種類）

| 列 | 型 | 備考 |
|---|---|---|
| code | String, unique | |
| name | String | |
| description | String | |

シーダーで入れます。

### user_badges（もらったバッジ）

| 列 | 型 | 備考 |
|---|---|---|
| user_id | ForeignID | |
| badge_id | ForeignID | |
| awarded_at | Timestamp | |
| | | unique(user_id, badge_id) |

## API とセンサー

### api_tokens（受付端末やセンサー用のトークン）

| 列 | 型 | 備考 |
|---|---|---|
| facility_id | ForeignID | |
| name | String | 例: 「受付タブレット1」 |
| token_hash | String, unique | SHA-256。トークンそのものは保存しない（`authentication.md` の推奨） |
| abilities | JSON | `["checkin"]`、`["readings"]` など、できることを限定する |
| created_by | ForeignID → users | |
| last_used_at | Timestamp, NULL 可 | |
| revoked_at | Timestamp, NULL 可 | |

### sensor_readings（センサーの値）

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

## そのほか

### exports（CSV 出力の状態）

ジョブの進み具合を画面に出すために使います。

| 列 | 型 | 備考 |
|---|---|---|
| user_id | ForeignID | |
| facility_id | ForeignID | |
| kind | String | |
| status | Enum(queued, running, done, failed) | |
| file_path | String, NULL 可 | |
| finished_at | Timestamp, NULL 可 | |

### users に足す列

| 列 | 型 | 備考 |
|---|---|---|
| is_admin | Boolean, 初期値 false | 全体の管理者 |

users、cache、jobs などの既存のテーブルは、スケルトンのものをそのまま使います。
