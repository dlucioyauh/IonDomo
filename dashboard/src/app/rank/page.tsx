"use client";

import { useEffect, useState } from "react";
import { apiFetch } from "@/lib/auth";

type Attr = { key: string; label: string; xp: number; level: number };
type Entry = { user_id: string; score: number; title: string | null };

export default function RankPage() {
  const [attrs, setAttrs] = useState<Attr[]>([]);
  const [board, setBoard] = useState<Entry[]>([]);
  const [err, setErr] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    (async () => {
      try {
        const [meRes, lbRes] = await Promise.all([
          apiFetch("/api/v1/forge/me"),
          apiFetch("/api/v1/forge/leaderboard"),
        ]);
        if (meRes.ok) {
          const d = await meRes.json();
          setAttrs(d.attributes ?? []);
        }
        if (lbRes.ok) {
          const d = await lbRes.json();
          setBoard(d.leaderboard ?? d.entries ?? d.items ?? []);
        }
        if (!meRes.ok && !lbRes.ok) setErr("Falha ao carregar IonForge");
      } catch {
        setErr("Erro de rede ao carregar IonForge");
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 p-6 text-white">
      <div className="mx-auto max-w-4xl">
        <h1 className="mb-1 text-2xl font-bold">IonForge</h1>
        <p className="mb-6 text-sm text-slate-400">
          Seus atributos evoluem conforme suas ações reais.
        </p>

        {loading && <p className="text-slate-400">Carregando…</p>}
        {err && <p className="mb-4 rounded-lg border border-red-800 bg-red-950 p-3 text-red-300">{err}</p>}

        {!loading && (
          <>
            <h2 className="mb-3 text-lg font-semibold">Meus atributos</h2>
            {attrs.length === 0 ? (
              <p className="mb-8 rounded-lg border border-slate-800 bg-slate-900 p-4 text-slate-400">
                Nenhum atributo ainda. Complete ações (ex.: leitura bíblica) para forjar o primeiro.
              </p>
            ) : (
              <div className="mb-8 grid gap-3 sm:grid-cols-2">
                {attrs.map((a) => (
                  <div key={a.key} className="rounded-2xl border border-slate-800 bg-slate-900 p-4">
                    <div className="mb-1 flex items-baseline justify-between">
                      <span className="font-semibold">{a.label}</span>
                      <span className="text-xs text-indigo-400">nível {a.level}</span>
                    </div>
                    <div className="mb-2 h-2 w-full rounded bg-slate-800">
                      <div
                        className="h-2 rounded bg-indigo-600"
                        style={{ width: `${Math.min(100, a.xp % 100)}%` }}
                      />
                    </div>
                    <span className="text-xs text-slate-400">{a.xp} XP</span>
                  </div>
                ))}
              </div>
            )}

            <h2 className="mb-3 text-lg font-semibold">Ranking</h2>
            {board.length === 0 ? (
              <p className="rounded-lg border border-slate-800 bg-slate-900 p-4 text-slate-400">
                Ranking vazio — a view materializada precisa ser atualizada após novas pontuações.
              </p>
            ) : (
              <div className="overflow-hidden rounded-2xl border border-slate-800">
                <table className="w-full text-sm">
                  <thead className="bg-slate-900 text-slate-400">
                    <tr>
                      <th className="p-3 text-left">#</th>
                      <th className="p-3 text-left">Título</th>
                      <th className="p-3 text-right">Pontos</th>
                    </tr>
                  </thead>
                  <tbody>
                    {board.map((e, i) => (
                      <tr key={e.user_id} className="border-t border-slate-800 bg-slate-900/50">
                        <td className="p-3">{i + 1}</td>
                        <td className="p-3">{e.title || "Sem título"}</td>
                        <td className="p-3 text-right font-semibold text-indigo-400">{e.score}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )}
      </div>
    </main>
  );
}
