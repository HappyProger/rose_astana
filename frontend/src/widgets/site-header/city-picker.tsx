"use client";

import * as Select from "@radix-ui/react-select";
import { Check, ChevronDown, MapPin } from "lucide-react";
import { useSyncExternalStore } from "react";

import type { City } from "@/shared/api/types";

// The chosen city lives only in the visitor's browser. It is presentational
// today (which city's hours and address to show in the contact strip), so a
// cookie that had to survive SSR or an API round-trip would be ceremony.
const STORAGE_KEY = "gulder_city";

const emptySnapshot = "";

// localStorage fires no event in the tab that writes it, so a store built on
// it has to keep its own subscriber list: without one, picking a city updates
// storage while React goes on rendering the previous choice until a reload.
const listeners = new Set<() => void>();

// Mirrors the last choice in memory so a browser that refuses localStorage
// (private mode, blocked storage) still shows the selection for this visit.
let fallback = emptySnapshot;

function getSnapshot(): string {
  try {
    return window.localStorage.getItem(STORAGE_KEY) ?? fallback;
  } catch {
    return fallback;
  }
}

function subscribe(onStoreChange: () => void): () => void {
  listeners.add(onStoreChange);
  // The storage event covers the opposite case: another tab changing the key,
  // which this tab's own listener set never sees.
  window.addEventListener("storage", onStoreChange);

  return () => {
    listeners.delete(onStoreChange);
    window.removeEventListener("storage", onStoreChange);
  };
}

function getServerSnapshot(): string {
  return emptySnapshot;
}

function selectCity(id: string): void {
  fallback = id;
  try {
    window.localStorage.setItem(STORAGE_KEY, id);
  } catch {
    // Loss of persistence is acceptable; the choice still holds for this visit.
  }
  for (const listener of listeners) listener();
}

/**
 * City selector for the header's contact strip.
 *
 * Radix Select renders a real trigger backed by a portal popover, which keeps
 * it keyboard and screen-reader accessible without writing a menu from
 * scratch. The choice is persisted locally so it survives navigation and later
 * visits.
 */
export function CityPicker({
  cities,
  label,
}: {
  /** Active cities, resolved to the current language, sorted by the admin. */
  cities: City[];
  /** aria-label / announced field name. */
  label: string;
}) {
  // useSyncExternalStore bridges the browser's localStorage into React state.
  // Reading it here rather than in an effect keeps the persisted selection
  // visible on the first paint and lets Radix reconcile placeholder vs choice
  // without a setState-in-effect cascade.
  const stored = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
  // A city that was hidden in the panel since the last visit leaves a stored id
  // that matches nothing; the empty string is what Radix reads as "no choice",
  // so the trigger falls back to the placeholder instead of rendering blank.
  // It also keeps Root controlled from the first render, rather than switching
  // from uncontrolled once a city is picked.
  const value = cities.some((city) => city.id === stored) ? stored : "";

  if (cities.length === 0) return null;

  return (
    <Select.Root value={value} onValueChange={selectCity}>
      <Select.Trigger
        aria-label={label}
        className="inline-flex items-center gap-1.5 rounded-full px-2 py-1 font-medium text-foreground transition-colors hover:bg-surface-muted hover:text-primary"
      >
        <MapPin className="size-3.5" aria-hidden="true" />
        <Select.Value placeholder={label} />
        <ChevronDown className="size-3 text-foreground-subtle" aria-hidden="true" />
      </Select.Trigger>

      <Select.Portal>
        <Select.Content
          position="popper"
          align="start"
          sideOffset={6}
          className="z-50 min-w-40 overflow-hidden rounded-[var(--radius-card)] border border-border bg-surface p-1 shadow-[var(--shadow-lifted)]"
        >
          <Select.Viewport>
            {cities.map((city) => (
              <Select.Item
                key={city.id}
                value={city.id}
                className="flex cursor-pointer select-none items-center gap-2 rounded-lg px-3 py-2 text-sm text-foreground data-[highlighted]:bg-surface-muted data-[highlighted]:outline-none"
              >
                <Select.ItemText>{city.name}</Select.ItemText>
                <Select.ItemIndicator className="ml-auto">
                  <Check className="size-4 text-primary" aria-hidden="true" />
                </Select.ItemIndicator>
              </Select.Item>
            ))}
          </Select.Viewport>
        </Select.Content>
      </Select.Portal>
    </Select.Root>
  );
}