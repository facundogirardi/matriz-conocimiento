const TOKEN_KEY = "matriz-clave";
export const getToken = () => sessionStorage.getItem(TOKEN_KEY) ?? "";
export const setToken = (t: string) => sessionStorage.setItem(TOKEN_KEY, t);

async function request<T>(method: string, url: string, body?: BodyInit, contentType = "application/json"): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": contentType };
  if (method !== "GET") {
    headers["X-Matriz"] = "1";
    if (getToken()) headers["X-Edit-Token"] = getToken();
  }
  const res = await fetch(url, { method, body, headers });
  if (res.status === 204) return undefined as T;
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((data as { error?: string }).error ?? `Error ${res.status}`);
  return data as T;
}

export const api = {
  get: <T>(url: string) => request<T>("GET", url),
  post: <T>(url: string, body: unknown) => request<T>("POST", url, JSON.stringify(body)),
  put: <T>(url: string, body: unknown) => request<T>("PUT", url, JSON.stringify(body)),
  del: (url: string) => request<void>("DELETE", url),
  postText: <T>(url: string, text: string) => request<T>("POST", url, text, "text/csv"),
};

export const fmtDay = (d: string) => (d ? d.split("-").reverse().join("/") : "—");
