"use client";

import { Link, usePathname } from "@/i18n/navigation";
import type { StaticPathname } from "@/i18n/routing";
import { cn } from "@/shared/lib/cn";

export interface NavLink {
  href: StaticPathname;
  label: string;
}

/**
 * Desktop navigation with the current page highlighted.
 *
 * This lives in a client component because only the client knows the current
 * route. next-intl's usePathname returns the locale-independent pathname
 * (e.g. "/catalog" even for /kk/katalog), so highlighting compares against
 * the declared route, not the URL a visitor happens to be on.
 */
export function DesktopNav({ links }: { links: readonly NavLink[] }) {
  const pathname = usePathname();

  return (
    <nav className="ml-6 hidden items-center gap-7 lg:flex">
      {links.map((link) => {
        // A section stays highlighted while browsing any of its children:
        // /catalog and /catalog/[slug] both count as the catalog.
        const active =
          pathname === link.href || pathname.startsWith(`${link.href}/`);

        return (
          <Link
            key={link.href}
            href={link.href}
            aria-current={active ? "page" : undefined}
            className={cn(
              "text-sm transition-colors hover:text-primary",
              active
                ? "font-medium text-primary"
                : "text-foreground-muted",
            )}
          >
            {link.label}
          </Link>
        );
      })}
    </nav>
  );
}
