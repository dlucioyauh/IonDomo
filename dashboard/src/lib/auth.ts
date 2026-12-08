const API = process.env.NEXT_PUBLIC_API_URL || ""

function apiBase(): string {
  if (!API) throw new Error("NEXT_PUBLIC_API_URL nao configurada")
  return API
}

let accessToken: string | null = null

export async function login(email: string, password: string): Promise<void> {
  const res = await fetch(`${apiBase()}/api/v1/auth/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({ email, password }),
  })
  if (!res.ok) throw new Error("Credenciais inválidas")
  const data = await res.json()
  accessToken = data.access_token
}

export async function refresh(): Promise<boolean> {
  const res = await fetch(`${apiBase()}/api/v1/auth/refresh`, {
    method: "POST",
    credentials: "include",
  })
  if (!res.ok) return false
  const data = await res.json()
  accessToken = data.access_token
  return true
}

export async function apiFetch(path: string, opts: RequestInit = {}): Promise<Response> {
  if (!accessToken) await refresh()
  const doFetch = () =>
    fetch(`${apiBase()}${path}`, {
      ...opts,
      headers: { ...(opts.headers ?? {}), Authorization: `Bearer ${accessToken}` },
    })
  let res = await doFetch()
  if (res.status === 401 && (await refresh())) res = await doFetch()
  if (res.status === 401 && typeof window !== "undefined") window.location.href = "/login"
  return res
}
