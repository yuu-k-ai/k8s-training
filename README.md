# gcp-platform-lab

GCP / Kubernetes / IaC / CI/CD / 認証 (Keycloak) を1つのプロダクトを育てながら網羅的に学ぶためのリファレンス実装。
題材は小規模チーム向けタスク管理アプリ。

```
[Browser] ──▶ Next.js (localhost:3000, ホストで起動)
   │  ① OIDCログイン (Authorization Code Flow)
   ▼
Keycloak (localhost:8081, Docker)
   │  ② access_token 発行
   ▼
[Browser] ── Bearer token ──▶ Go API (localhost:8080, Docker)
                                 │ ③ JWT検証 (JWKS)   │ ④ CRUD
                                 ▼                    ▼
                              Keycloak            PostgreSQL (Docker)
```

## 必要なもの

- Docker / Docker Compose
- Go 1.23+
- Node.js 20+

## クイックスタート

```bash
# 1. 依存解決 (.env.localも自動生成される)
make setup

# 2. バックエンド一式を起動 (postgres + keycloak + api)
make up

# 3. フロントエンドをホストで起動
cd apps/frontend && npm run dev
```

http://localhost:3000 を開き「Keycloakでログイン」→ `demo / demo` でログイン → タスクのCRUDができれば成功。

フロントを使わずAPIだけ確認する場合:

```bash
TOKEN=$(make -s token)
curl -s http://localhost:8080/api/tasks -H "Authorization: Bearer $TOKEN"
curl -s -X POST http://localhost:8080/api/tasks \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"title":"最初のタスク"}'
```

## ディレクトリ構成

```
apps/api/        Go API (chi + pgx + go-oidc)。3層構成 handler / (service) / repository
apps/frontend/   Next.js App Router + next-auth (Keycloakプロバイダ)
keycloak/        realm定義 (起動時に自動インポート、認証設定もコード管理)
docs/            解説ドキュメント = 教材の原稿
infra/           (Phase 2) Terraform: VPC / GKE Autopilot / Artifact Registry
k8s/             (Phase 2) Kustomize マニフェスト
.github/         (Phase 3) GitHub Actions CI/CD
```

## なぜこの構成なのか（学習ポイントの所在）

| 技術 | どこで学ぶか |
|---|---|
| 認証 (Keycloak/OIDC) | `lib/auth.ts` のフロー解説、`internal/auth/middleware.go` のJWT検証 |
| バックエンド | Go 3層構成、pgx、embedマイグレーション、graceful shutdown |
| フロントエンド | App Router、セッション管理、トークン付きfetch |
| ネットワーク | CORS自作実装 → Phase 2でVPC/Service/Gateway APIへ発展 |
| コンテナ | マルチステージビルド + distroless (`apps/api/Dockerfile`) |
| IaC / K8s / CI/CD | Phase 2〜3で追加 (`docs/roadmap` 参照) |

## よくあるハマりどころ

**ログイン後に401になる**
APIコンテナはトークンの `iss` (localhost:8081) と内部到達URL (keycloak:8080) が異なる。
`internal/auth/middleware.go` の `InsecureIssuerURLContext` の解説コメントを読むこと。
本リポジトリ最大の学習ポイントの1つ。

**`make up` でapiがビルドできない**
先に `make setup` (go mod tidy) を実行して `go.sum` を生成する必要がある。

**Keycloakのrealmが反映されない**
realm-export.json は初回インポートのみ。変更した場合は
`docker compose down -v` でKeycloakのデータを消してから再起動する。

## ロードマップ

- **Phase 1 (今ここ)**: ローカルで全コンポーネント連携
- **Phase 1.5 (演習)**: sqlc導入 / refresh_token対応 / audクレーム検証の堅牢化
- **Phase 2**: Terraformでdev環境 (VPC + GKE Autopilot)、Kustomizeでデプロイ、kindでローカルK8s
- **Phase 3**: GitHub Actions CI/CD (Workload Identity Federation)、監視、Argo CD
- **Phase 4**: docs/を教材化、scenarios/ (障害注入課題) を作成して商品化

## コスト方針

日常開発はローカル完結 (¥0)。GCPは検証時のみ `terraform apply` → 終了後 `destroy`。
