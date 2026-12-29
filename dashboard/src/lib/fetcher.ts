import { apiFetch } from "@/lib/auth";

export async function fetcher(path: string) {
  const res = await apiFetch(path);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}
