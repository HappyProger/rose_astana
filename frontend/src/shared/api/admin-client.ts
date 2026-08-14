"use client";

import { ApiError, apiRequest, type RequestOptions } from "./client";
import type { AuthResponse } from "./types";
import { useAuthStore } from "@/features/admin-auth/store";

/**
 * The authenticated request layer for the admin panel.
 *
 * Access tokens are short-lived by design, so a 401 during a normal session is
 * expected rather than exceptional: the token simply aged out mid-edit. This
 * transparently exchanges the refresh cookie for a new token and replays the
 * original request, so an admin never loses a half-filled form to a clock.
 */

/**
 * In-flight refresh, shared by every caller.
 *
 * Without this, a dashboard firing five parallel queries would trigger five
 * refreshes. Refresh tokens rotate on use, so four of those would be racing
 * against an already-revoked token and would sign the admin out.
 */
let refreshInFlight: Promise<string | null> | null = null;

async function refreshAccessToken(): Promise<string | null> {
  refreshInFlight ??= (async () => {
    try {
      const { data } = await apiRequest<AuthResponse>("/auth/refresh", {
        method: "POST",
      });
      useAuthStore.getState().setSession(data.access_token, data.user);
      return data.access_token;
    } catch {
      // The refresh cookie is missing, expired or already used: this session
      // is over and the guard should show the sign-in screen.
      useAuthStore.getState().clear();
      return null;
    } finally {
      // Cleared in a microtask so callers that awaited this promise all see
      // the same result before the next refresh can start.
      queueMicrotask(() => {
        refreshInFlight = null;
      });
    }
  })();

  return refreshInFlight;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const token = useAuthStore.getState().accessToken;

  try {
    const { data } = await apiRequest<T>(path, { ...options, token });
    return data;
  } catch (error) {
    // Only an expired or missing token is worth retrying. A 403 means the
    // account genuinely lacks the rights, and replaying it would just fail
    // again more slowly.
    if (!(error instanceof ApiError) || error.code !== "unauthorized") {
      throw error;
    }

    const fresh = await refreshAccessToken();
    if (!fresh) throw error;

    const { data } = await apiRequest<T>(path, { ...options, token: fresh });
    return data;
  }
}

export const adminApi = {
  get: <T>(path: string, options?: RequestOptions) =>
    request<T>(path, { ...options, method: "GET" }),
  post: <T>(path: string, options?: RequestOptions) =>
    request<T>(path, { ...options, method: "POST" }),
  put: <T>(path: string, options?: RequestOptions) =>
    request<T>(path, { ...options, method: "PUT" }),
  patch: <T>(path: string, options?: RequestOptions) =>
    request<T>(path, { ...options, method: "PATCH" }),
  delete: <T = void>(path: string, options?: RequestOptions) =>
    request<T>(path, { ...options, method: "DELETE" }),
};

export { refreshAccessToken };

/**
 * Returns a page of results together with its pagination meta.
 *
 * The plain helpers above discard meta, which is exactly what most calls want;
 * list screens need it for the pager.
 */
export async function adminList<T>(path: string, options: RequestOptions = {}) {
  const token = useAuthStore.getState().accessToken;

  try {
    return await apiRequest<T>(path, { ...options, method: "GET", token });
  } catch (error) {
    if (!(error instanceof ApiError) || error.code !== "unauthorized") throw error;

    const fresh = await refreshAccessToken();
    if (!fresh) throw error;

    return apiRequest<T>(path, { ...options, method: "GET", token: fresh });
  }
}

/**
 * Uploads a file.
 *
 * Kept separate because it sends multipart/form-data: the JSON helpers set a
 * Content-Type that would stop the browser generating the multipart boundary,
 * and the request would arrive unparseable.
 */
export async function uploadFile(
  file: File,
  folder:
    | "products"
    | "categories"
    | "hero"
    | "avatars"
    | "flowers"
    | "wrappings",
): Promise<{ id: string; path: string; url: string }> {
  const body = new FormData();
  body.append("file", file);
  body.append("folder", folder);

  const send = async (token: string | null) => {
    const base =
      process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

    const response = await fetch(`${base}/admin/uploads`, {
      method: "POST",
      body,
      credentials: "include",
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    });

    const text = await response.text();
    const parsed = text ? JSON.parse(text) : null;

    if (!response.ok) {
      throw new ApiError(
        response.status,
        parsed?.error ?? { code: "internal_error", message: "Upload failed" },
      );
    }
    return parsed.data;
  };

  try {
    return await send(useAuthStore.getState().accessToken);
  } catch (error) {
    if (!(error instanceof ApiError) || error.code !== "unauthorized") throw error;

    const fresh = await refreshAccessToken();
    if (!fresh) throw error;
    return send(fresh);
  }
}
