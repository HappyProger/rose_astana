"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";

import type { PaginationMeta } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";

/**
 * Page links for a paginated list.
 *
 * Rendered as real links carrying the existing query string, not buttons, so
 * a page can be opened in a new tab, bookmarked and crawled.
 *
 * next/link is used with the already-resolved pathname rather than the
 * locale-aware Link: paging never changes the route or the language, and the
 * resolved path already carries any locale prefix.
 */
export function Pagination({
  meta,
  className,
}: {
  meta: PaginationMeta;
  className?: string;
}) {
  const pathname = usePathname();
  const searchParams = useSearchParams();

  if (meta.total_pages <= 1) return null;

  function hrefFor(page: number) {
    const query = new URLSearchParams(searchParams.toString());
    // Page 1 is the canonical URL, so it carries no page parameter — the same
    // content must not be reachable at both /catalog and /catalog?page=1.
    if (page <= 1) {
      query.delete("page");
    } else {
      query.set("page", String(page));
    }

    const queryString = query.toString();
    return queryString ? `${pathname}?${queryString}` : pathname;
  }

  const pages = visiblePages(meta.page, meta.total_pages);

  return (
    <nav
      aria-label="Pagination"
      className={cn("flex items-center justify-center gap-1.5", className)}
    >
      {meta.has_prev && (
        <Link
          href={hrefFor(meta.page - 1)}
          rel="prev"
          aria-label="Previous page"
          className="inline-flex size-10 items-center justify-center rounded-full border border-border text-foreground-muted transition-colors hover:border-primary hover:text-primary"
        >
          <ChevronLeft className="size-4" aria-hidden="true" />
        </Link>
      )}

      {pages.map((page, index) =>
        page === null ? (
          <span
            key={`gap-${index}`}
            aria-hidden="true"
            className="px-1 text-foreground-subtle"
          >
            …
          </span>
        ) : (
          <Link
            key={page}
            href={hrefFor(page)}
            aria-current={page === meta.page ? "page" : undefined}
            className={cn(
              "inline-flex size-10 items-center justify-center rounded-full text-sm transition-colors",
              page === meta.page
                ? "bg-primary text-primary-foreground"
                : "border border-border text-foreground-muted hover:border-primary hover:text-primary",
            )}
          >
            {page}
          </Link>
        ),
      )}

      {meta.has_next && (
        <Link
          href={hrefFor(meta.page + 1)}
          rel="next"
          aria-label="Next page"
          className="inline-flex size-10 items-center justify-center rounded-full border border-border text-foreground-muted transition-colors hover:border-primary hover:text-primary"
        >
          <ChevronRight className="size-4" aria-hidden="true" />
        </Link>
      )}
    </nav>
  );
}

/**
 * Chooses which page numbers to show, with null marking an elided range.
 *
 * Always includes the first and last page so a visitor can jump to either end
 * regardless of how many pages there are.
 */
function visiblePages(current: number, total: number): (number | null)[] {
  if (total <= 7) {
    return Array.from({ length: total }, (_, index) => index + 1);
  }

  const pages = new Set<number>([1, total, current]);
  if (current - 1 > 1) pages.add(current - 1);
  if (current + 1 < total) pages.add(current + 1);

  // Pad towards the middle when the current page is near an end, so the
  // control keeps a stable width instead of shrinking on page 1.
  if (current <= 3) {
    pages.add(2).add(3).add(4);
  }
  if (current >= total - 2) {
    pages.add(total - 1).add(total - 2).add(total - 3);
  }

  const sorted = [...pages]
    .filter((page) => page >= 1 && page <= total)
    .sort((a, b) => a - b);

  const withGaps: (number | null)[] = [];
  let previous = 0;
  for (const page of sorted) {
    if (page - previous > 1) withGaps.push(null);
    withGaps.push(page);
    previous = page;
  }
  return withGaps;
}
