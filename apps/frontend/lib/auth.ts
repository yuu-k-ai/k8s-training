import type { NextAuthOptions } from "next-auth";
import KeycloakProvider from "next-auth/providers/keycloak";

// ■ 学習ポイント: OIDC Authorization Code Flow の登場人物
//   1. ユーザーが「ログイン」→ next-authがKeycloakの認可エンドポイントへリダイレクト
//   2. Keycloakでログイン成功 → 認可コード付きでコールバックへ戻る
//   3. next-authサーバー側が認可コード + client_secret でトークンエンドポイントと交換
//   4. access_token をJWTセッションに保存し、Go API呼び出し時に Bearer として付与
//
// 【演習】access_tokenの有効期限切れ時に refresh_token で更新する処理を実装せよ
// （ヒント: jwtコールバックで token.expiresAt を見て refresh する）

export const authOptions: NextAuthOptions = {
  providers: [
    KeycloakProvider({
      clientId: process.env.KEYCLOAK_CLIENT_ID!,
      clientSecret: process.env.KEYCLOAK_CLIENT_SECRET!,
      issuer: process.env.KEYCLOAK_ISSUER,
    }),
  ],
  callbacks: {
    async jwt({ token, account }) {
      // 初回ログイン時のみ account が渡ってくる
      if (account) {
        token.accessToken = account.access_token;
        token.expiresAt = account.expires_at;
      }
      return token;
    },
    async session({ session, token }) {
      session.accessToken = token.accessToken as string | undefined;
      return session;
    },
  },
};

// Session型にaccessTokenを追加する型拡張
declare module "next-auth" {
  interface Session {
    accessToken?: string;
  }
}
