import { API_BASE } from './config';

export class ApiError extends Error {
  constructor(public status: number, message: string,
    /** Per-field validation messages from a 422 response, keyed by JSON field name. */
    public fields: Record<string, string> = {},) {
    super(message);
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: { Accept: 'application/json', 'Content-Type': 'application/json', ...init.headers },
  });
  if (!res.ok) {
    // The server sends {error: "..."} or, for 422, {errors: {field: "..."}}.
    const body = (await res.json().catch(() => ({}))) as { error?: string; errors?: Record<string, string> };
    throw new ApiError(res.status, body.error ?? `${res.status} ${res.statusText}`, body.errors);
  }
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}

export const http = {
  get: <T>(path: string, signal?: AbortSignal) => request<T>(path, { signal }),
  post: <T>(path: string, body: unknown) => request<T>(path, { method: 'POST', body: JSON.stringify(body) }),
  put: <T>(path: string, body: unknown) => request<T>(path, { method: 'PUT', body: JSON.stringify(body) }),
  del: <T>(path: string) => request<T>(path, { method: 'DELETE' }),
};
