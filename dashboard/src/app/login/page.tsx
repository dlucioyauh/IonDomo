"use client";

import { FormEvent, useState } from "react";
import { login } from "../../lib/auth";

export default function LoginPage() {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    try {
      await login(email, password);
      window.location.href = "/";
    } catch {
      setError("Email ou senha inválidos");
    }
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-slate-950">
      <form onSubmit={onSubmit} className="w-80 rounded-2xl border border-slate-800 bg-slate-900 p-6">
        <h1 className="mb-4 text-xl font-bold text-white">IonDomo</h1>
        <input
          type="email"
          placeholder="Email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          className="mb-3 w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-white"
          required
        />
        <input
          type="password"
          placeholder="Senha"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          className="mb-3 w-full rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-white"
          required
        />
        {error && <p className="mb-2 text-sm text-red-400">{error}</p>}
        <button type="submit" className="w-full rounded-lg bg-indigo-600 py-2 font-semibold text-white">
          Entrar
        </button>
      </form>
    </main>
  );
}
