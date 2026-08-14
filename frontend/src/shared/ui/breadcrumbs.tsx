import { ChevronRight } from "lucide-react";

import { Link } from "@/i18n/navigation";
import type { StaticPathname } from "@/i18n/routing";
import { cn } from "@/shared/lib/cn";

export interface Crumb {
  label: string;
  /** Omitted on the last crumb, which is the current page. */
  href?: StaticPathname;
}

/**
 * A breadcrumb trail.
 *
 * The last item is plain text with aria-current rather than a link to the page
 * you are already on. Search engines pick the trail up from the BreadcrumbList
 * JSON-LD emitted alongside it on product pages.
 */
export function Breadcrumbs({
  items,
  className,
}: {
  items: Crumb[];
  className?: string;
}) {
  return (
    <nav aria-label="Breadcrumb" className={className}>
      <ol className="flex flex-wrap items-center gap-1.5 text-sm text-foreground-muted">
        {items.map((item, index) => {
          const isLast = index === items.length - 1;

          return (
            <li key={`${item.label}-${index}`} className="flex items-center gap-1.5">
              {item.href && !isLast ? (
                <Link
                  href={item.href}
                  className="transition-colors hover:text-primary"
                >
                  {item.label}
                </Link>
              ) : (
                <span
                  aria-current={isLast ? "page" : undefined}
                  className={cn(isLast && "text-foreground")}
                >
                  {item.label}
                </span>
              )}

              {!isLast && (
                <ChevronRight
                  className="size-3.5 text-foreground-subtle"
                  aria-hidden="true"
                />
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
