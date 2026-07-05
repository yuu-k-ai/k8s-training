// Package auth はKeycloakが発行したJWT (アクセストークン) の検証を行う。
//
// ■ 学習ポイント: なぜ issuer と internal URL を分けるのか
// ローカル開発ではブラウザは http://localhost:8081 でKeycloakにアクセスするため、
// トークンの iss クレームは localhost:8081 になる。一方、APIコンテナからは
// Docker内部DNSの http://keycloak:8080 でしか到達できない。
// go-oidc は通常「ディスカバリ先URL == iss」を強制するため、
// oidc.InsecureIssuerURLContext で期待issuerを明示的に上書きしている。
// 本番 (GKE + 独自ドメイン) では両者は一致するため、この分離は不要になる。
package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

type contextKey string

const userIDKey contextKey = "userID"

type Verifier struct {
	verifier *oidc.IDTokenVerifier
}

// NewVerifier はOIDCディスカバリを行いJWKS検証器を初期化する。
// issuer:      トークンのissクレームとして期待する値
// internalURL: ディスカバリ/JWKSの実際の取得先
func NewVerifier(ctx context.Context, issuer, internalURL string) (*Verifier, error) {
	if internalURL != issuer {
		ctx = oidc.InsecureIssuerURLContext(ctx, issuer)
	}
	provider, err := oidc.NewProvider(ctx, internalURL)
	if err != nil {
		return nil, err
	}
	v := provider.Verifier(&oidc.Config{
		// アクセストークンの aud はKeycloakのデフォルトで "account" になるため
		// ここではクライアントIDチェックをスキップしている。
		// 【演習】Keycloakのクライアントスコープで aud を付与し、このスキップを外して堅牢化せよ。
		SkipClientIDCheck: true,
	})
	return &Verifier{verifier: v}, nil
}

// Middleware は Authorization: Bearer <token> を検証し、
// 成功時は sub クレーム (ユーザーID) をcontextに詰めて次のハンドラへ渡す。
func (v *Verifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		if !strings.HasPrefix(authz, "Bearer ") {
			http.Error(w, `{"error":"missing bearer token"}`, http.StatusUnauthorized)
			return
		}
		raw := strings.TrimPrefix(authz, "Bearer ")

		token, err := v.verifier.Verify(r.Context(), raw)
		if err != nil {
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}

		var claims struct {
			Sub string `json:"sub"`
		}
		if err := token.Claims(&claims); err != nil || claims.Sub == "" {
			http.Error(w, `{"error":"invalid claims"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, claims.Sub)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserID はミドルウェアが格納したユーザーID (Keycloakのsub) を取り出す。
func UserID(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey).(string)
	return id
}
