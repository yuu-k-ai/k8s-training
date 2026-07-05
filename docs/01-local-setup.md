# 第1章: ローカル環境で認証付きマイクロサービスを動かす

> このドキュメントは将来の教材の原稿を兼ねる。実装した本人の言葉で「なぜそうしたか」を書き溜めていくこと。

## この章のゴール

- OIDC Authorization Code Flow を「絵に描いて説明できる」状態になる
- JWTの検証がどこで・何を根拠に行われるかを説明できる
- docker-composeでマルチサービス構成を再現可能な形でコード化できる

## 手を動かす順序

1. `make setup && make up` で起動し、まず全体を動かす
2. http://localhost:8081 のKeycloak管理画面 (admin/admin) で realm `platform-lab` を観察する
   - Clients → frontend の redirect URI / secret を確認
   - Users → demo の realm role を確認
3. ブラウザのDevToolsでログインフローのリダイレクトを追う
   - `/protocol/openid-connect/auth` → ログイン → `code=` 付きコールバック
4. `make token` でトークンを取り、https://jwt.io でデコードして `iss` `sub` `exp` `realm_access` を読む
5. `internal/auth/middleware.go` を読み、検証の流れをコードで確認する

## 理解度チェック（教材の設問候補）

- Q1. client_secret はなぜブラウザに渡してはいけないか？本構成ではどこに保存されているか？
- Q2. Go APIはKeycloakに毎リクエスト問い合わせているか？（ヒント: JWKSと署名検証）
- Q3. `iss` 検証を無効化するとどんな攻撃が可能になるか？
- Q4. アクセストークンの有効期限が切れたら何が起きるか？どう改善すべきか？

## 演習課題（scenarios/ に移植予定）

- 課題A: realm-export.json の redirect URI を壊す → ログインできない原因を特定して直す
- 課題B: admin ロールを持つユーザーだけが全員のタスクを見られる `GET /api/admin/tasks` を実装する
  （ヒント: `realm_access.roles` クレームの検証をミドルウェアに追加）
- 課題C: pgxの手書きSQLをsqlcに置き換える
