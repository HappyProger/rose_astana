import type { ApiErrorBody, ApiErrorCode, Envelope, PaginationMeta } from "./types";

/**
 * A failed API call, carrying the machine-readable code and any per-field
 * messages so a form can highlight the exact inputs that were rejected.
 */
export class ApiError extends Error {
  readonly code: ApiErrorCode;
  readonly status: number;
  readonly fields?: Record<string, string>;
  readonly requestId?: string;

  constructor(status: number, body: ApiErrorBody) {
    super(body.message);
    this.name = "ApiError";
    this.status = status;
    this.code = body.code;
    this.fields = body.fields;
    this.requestId = body.request_id;
  }

  /** True when the failure is worth retrying rather than reporting. */
  get isTransient(): boolean {
    return this.status >= 500 || this.code === "rate_limited";
  }
}

/**
 * Resolves the API base URL.
 *
 * On the server the internal address is preferred, so a server component
 * reaches the API over the container network instead of going back out
 * through the public hostname. In the browser only the public URL exists —
 * Next inlines NEXT_PUBLIC_* at build time, which is why it cannot be
 * configured at runtime.
 */
function baseUrl(): string {
  if (typeof window === "undefined") {
    return (
      process.env.API_INTERNAL_URL ||
      process.env.NEXT_PUBLIC_API_URL ||
      "http://localhost:8080/api/v1"
    );
  }
  return process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";
}

export interface RequestOptions extends Omit<RequestInit, "body"> {
  /** Query parameters; null and undefined entries are dropped. */
  query?: Record<string, string | number | boolean | null | undefined>;
  /** JSON request body. */
  body?: unknown;
  /** Bearer token for authenticated calls. */
  token?: string | null;
  /** Language for localised content. */
  locale?: string;
}

export interface ApiResult<T> {
  data: T;
  meta?: PaginationMeta;
}

/**
 * Performs one API call and unwraps the response envelope.
 *
 * Every non-2xx response becomes an ApiError, so callers never have to check
 * `response.ok` and can rely on TanStack Query's error handling.
 */
export async function apiRequest<T>(
  path: string,
  options: RequestOptions = {},
): Promise<ApiResult<T>> {
  const { query, body, token, locale, headers, ...init } = options;

  const url = new URL(
    `${baseUrl().replace(/\/$/, "")}/${path.replace(/^\//, "")}`,
  );

  if (query) {
    for (const [key, value] of Object.entries(query)) {
      if (value !== null && value !== undefined && value !== "") {
        url.searchParams.set(key, String(value));
      }
    }
  }
  if (locale) {
    url.searchParams.set("lang", locale);
  }

  const requestHeaders = new Headers(headers);
  requestHeaders.set("Accept", "application/json");
  if (body !== undefined) {
    requestHeaders.set("Content-Type", "application/json");
  }
  if (token) {
    requestHeaders.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(url, {
    ...init,
    headers: requestHeaders,
    body: body === undefined ? undefined : JSON.stringify(body),
    // The cart and refresh cookies are httpOnly, so they only travel when
    // credentials are included.
    credentials: "include",
  });

  // 204 has no body to parse; returning undefined as T is correct for the
  // delete and logout endpoints that use it.
  if (response.status === 204) {
    return { data: undefined as T };
  }

  const text = await response.text();

  let parsed: unknown;
  try {
    parsed = text ? JSON.parse(text) : null;
  } catch {
    // A non-JSON body means something other than the API answered — a proxy
    // error page, or a gateway timeout.
    throw new ApiError(response.status, {
      code: response.status >= 500 ? "internal_error" : "not_found",
      message: `Unexpected response from the server (${response.status})`,
    });
  }

  if (!response.ok) {
    const errorBody = (parsed as { error?: ApiErrorBody } | null)?.error;
    throw new ApiError(
      response.status,
      errorBody ?? {
        code: "internal_error",
        message: `Request failed with status ${response.status}`,
      },
    );
  }

  const envelope = parsed as Envelope<T>;
  return { data: envelope.data, meta: envelope.meta };
}

/** Convenience wrapper for the common case where only the payload matters. */
export async function apiGet<T>(path: string, options?: RequestOptions): Promise<T> {
  const { data } = await apiRequest<T>(path, { ...options, method: "GET" });
  return data;
}

export async function apiPost<T>(path: string, options?: RequestOptions): Promise<T> {
  const { data } = await apiRequest<T>(path, { ...options, method: "POST" });
  return data;
}

export async function apiPut<T>(path: string, options?: RequestOptions): Promise<T> {
  const { data } = await apiRequest<T>(path, { ...options, method: "PUT" });
  return data;
}

export async function apiPatch<T>(path: string, options?: RequestOptions): Promise<T> {
  const { data } = await apiRequest<T>(path, { ...options, method: "PATCH" });
  return data;
}

export async function apiDelete<T = void>(
  path: string,
  options?: RequestOptions,
): Promise<T> {
  const { data } = await apiRequest<T>(path, { ...options, method: "DELETE" });
  return data;
}
