.PHONY: setup up down logs psql token fmt

# 初回のみ: Go依存解決とフロントの依存インストール
setup:
	cd apps/api && go mod tidy
	cd apps/frontend && npm install && cp -n .env.local.example .env.local || true

# バックエンド一式 (postgres + keycloak + api) を起動
up:
	docker compose up --build -d
	@echo "keycloak: http://localhost:8081 (admin/admin)"
	@echo "api:      http://localhost:8080/healthz"
	@echo "次に: cd apps/frontend && npm run dev"

down:
	docker compose down

logs:
	docker compose logs -f api

psql:
	docker compose exec postgres psql -U app -d tasks

# 動作確認用: パスワードグラントでdemoユーザーのアクセストークンを取得
token:
	@curl -s -X POST http://localhost:8081/realms/platform-lab/protocol/openid-connect/token \
	  -d 'grant_type=password' -d 'client_id=frontend' \
	  -d 'client_secret=frontend-secret-dev-only' \
	  -d 'username=demo' -d 'password=demo' | python3 -c 'import sys,json;print(json.load(sys.stdin)["access_token"])'

fmt:
	cd apps/api && gofmt -w .
