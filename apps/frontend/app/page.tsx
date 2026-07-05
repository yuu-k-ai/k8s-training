"use client";

import { useSession, signIn, signOut } from "next-auth/react";
import Link from "next/link";

export default function Home() {
  const { data: session, status } = useSession();

  return (
    <main className="container">
      <header className="header">
        <span className="logo">platform-lab</span>
        <span className="phase">Phase 1 / local</span>
      </header>

      <h1>Tasks</h1>
      <p className="lead">
        Next.js + Keycloak (OIDC) + Go API + PostgreSQL のリファレンス実装。
        ログインするとアクセストークンが発行され、Go APIの認証付きエンドポイントを呼び出せます。
      </p>

      {status === "loading" && <p>読み込み中…</p>}

      {status === "unauthenticated" && (
        <button className="btn primary" onClick={() => signIn("keycloak")}>
          Keycloakでログイン
        </button>
      )}

      {status === "authenticated" && (
        <div className="card">
          <p>
            ログイン中: <strong>{session.user?.email ?? session.user?.name}</strong>
          </p>
          <div className="row">
            <Link className="btn primary" href="/tasks">
              タスク一覧へ
            </Link>
            <button className="btn" onClick={() => signOut()}>
              ログアウト
            </button>
          </div>
        </div>
      )}

      <footer className="footer">
        demoユーザー: <code>demo / demo</code>（keycloak/realm-export.json で定義）
      </footer>
    </main>
  );
}
