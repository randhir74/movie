/**
 * Browser-side API client. Calls same-origin `/api/*`, which next.config.ts
 * rewrites to the Go backend, so the HttpOnly session cookie travels
 * automatically and no token is ever handled in JS.
 */

/**
 * Error thrown for any non-2xx response. `message` is the backend's `error` field;
 * `body` keeps the full response so callers can read extra fields
 * (e.g. `attempts_remaining`).
 */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
    readonly body: unknown = undefined,
  ) {
    super(message);
    this.name = "ApiError";
  }

  get isUnauthorized() {
    return this.status === 401;
  }

  /** Reads a numeric field from the error response body, if present. */
  numberField(fieldName: string): number | undefined {
    const value = this.bodyField(fieldName);
    return typeof value === "number" ? value : undefined;
  }

  private bodyField(fieldName: string): unknown {
    if (!this.body || typeof this.body !== "object" || !(fieldName in this.body)) return undefined;
    return (this.body as Record<string, unknown>)[fieldName];
  }
}

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export interface RequestOptions {
  method?: Method;
  body?: unknown;
  signal?: AbortSignal;
  headers?: HeadersInit;
}

/** Shared by the browser and server clients. Gin returns `{ "error": "..." }` on failure. */
export async function parseResponse<T>(response: Response): Promise<T> {
  const text = await response.text();
  const data: unknown = text ? JSON.parse(text) : undefined;

  if (!response.ok) {
    const message =
      data && typeof data === "object" && "error" in data && typeof data.error === "string"
        ? data.error
        : `Request failed with status ${response.status}`;
    throw new ApiError(response.status, message, data);
  }
  return data as T;
}

export function buildInit({ method = "GET", body, signal, headers }: RequestOptions): RequestInit {
  return {
    method,
    signal,
    headers: {
      Accept: "application/json",
      ...(body !== undefined && { "Content-Type": "application/json" }),
      ...headers,
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  };
}

/** `path` is relative to `/api`, e.g. `apiFetch("/me")`. */
export async function apiFetch<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const response = await fetch(`/api${path}`, {
    ...buildInit(options),
    credentials: "same-origin",
  });
  return parseResponse<T>(response);
}

/** Sends a multipart form (e.g. a photo upload) to `/api{path}` with POST. */
export async function apiUpload<T>(path: string, formData: FormData): Promise<T> {
  const response = await fetch(`/api${path}`, {
    method: "POST",
    body: formData,
    headers: { Accept: "application/json" },
    credentials: "same-origin",
  });
  return parseResponse<T>(response);
}
