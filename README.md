# SOC Platform

SOC Platformは、ハニーポット・サーバーログ分析Webアプリケーションです。

CowrieなどのSSHハニーポットやWebサーバーログから得られるイベントを正規化して保存し、Goで実装したルールベース検知エンジンによってアラート化します。実際の攻撃実行機能、PoC実行機能、マルウェア実行機能は含めていません。防御・監視・分析・学習を目的としたSOC機能に絞っています。

## システム構成

```text
Browser
  |
  | http://localhost:3000
  v
Next.js Frontend
  |
  | REST API
  v
Go + Gin Backend
  |
  | database/sql
  v
PostgreSQL
  |
  +-- security_events
  +-- alerts
  +-- alert_events
```

## 技術スタック

- Frontend: Next.js, TypeScript, Tailwind CSS, App Router
- Backend: Go, Gin, database/sql
- Database: PostgreSQL, JSONB
- Development: Docker Compose

## ディレクトリ構成

```text
frontend/   Next.js UI
backend/    Go API, detection engine, migrations
scripts/    sample event seeder
```

## 起動方法

```bash
docker compose up --build
```

起動後、以下にアクセスします。

- Frontend: http://localhost:3000
- Backend health check: http://localhost:8080/health
- PostgreSQL: localhost:5432

ローカルでポートが埋まっている場合は、環境変数で変更できます。

```bash
BACKEND_PORT=18080 \
FRONTEND_PORT=13000 \
POSTGRES_PORT=15432 \
FRONTEND_ORIGIN=http://localhost:13000 \
NEXT_PUBLIC_API_BASE_URL=http://localhost:18080 \
docker compose up --build
```

## サンプルデータ投入

別ターミナルで以下を実行します。

```bash
go run scripts/seed_events.go
```

API URLを変える場合:

```bash
go run scripts/seed_events.go -api http://localhost:8080
```

投入されるシナリオ:

- `203.0.113.10`から短時間に複数のSSHログイン失敗
- `198.51.100.25`から複数回失敗後にSSHログイン成功
- `192.0.2.44`から`uname -a`、`whoami`、`wget http://example.com/a.sh`、`chmod +x a.sh`
- nginx/Web風の`http_request`、`web_attack_attempt`

## API一覧

### Health

- `GET /health`

### Events

- `POST /api/events`
- `GET /api/events`
- `GET /api/events/:id`

`GET /api/events`のフィルタ:

- `event_type`
- `source`
- `src_ip`
- `username`
- `session_id`
- `from`
- `to`
- `limit`
- `offset`

### Alerts

- `GET /api/alerts`
- `GET /api/alerts/:id`
- `PATCH /api/alerts/:id/status`

`GET /api/alerts`のフィルタ:

- `severity`
- `status`
- `src_ip`
- `rule_id`
- `from`
- `to`
- `limit`
- `offset`

ステータス変更例:

```json
{
  "status": "investigating"
}
```

### Dashboard

- `GET /api/dashboard/summary`

### Rules

- `GET /api/rules`

## DB設計

### security_events

セキュリティイベントを正規化して保存します。元ログは`raw JSONB`として保持します。

主なカラム:

- `id`
- `timestamp`
- `source`
- `sensor_name`
- `event_type`
- `src_ip`
- `dst_ip`
- `username`
- `password`
- `command`
- `url`
- `user_agent`
- `status_code`
- `session_id`
- `raw`
- `created_at`

### alerts

検知ルールによって生成されたアラートを保存します。

主なカラム:

- `id`
- `title`
- `description`
- `severity`
- `status`
- `rule_id`
- `src_ip`
- `event_count`
- `first_seen`
- `last_seen`
- `mitre_tactic`
- `mitre_technique_id`
- `mitre_technique_name`
- `summary`
- `created_at`
- `updated_at`

### alert_events

アラートと関連イベントを紐づけます。

- `alert_id`
- `event_id`

## 検知ルール

| rule_id | title | severity | MITRE |
| --- | --- | --- | --- |
| `ssh-bruteforce-001` | SSH Brute Force Detected | medium | Credential Access / T1110 |
| `common-credential-001` | Common Credential Login Attempt | low | Credential Access / T1110.001 |
| `success-after-failures-001` | Successful Login After Multiple Failures | high | Initial Access / T1078 |
| `suspicious-command-001` | Suspicious Command Executed | medium | Execution / T1059 |
| `malware-download-001` | Possible Malware Download Attempt | high | Command and Control / T1105 |

同一`rule_id`、同一`src_ip`の`open`アラートが直近10分以内に存在する場合、新規アラートを作らず、`event_count`、`first_seen`、`last_seen`、関連イベントを更新します。

## 画面説明

- `/dashboard`: 今日のイベント数、今日のアラート数、Openアラート数、重大度別件数、イベント種別件数、攻撃元IPランキング、ユーザー名ランキング、直近アラートを表示します。
- `/events`: 正規化イベントを検索し、選択したイベントのraw JSONを確認できます。
- `/alerts`: アラートを重大度、ステータス、IP、ルールIDで検索できます。
- `/alerts/[id]`: アラート概要、MITRE情報、関連イベントの時系列、raw JSON、ステータス変更ボタンを表示します。
- `/rules`: バックエンドに定義された検知ルールを一覧表示します。

## イベント投入例

```bash
curl -X POST http://localhost:8080/api/events \
  -H "Content-Type: application/json" \
  -d '{
    "timestamp": "2026-07-04T06:00:00Z",
    "source": "cowrie",
    "sensor_name": "tokyo-vps-01",
    "event_type": "ssh_login_failed",
    "src_ip": "203.0.113.10",
    "username": "root",
    "password": "123456",
    "session_id": "abc123",
    "raw": {
      "eventid": "cowrie.login.failed",
      "message": "login attempt failed"
    }
  }'
```

## 今後の拡張予定

- Cowrieログの自動取り込み
- Nginxログの取り込み
- GeoIPによる攻撃元国の可視化
- MITRE ATT&CKマッピングの強化
- LLMによるアラート要約
- IOC抽出
- インシデントレポートPDF生成
- Wazuh / Elastic / Sigma連携

## 注意

このアプリケーションはSOC分析学習用です。ハニーポット本体や攻撃実行機能は含まず、後からCowrieやNginxなどのログソースを接続しやすい構成にしています。
