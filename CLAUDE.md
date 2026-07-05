# CLAUDE.md — gcp-platform-lab プロジェクトガイド

このファイルは、本プロジェクトを支援するClaude（Claude Code含む）への引き継ぎ文書。
コードを触る前に必ず全体を読むこと。

## このプロジェクトは何か（最重要・忘れないこと）

単なるタスク管理アプリでは**ない**。オーナーの目的は2層ある:

1. **学習**: GCP / Kubernetes / IaC(Terraform) / GitHub / CI/CD / フロントエンド / バックエンド(Go) / ネットワーク / 認証(Keycloak) を、1つの本番相当プロダクトを育てる過程で網羅的に習得する
2. **商品化**: 完成物を「日本語 × GCP特化 × 実務シナリオ型」の学習教材・研修パッケージとして販売する
   - 段階: ①テンプレ+教材の買い切り販売(Zenn/Gumroad) → ②採点付きWeb版サブスク → ③法人研修(助成金対象を狙う)
   - 競合はKodeKloud等。差別化は日本語・GCP特化・「単発ラボでなく1つのプロダクトを運用する物語」
   - 常設ラボは持たない。受講者自身のGCP無料枠+ローカルkindで動く設計にし運営コストを月数千円以内に抑える

### この目的から導かれる行動原則

- **効率より学習効果を優先**することがある。例: CORSをあえてライブラリなしで自作している（プリフライトを理解させるため）。「もっと良いライブラリがある」だけの理由でこうした箇所を置き換えないこと
- **コードコメントは教材の一部**。`■ 学習ポイント` と `【演習】` のコメント規約を維持し、重要な設計判断には必ず「なぜ」を日本語で書く
- **docs/ は将来の教材原稿**。実装を進めたら対応する章を docs/ に書き溜める（設問候補・演習課題込み）
- **意図的な「壊しどころ」を育てる**。演習課題は scenarios/ に障害注入パッチとして蓄積する構想
- オーナーへの説明は日本語。学習者でもあるので、変更時は「何を・なぜ」を教える調子で

## 現在地とロードマップ

- **Phase 1（完了・ただし実機未検証）**: ローカルで Next.js + Keycloak + Go API + PostgreSQL が連携
  - ⚠️ 生成環境にGoが無かったためコンパイル未検証。オーナーから初回起動エラーの報告があり得る。真摯に即修正すること
- **Phase 1.5（演習）**: sqlc導入 / refresh_token更新 / audクレーム検証の堅牢化 / adminロールAPI
- **Phase 2（次）**: Terraform（infra/modules: vpc, gke, iam, registry + envs/dev）、GKE Autopilot、Kustomize（k8s/base + overlays）、ローカルkind
- **Phase 3**: GitHub Actions（ci.yml / cd.yml / terraform.yml）、Workload Identity Federationでキーレス認証、監視、発展でArgo CD
- **Phase 4**: docs/教材化、scenarios/作成、商品化

## アーキテクチャと主要な設計判断（変更時は理由をオーナーに説明）

- **モノレポ**: apps/(api, frontend), infra/, k8s/, docs/, scenarios/, .github/
- **Go API**: chi + pgx直書き（sqlc化は意図的に演習として残している）+ golang-migrate（embed、起動時自動適用）
  - 構成: cmd/api/main.go + internal/{config, auth, handler, repository}。service層は現状薄いので省略中
  - `//go:embed all:migrations` の制約で migrations/ は internal/repository/ 配下にある。動かすな
- **認証**: Keycloak realm定義を keycloak/realm-export.json でコード管理（--import-realm で自動投入）
  - realm: platform-lab / client: frontend (secret: frontend-secret-dev-only) / demoユーザー: demo/demo / ロール: user, admin
  - **本リポジトリ最大のハマりどころ**: ローカルではトークンの iss (http://localhost:8081/realms/platform-lab) とAPIコンテナからの到達URL (http://keycloak:8080/...) が異なる。go-oidcの `InsecureIssuerURLContext` で期待issuerを上書きして解決している（internal/auth/middleware.go参照）。本番では一致するので不要になる。これは教材の売りポイントなので解説コメントを消さないこと
  - アクセストークンのaud検証は現在スキップ（SkipClientIDCheck）。堅牢化は意図的に演習として残している
- **フロント**: Next.js 14 App Router + next-auth v4 (Keycloakプロバイダ)。access_tokenをjwt/sessionコールバックで引き回しGo APIへBearer付与
- **開発トポロジ**: docker-composeは postgres + keycloak + api の3つ。**frontendはホストで npm run dev**（コンテナ化するとnext-authサーバー側がlocalhost:8081のKeycloakに届かない問題を避けるため。Phase 2でK8s化する際に正面から扱う）
- **Keycloakは開発では内蔵H2 DB**（Postgres外部化はPhase 2の演習）
- **コンテナ**: マルチステージビルド + distroless/static + nonroot（教材ポイント）
- **コスト方針**: 日常開発はローカル¥0。GCPは検証時のみ terraform apply → destroy。GKEはクラスタ1つ分の管理費クレジット前提

## 規約・運用

- コミットやPRの粒度は「教材の1トピック」を意識（後でdocsの章立てに対応させる）
- 秘密情報: dev用シークレットは平文でコミットしてよい（frontend-secret-dev-only等）が、本番用は絶対に含めない。Phase 2以降はSecret Manager / External Secretsを教材トピックにする
- Makefileが操作の入口（setup / up / down / logs / psql / token / fmt）。新しい定型操作はMakefileに追加する
- 技術選定を変える提案は歓迎だが、「学習価値」「教材としての説明しやすさ」「コスト」の3軸で評価してから提案すること

## 次にやるべきこと（優先順）

1. オーナーの実機で Phase 1 が動くことの確認・デバッグ
2. docs/01 の理解度チェックをオーナーと一緒に消化（教材品質の実地検証を兼ねる）
3. Phase 2 の Terraform 設計: state管理(GCSバックエンド)、modules分割、apply/destroyの運用手順から着手
