"use client"

import { useCallback, useEffect, useState } from "react"
import { apiFetch } from "../../lib/auth"

interface PairingCodeResponse {
  code?: string
  pairing_code?: string
  expires_at?: string
  expires_in?: number
}

export default function PairPage() {
  const [code, setCode] = useState("")
  const [secondsLeft, setSecondsLeft] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState("")
  const [copied, setCopied] = useState(false)

  const generate = useCallback(async () => {
    setLoading(true)
    setError("")
    setCopied(false)
    try {
      const res = await apiFetch("/api/v1/auth/pairing-codes", { method: "POST" })
      if (!res.ok) throw new Error("HTTP " + res.status)
      const data: PairingCodeResponse = await res.json()
      const c = data.code || data.pairing_code || ""
      if (!c) throw new Error("resposta sem codigo")
      setCode(c)
      let secs = 900
      if (data.expires_at) {
        const diff = Math.floor((new Date(data.expires_at).getTime() - Date.now()) / 1000)
        if (diff > 0) secs = diff
      } else if (typeof data.expires_in === "number" && data.expires_in > 0) {
        secs = data.expires_in
      }
      setSecondsLeft(secs)
    } catch (e) {
      setError(e instanceof Error ? e.message : "falha ao gerar codigo")
      setCode("")
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (!code || secondsLeft <= 0) return
    const t = setInterval(() => setSecondsLeft((s) => (s > 0 ? s - 1 : 0)), 1000)
    return () => clearInterval(t)
  }, [code, secondsLeft])

  const mm = String(Math.floor(secondsLeft / 60)).padStart(2, "0")
  const ss = String(secondsLeft % 60).padStart(2, "0")
  const expired = code !== "" && secondsLeft <= 0

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-950 p-4">
      <div className="w-full max-w-md rounded-3xl border border-slate-800 bg-slate-900 p-8">
        <h1 className="text-xl font-bold text-white">Parear dispositivo</h1>
        <p className="mt-2 text-sm text-slate-400">
          No celular, abra o IonDomo e escolha Parear. Digite o codigo abaixo.
        </p>

        {!code && (
          <button
            onClick={generate}
            disabled={loading}
            className="mt-6 w-full rounded-xl bg-indigo-600 py-3 font-semibold text-white disabled:opacity-50"
          >
            {loading ? "Gerando..." : "Gerar codigo"}
          </button>
        )}

        {code && (
          <div className="mt-6">
            <div className="rounded-2xl border border-violet-500/30 bg-slate-800/60 py-6 text-center">
              <span className="font-mono text-4xl font-black tracking-[0.3em] text-white">
                {code}
              </span>
            </div>
            <p className={"mt-3 text-center text-sm " + (expired ? "text-red-400" : "text-slate-400")}>
              {expired ? "Codigo expirado" : "Expira em " + mm + ":" + ss}
            </p>
            <div className="mt-4 grid grid-cols-2 gap-2">
              <button
                onClick={() => {
                  navigator.clipboard.writeText(code).then(() => setCopied(true))
                }}
                disabled={expired}
                className="rounded-xl bg-slate-700 py-2 text-sm font-semibold text-white disabled:opacity-50"
              >
                {copied ? "Copiado!" : "Copiar"}
              </button>
              <button
                onClick={generate}
                disabled={loading}
                className="rounded-xl bg-indigo-600 py-2 text-sm font-semibold text-white disabled:opacity-50"
              >
                Novo codigo
              </button>
            </div>
          </div>
        )}

        {error && <p className="mt-4 text-sm text-red-400">{error}</p>}
      </div>
    </main>
  )
}
