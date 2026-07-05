# CI/CD (Phase 3で実装)

ここに以下のワークフローを追加していく:

- `ci.yml`       — PR時: go vet / test / next build
- `cd.yml`       — main push時: イメージビルド → Artifact Registry push → GKEデプロイ
                    (Workload Identity Federationでキーレス認証)
- `terraform.yml` — infra/ 変更時: plan をPRコメント、mergeで apply
