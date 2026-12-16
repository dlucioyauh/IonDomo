"use client";
import React from "react";

type State = { error: Error | null };
export default class ErrorBoundary extends React.Component<{ children: React.ReactNode }, State> {
  state: State = { error: null };
  static getDerivedStateFromError(error: Error): State { return { error }; }
  async report() {
    const e = this.state.error;
    await fetch(`${process.env.NEXT_PUBLIC_API_URL || ""}/api/v1/report`, {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ message: e?.message || "erro", stack: e?.stack || "", url: typeof location !== "undefined" ? location.href : "" }),
    }).catch(() => {});
  }
  render() {
    if (this.state.error) {
      return (
        <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col items-center justify-center gap-4 p-8">
          <h1 className="text-xl font-semibold">Algo deu errado</h1>
          <p className="text-sm text-slate-400">{this.state.error.message}</p>
          <button onClick={() => this.report()} className="px-4 py-2 rounded bg-violet-600 hover:bg-violet-500">Reportar erro</button>
          <button onClick={() => this.setState({ error: null })} className="px-4 py-2 rounded bg-slate-700">Tentar de novo</button>
        </div>
      );
    }
    return this.props.children;
  }
}
