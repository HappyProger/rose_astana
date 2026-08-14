"use client";

import * as React from "react";
import {
  QueryClient,
  QueryClientProvider,
  isServer,
} from "@tanstack/react-query";

import { ApiError } from "@/shared/api/client";

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // Server components already deliver fresh data on first paint, so an
        // immediate client refetch would be a wasted request. Half a minute
        // is long enough to cover a browse-and-come-back, short enough that
        // stock and prices do not go stale.
        staleTime: 30_000,
        gcTime: 5 * 60_000,

        // A 404 or a validation failure will fail identically on every retry;
        // only genuinely transient errors are worth repeating.
        retry: (failureCount, error) => {
          if (error instanceof ApiError && !error.isTransient) return false;
          return failureCount < 2;
        },
        retryDelay: (attempt) => Math.min(1000 * 2 ** attempt, 8000),

        // Refetching on every tab focus is a lot of traffic for a catalog
        // that changes a few times a day.
        refetchOnWindowFocus: false,
      },
      mutations: {
        // A failed write must never be replayed automatically: retrying a
        // checkout could place the same order twice.
        retry: false,
      },
    },
  });
}

let browserQueryClient: QueryClient | undefined;

function getQueryClient() {
  // On the server every request needs its own client, or one visitor's cache
  // would be served to the next.
  if (isServer) return makeQueryClient();

  // In the browser the client is created once and reused, so a suspense
  // boundary re-rendering during hydration does not discard the cache.
  browserQueryClient ??= makeQueryClient();
  return browserQueryClient;
}

export function QueryProvider({ children }: { children: React.ReactNode }) {
  const [queryClient] = React.useState(getQueryClient);

  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}
