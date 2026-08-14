"use client";

import * as Dialog from "@radix-ui/react-dialog";
import { Menu, X } from "lucide-react";
import { useState } from "react";

import { Link } from "@/i18n/navigation";
import type { StaticPathname } from "@/i18n/routing";
import type { Category } from "@/shared/api/types";

interface NavLink {
  // Typed against the declared routes rather than as a plain string, so a
  // typo in a nav href is a build error instead of a broken link in
  // production.
  href: StaticPathname;
  label: string;
}

export function MobileNav({
  links,
  categories,
  menuLabel,
  catalogLabel,
}: {
  links: readonly NavLink[];
  categories: Category[];
  menuLabel: string;
  catalogLabel: string;
}) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <button
          type="button"
          aria-label={menuLabel}
          className="-ml-2 inline-flex size-11 items-center justify-center rounded-full text-foreground transition-colors hover:bg-surface-muted lg:hidden"
        >
          <Menu className="size-5" aria-hidden="true" />
        </button>
      </Dialog.Trigger>

      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-foreground/20 backdrop-blur-sm data-[state=closed]:animate-out data-[state=closed]:fade-out data-[state=open]:animate-in data-[state=open]:fade-in" />

        <Dialog.Content className="fixed inset-y-0 left-0 z-50 flex w-[min(20rem,85vw)] flex-col bg-surface shadow-[var(--shadow-lifted)] duration-300 data-[state=closed]:animate-out data-[state=closed]:slide-out-to-left data-[state=open]:animate-in data-[state=open]:slide-in-from-left">
          <Dialog.Title className="sr-only">{menuLabel}</Dialog.Title>

          <div className="flex h-18 items-center justify-between border-b border-border px-5">
            <span className="font-display text-xl text-primary">Gulder</span>
            <Dialog.Close asChild>
              <button
                type="button"
                aria-label="Close"
                className="inline-flex size-10 items-center justify-center rounded-full text-foreground-muted transition-colors hover:bg-surface-muted"
              >
                <X className="size-5" aria-hidden="true" />
              </button>
            </Dialog.Close>
          </div>

          <nav className="flex-1 overflow-y-auto p-5">
            <ul className="space-y-1">
              {links.map((link) => (
                <li key={link.href}>
                  <Link
                    href={link.href}
                    // Closing on navigation is essential: the drawer sits
                    // above the page, so leaving it open hides the result of
                    // the tap the visitor just made.
                    onClick={() => setOpen(false)}
                    className="block rounded-xl px-3 py-3 text-base text-foreground transition-colors hover:bg-surface-muted hover:text-primary"
                  >
                    {link.label}
                  </Link>
                </li>
              ))}
            </ul>

            {categories.length > 0 && (
              <div className="mt-8">
                <p className="px-3 text-xs font-medium uppercase tracking-[0.15em] text-foreground-subtle">
                  {catalogLabel}
                </p>
                <ul className="mt-2 space-y-1">
                  {categories.map((category) => (
                    <li key={category.id}>
                      <Link
                        href={{
                          pathname: "/catalog/[slug]",
                          params: { slug: category.slug },
                        }}
                        onClick={() => setOpen(false)}
                        className="flex items-center justify-between rounded-xl px-3 py-2.5 text-sm text-foreground-muted transition-colors hover:bg-surface-muted hover:text-primary"
                      >
                        <span>{category.name}</span>
                        <span className="text-xs text-foreground-subtle">
                          {category.product_count}
                        </span>
                      </Link>
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </nav>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
