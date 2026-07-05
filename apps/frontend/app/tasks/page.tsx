"use client";

import { useCallback, useEffect, useState } from "react";
import { useSession, signIn } from "next-auth/react";
import Link from "next/link";

type Task = {
  id: string;
  title: string;
  done: boolean;
  createdAt: string;
};

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export default function TasksPage() {
  const { data: session, status } = useSession();
  const [tasks, setTasks] = useState<Task[]>([]);
  const [title, setTitle] = useState("");
  const [error, setError] = useState<string | null>(null);

  const token = session?.accessToken;

  const api = useCallback(
    async (path: string, init?: RequestInit) => {
      const res = await fetch(`${API_URL}${path}`, {
        ...init,
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
          ...init?.headers,
        },
      });
      if (res.status === 401) {
        throw new Error("認証エラー: トークンが無効か期限切れです。再ログインしてください。");
      }
      if (!res.ok && res.status !== 204) {
        throw new Error(`APIエラー: ${res.status}`);
      }
      return res.status === 204 ? null : res.json();
    },
    [token]
  );

  const load = useCallback(async () => {
    try {
      setError(null);
      setTasks(await api("/api/tasks"));
    } catch (e) {
      setError(e instanceof Error ? e.message : "不明なエラー");
    }
  }, [api]);

  useEffect(() => {
    if (token) void load();
  }, [token, load]);

  if (status === "loading") return <main className="container"><p>読み込み中…</p></main>;

  if (status === "unauthenticated") {
    return (
      <main className="container">
        <p>このページにはログインが必要です。</p>
        <button className="btn primary" onClick={() => signIn("keycloak")}>
          Keycloakでログイン
        </button>
      </main>
    );
  }

  const createTask = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) return;
    try {
      await api("/api/tasks", { method: "POST", body: JSON.stringify({ title }) });
      setTitle("");
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "不明なエラー");
    }
  };

  const toggle = async (t: Task) => {
    try {
      await api(`/api/tasks/${t.id}`, { method: "PATCH", body: JSON.stringify({ done: !t.done }) });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "不明なエラー");
    }
  };

  const remove = async (t: Task) => {
    try {
      await api(`/api/tasks/${t.id}`, { method: "DELETE" });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : "不明なエラー");
    }
  };

  return (
    <main className="container">
      <header className="header">
        <Link href="/" className="logo">platform-lab</Link>
        <span>{session?.user?.email}</span>
      </header>

      <h1>タスク一覧</h1>

      <form className="row" onSubmit={createTask}>
        <input
          className="input"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="新しいタスクを入力"
        />
        <button className="btn primary" type="submit">追加</button>
      </form>

      {error && <p className="error">{error}</p>}

      {tasks.length === 0 && !error && (
        <p className="lead">タスクはまだありません。最初のタスクを追加しましょう。</p>
      )}

      <ul className="tasks">
        {tasks.map((t) => (
          <li key={t.id} className={t.done ? "task done" : "task"}>
            <label>
              <input type="checkbox" checked={t.done} onChange={() => toggle(t)} />
              <span>{t.title}</span>
            </label>
            <button className="btn small" onClick={() => remove(t)}>削除</button>
          </li>
        ))}
      </ul>
    </main>
  );
}
