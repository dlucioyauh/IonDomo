"use client";

import { useEffect, useState } from "react";
import { apiFetch } from "@/lib/auth";

type Q = { id: number; question: string; options: string[] };

export default function BiblePage() {
  const [book, setBook] = useState("");
  const [chapter, setChapter] = useState(0);
  const [text, setText] = useState("");
  const [qs, setQs] = useState<Q[]>([]);
  const [err, setErr] = useState("");
  const [loading, setLoading] = useState(true);

  async function loadNext() {
    setLoading(true);
    setErr("");
    setText("");
    setQs([]);
    try {
      const r = await apiFetch("/api/v1/bible/next");
      if (!r.ok) {
        setErr("Falha ao sortear capítulo");
        return;
      }
      const d = await r.json();
      setBook(d.book);
      setChapter(d.chapter);
      setQs(d.questions ?? []);
      const c = await apiFetch(`/api/v1/bible/chapter/${encodeURIComponent(d.book)}/${d.chapter}`);
      if (c.ok) {
        const cd = await c.json();
        setText(cd.content ?? "");
      } else {
        setErr("Este capítulo tem perguntas, mas o texto ainda não foi cadastrado.");
      }
    } catch {
      setErr("Erro de rede");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadNext();
  }, []);

  return (
    <main className="min-h-screen bg-slate-950 p-6 text-white">
      <div className="mx-auto max-w-3xl">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold">Bible Unlock</h1>
            <p className="text-sm text-slate-400">Leia o capítulo indicado e responda sobre ele.</p>
          </div>
          <button
            onClick={loadNext}
            className="rounded-lg bg-indigo-600 px-4 py-2 text-sm font-semibold hover:bg-indigo-500"
          >
            Sortear outro
          </button>
        </div>

        {loading && <p className="text-slate-400">Carregando…</p>}
        {err && (
          <p className="mb-4 rounded-lg border border-amber-800 bg-amber-950 p-3 text-amber-300">{err}</p>
        )}

        {!loading && book && (
          <>
            <div className="mb-4 rounded-2xl border border-slate-800 bg-slate-900 p-5">
              <h2 className="mb-3 text-lg font-semibold capitalize text-indigo-400">
                {book} {chapter}
              </h2>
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
                  <p className="mb-2 font-medium">
                    {i + 1}. {q.question}
                  </p>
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
          <a
            className="underline hover:text-slate-300"
            href="https://creativecommons.org/licenses/by/3.0/br/"
            target="_blank"
            rel="noreferrer"
          >
            CC BY 3.0 BR
          </a>
          . Texto sem notas de rodapé e títulos de seção.
        </footer>
      </div>
    </main>
  );
}
