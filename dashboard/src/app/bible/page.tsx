"use client";

import useSWR from "swr";
import { fetcher } from "@/lib/fetcher";

type Q = { id: number; question: string; options: string[] };
type Next = { book: string; chapter: number; questions: Q[] };

export default function BiblePage() {
  const next = useSWR<Next>("/api/v1/bible/next", fetcher, { revalidateOnFocus: false });
  const key = next.data
    ? `/api/v1/bible/chapter/${encodeURIComponent(next.data.book)}/${next.data.chapter}`
    : null;
  const chap = useSWR<{ content: string }>(key, fetcher, { revalidateOnFocus: false });

  const loading = next.isLoading || (!!next.data && chap.isLoading);
  const book = next.data?.book ?? "";
  const chapter = next.data?.chapter ?? 0;
  const qs = next.data?.questions ?? [];
  const text = chap.data?.content ?? "";
  const err = next.error
    ? "Falha ao sortear capítulo"
    : chap.error
      ? "Este capítulo tem perguntas, mas o texto ainda não foi cadastrado."
      : "";

  return (
    <main className="min-h-screen bg-slate-950 p-6 text-white">
      <div className="mx-auto max-w-3xl">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold">Bible Unlock</h1>
            <p className="text-sm text-slate-400">Leia o capítulo indicado e responda sobre ele.</p>
          </div>
          <button
            onClick={() => next.mutate()}
            className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold hover:bg-indigo-500"
          >
            Sortear outro
          </button>
        </div>

        {loading && <p className="text-slate-400">Carregando…</p>}
        {err && <p className="mb-4 rounded-lg border border-amber-800 bg-amber-950 p-3 text-amber-300">{err}</p>}

        {!loading && book && (
          <>
            <div className="mb-4 rounded-2xl border border-slate-800 bg-slate-900 p-5">
              <h2 className="mb-3 text-lg font-semibold capitalize text-indigo-400">{book} {chapter}</h2>
              {text ? (
                <p className="whitespace-pre-line leading-relaxed text-slate-200">{text}</p>
              ) : (
                <p className="text-slate-500">Sem texto cadastrado para este capítulo.</p>
              )}
            </div>

            <h3 className="mb-3 text-lg font-semibold">Perguntas sobre este capítulo</h3>
            <div className="space-y-3">
              {qs.map((q, i) => (
                <div key={q.id} className="rounded-2xl border border-slate-800 bg-slate-900 p-4">
                  <p className="mb-2 font-medium">{i + 1}. {q.question}</p>
                  <ul className="space-y-1 text-sm text-slate-300">
                    {q.options.map((o, j) => (
                      <li key={j} className="rounded border border-slate-800 px-3 py-1">
                        {String.fromCharCode(65 + j)}) {o}
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
            <p className="mt-4 text-xs text-slate-500">
              A resposta e o desbloqueio acontecem no celular do filho (agente Android).
            </p>
          </>
        )}

        <footer className="mt-8 border-t border-slate-800 pt-4 text-xs leading-relaxed text-slate-500">
          Texto bíblico: <strong>Bíblia Livre</strong> (BLIVRE, 2018) © Diego Santos, Mario Sérgio e
          Marco Teles — Projeto Bíblia Livre / ebible.org. Licença{" "}
          <a className="underline hover:text-slate-300" href="https://creativecommons.org/licenses/by/3.0/br/" target="_blank" rel="noreferrer">
            CC BY 3.0 BR
          </a>
          . Texto sem notas de rodapé e títulos de seção.
        </footer>
      </div>
    </main>
  );
}
