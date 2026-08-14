"use client";

import { Loader2 } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, type ReactNode } from "react";

import { refreshAccessToken } from "@/shared/api/admin-client";

import { LoginForm } from "./login-form";
import { useAuthStore } from "./store";

/**
 * Gates the admin panel.
 *
 * On first mount it silently exchanges the refresh cookie for an access token,
 * so reopening the tab does not ask for a password again. Until that settles
 * the status is "unknown" and a spinner is shown — rendering the sign-in form
 * first would flash it at an admin who is already signed in.
 *
 * The sign-in form replaces the page contents in place rather than redirecting
 * to /admin/login. Signing in then returns the admin to the screen they asked
 * for, instead of dropping them on the dashboard having forgotten where they
 * were going.
 *
 * This is a convenience gate, not the security boundary: every admin endpoint
 * verifies the token server-side, so bypassing this in the browser reveals an
 * interface with no data behind it.
 */
export function AdminGuard({ children }: { children: ReactNode }) {
  const t = useTranslations("admin.guard");
  const status = useAuthStore((state) => state.status);
  const user = useAuthStore((state) => state.user);

  useEffect(() => {
    if (status === "unknown") {
      void refreshAccessToken();
    }
  }, [status]);

  if (status === "unknown") {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <Loader2
          className="size-7 animate-spin text-foreground-subtle"
          aria-label={t("loading")}
        />
      </div>
    );
  }

  if (status === "anonymous") {
    return <LoginForm />;
  }

  // A signed-in customer is not an error, but the panel is not theirs. Saying
  // so plainly beats an empty dashboard full of failed requests.
  if (user?.role !== "admin") {
    return (
      <div className="flex min-h-dvh items-center justify-center p-6">
        <div className="max-w-sm space-y-4 text-center">
          <h1 className="font-display text-2xl">{t("accessDenied")}</h1>
          <p className="text-sm text-foreground-muted">
            {t("noAdminAccess")}
          </p>
          <button
            type="button"
            onClick={() => useAuthStore.getState().clear()}
            className="text-sm text-primary underline underline-offset-4"
          >
            {t("switchAccount")}
          </button>
        </div>
      </div>
    );
  }

  return <>{children}</>;
}
