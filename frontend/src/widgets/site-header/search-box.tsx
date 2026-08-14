"use client";

import * as Popover from "@radix-ui/react-popover";
import { Search } from "lucide-react";
import { useState } from "react";

import { useRouter } from "@/i18n/navigation";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";

export function SearchBox({
  placeholder,
  label,
}: {
  placeholder: string;
  label: string;
}) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [term, setTerm] = useState("");

  function submit(event: React.FormEvent) {
    event.preventDefault();

    const query = term.trim();
    if (!query) return;

    setOpen(false);
    // Search results are just the catalog with a filter applied, so there is
    // no separate results page to build or keep consistent.
    router.push({ pathname: "/catalog", query: { search: query } });
  }

  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger asChild>
        <button
          type="button"
          aria-label={label}
          className="inline-flex size-11 items-center justify-center rounded-full text-foreground transition-colors hover:bg-surface-muted hover:text-primary"
        >
          <Search className="size-5" aria-hidden="true" />
        </button>
      </Popover.Trigger>

      <Popover.Portal>
        <Popover.Content
          align="end"
          sideOffset={8}
          className="z-50 w-[min(22rem,calc(100vw-2rem))] rounded-[var(--radius-card)] border border-border bg-surface p-3 shadow-[var(--shadow-lifted)]"
        >
          <form onSubmit={submit} className="flex gap-2">
            <Input
              autoFocus
              type="search"
              value={term}
              onChange={(event) => setTerm(event.target.value)}
              placeholder={placeholder}
              aria-label={label}
            />
            <Button type="submit" size="md" aria-label={label}>
              <Search aria-hidden="true" />
            </Button>
          </form>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
