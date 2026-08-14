"use client";

import {
  Flower2,
  Gift,
  Image as ImageIcon,
  LayoutDashboard,
  LogOut,
  MapPin,
  Menu,
  MessageSquareQuote,
  Package,
  Settings,
  Send,
  ShoppingCart,
  Tags,
  X,
} from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";

import { useAuthStore } from "@/features/admin-auth/store";
import { apiPost } from "@/shared/api/client";
import { cn } from "@/shared/lib/cn";

import { AdminLocaleSwitcher } from "./locale-switcher";

export function AdminShell({ children }: { children: ReactNode }) {
  const t = useTranslations("admin");
  const pathname = usePathname();
  const user = useAuthStore((state) => state.user);
  const [mobileOpen, setMobileOpen] = useState(false);

  const NAV = [
    { href: "/admin", label: t("nav.dashboard"), Icon: LayoutDashboard, exact: true },
    { href: "/admin/orders", label: t("nav.orders"), Icon: ShoppingCart },
    { href: "/admin/products", label: t("nav.products"), Icon: Package },
    { href: "/admin/categories", label: t("nav.categories"), Icon: Tags },
    { href: "/admin/cities", label: t("nav.cities"), Icon: MapPin },
    { href: "/admin/flowers", label: t("nav.flowers"), Icon: Flower2 },
    { href: "/admin/wrappings", label: t("nav.wrappings"), Icon: Gift },
    { href: "/admin/reviews", label: t("nav.reviews"), Icon: MessageSquareQuote },
    { href: "/admin/home", label: t("nav.home"), Icon: ImageIcon },
    { href: "/admin/bot-subscribers", label: t("nav.botSubscribers"), Icon: Send },
    { href: "/admin/settings", label: t("nav.settings"), Icon: Settings },
  ] as const;

  async function signOut() {
    // Revoking the refresh token server-side is what actually ends the
    // session; clearing local state alone would leave a usable cookie behind.
    try {
      await apiPost("/auth/logout");
    } finally {
      useAuthStore.getState().clear();
    }
  }

  return (
    <div className="flex min-h-dvh bg-background">
      {/* Backdrop for the mobile drawer. */}
      {mobileOpen && (
        <button
          type="button"
          aria-label={t("shell.closeMenu")}
          onClick={() => setMobileOpen(false)}
          className="fixed inset-0 z-30 bg-foreground/20 backdrop-blur-sm lg:hidden"
        />
      )}

      <aside
        className={cn(
          "fixed inset-y-0 left-0 z-40 flex w-64 flex-col border-r border-border bg-surface",
          "transition-transform duration-300 ease-[var(--ease-out-soft)]",
          mobileOpen ? "translate-x-0" : "-translate-x-full",
          "lg:translate-x-0",
        )}
      >
        <div className="flex h-16 items-center justify-between border-b border-border px-5">
          <Link href="/admin" className="flex items-center gap-2">
            <Flower2 className="size-5 text-primary" aria-hidden="true" />
            <span className="font-display text-xl text-primary">Gulder</span>
          </Link>

          <button
            type="button"
            onClick={() => setMobileOpen(false)}
            aria-label={t("shell.closeMenu")}
            className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted hover:bg-surface-muted lg:hidden"
          >
            <X className="size-4" aria-hidden="true" />
          </button>
        </div>

        <nav className="flex-1 space-y-1 overflow-y-auto p-3">
          {NAV.map(({ href, label, Icon, ...rest }) => {
            // Without the exact check the dashboard link would stay
            // highlighted on every page, since every path starts with /admin.
            const active =
              "exact" in rest && rest.exact
                ? pathname === href
                : pathname === href || pathname.startsWith(`${href}/`);

            return (
              <Link
                key={href}
                href={href}
                onClick={() => setMobileOpen(false)}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm transition-colors",
                  active
                    ? "bg-primary-soft font-medium text-primary"
                    : "text-foreground-muted hover:bg-surface-muted hover:text-foreground",
                )}
              >
                <Icon className="size-4 shrink-0" aria-hidden="true" />
                {label}
              </Link>
            );
          })}
        </nav>

        <div className="border-t border-border p-3">
          <div className="px-3 py-2">
            <p className="truncate text-sm font-medium">{user?.full_name}</p>
            <p className="truncate text-xs text-foreground-subtle">
              {user?.email}
            </p>
          </div>

          <button
            type="button"
            onClick={signOut}
            className="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-sm text-foreground-muted transition-colors hover:bg-danger-soft hover:text-danger"
          >
            <LogOut className="size-4" aria-hidden="true" />
            {t("shell.signOut")}
          </button>
        </div>
      </aside>

      <div className="flex min-w-0 flex-1 flex-col lg:pl-64">
        <header className="sticky top-0 z-20 flex h-16 items-center gap-3 border-b border-border bg-background/85 px-5 backdrop-blur-md lg:px-8">
          <button
            type="button"
            onClick={() => setMobileOpen(true)}
            aria-label={t("shell.openMenu")}
            className="-ml-2 inline-flex size-10 items-center justify-center rounded-full text-foreground hover:bg-surface-muted lg:hidden"
          >
            <Menu className="size-5" aria-hidden="true" />
          </button>

          <div className="ml-auto flex items-center gap-3">
            <AdminLocaleSwitcher />
            <Link
              href="/"
              className="text-sm text-foreground-muted transition-colors hover:text-primary"
            >
              {t("shell.openSite")}
            </Link>
          </div>
        </header>

        <main className="flex-1 p-5 lg:p-8">{children}</main>
      </div>
    </div>
  );
}
