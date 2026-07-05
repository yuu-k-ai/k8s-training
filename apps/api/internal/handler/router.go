package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"gcp-platform-lab/api/internal/auth"
	"gcp-platform-lab/api/internal/repository"
)

func NewRouter(repo *repository.TaskRepository, verifier *auth.Verifier, corsOrigin string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware(corsOrigin))

	// ヘルスチェック: K8sのliveness/readinessプローブで使う (Phase 2)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	th := &TaskHandler{Repo: repo}

	r.Route("/api", func(api chi.Router) {
		api.Use(verifier.Middleware) // ここから下は要認証
		api.Get("/tasks", th.List)
		api.Post("/tasks", th.Create)
		api.Patch("/tasks/{id}", th.Update)
		api.Delete("/tasks/{id}", th.Delete)
	})

	return r
}

// corsMiddleware は開発用の最小CORS実装。
// 【学習ポイント】プリフライト(OPTIONS)の仕組みを理解するため、あえてライブラリを使わず自作している。
func corsMiddleware(origin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
