import type { Metadata } from "next";
import { Inter } from "next/font/google";
import { Cormorant_Garamond } from "next/font/google";
import { Toaster } from "sonner";

import { AdminGuard } from "@/features/admin-auth/admin-guard";
import { AdminLocaleProvider } from "@/features/admin-locale/admin-locale-provider";
import { QueryProvider } from "@/shared/providers/query-provider";
import { AdminShell } from "@/widgets/admin-shell";

import "../globals.css";

// This is a second root layout: /admin sits outside the [locale] segment and
// is excluded from the i18n proxy, so it owns its own <html> and <body>.
// Navigating between the storefront and the panel therefore costs a full page
// load, which is the right trade for a staff tool nobody moves in and out of
// mid-task.

const inter = Inter({
  subsets: ["latin", "cyrillic"],
  variable: "--font-inter",
  display: "swap",
});

const cormorant = Cormorant_Garamond({
  subsets: ["latin", "cyrillic"],
  weight: ["400", "500"],
  variable: "--font-cormorant",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Панель управления — Gulder.kz",
  // Staff-only and behind a token; there is nothing here for a crawler, and
  // robots.txt disallows it as well.
  robots: { index: false, follow: false },
};

export default function AdminLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="ru" className={`${inter.variable} ${cormorant.variable}`}>
      <body className="antialiased">
        <QueryProvider>
          <AdminLocaleProvider>
            <AdminGuard>
              <AdminShell>{children}</AdminShell>
            </AdminGuard>

            <Toaster
              position="bottom-right"
              closeButton
              toastOptions={{
                classNames: {
                  toast:
                    "rounded-xl border border-border bg-surface text-foreground shadow-[var(--shadow-lifted)]",
                },
              }}
            />
          </AdminLocaleProvider>
        </QueryProvider>
      </body>
    </html>
  );
}
