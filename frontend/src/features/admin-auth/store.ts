"use client";

import { create } from "zustand";

import type { User } from "@/shared/api/types";

export type AuthStatus = "unknown" | "authenticated" | "anonymous";

interface AuthState {
  /**
   * The access token is held in memory only — never localStorage.
   *
   * A token in localStorage survives a tab close but is readable by any script
   * that gets injected into the page. The long-lived credential is the refresh
   * token, which lives in an httpOnly cookie the browser will not hand to
   * JavaScript at all; a reload silently exchanges it for a new access token,
   * so nothing is lost by keeping this one out of storage.
   */
  accessToken: string | null;
  user: User | null;
  /** "unknown" until the first refresh attempt settles, so the guard can wait
   *  instead of flashing the sign-in screen at an already-signed-in admin. */
  status: AuthStatus;

  setSession: (accessToken: string, user: User) => void;
  clear: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  status: "unknown",

  setSession: (accessToken, user) =>
    set({ accessToken, user, status: "authenticated" }),

  clear: () => set({ accessToken: null, user: null, status: "anonymous" }),
}));

/**
 * Reads the token outside React.
 *
 * The request layer needs the current token on every call, including from
 * retry paths that are not inside a component render.
 */
export const getAccessToken = () => useAuthStore.getState().accessToken;
