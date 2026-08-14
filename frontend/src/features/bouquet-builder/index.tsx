"use client";

import * as Dialog from "@radix-ui/react-dialog";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  Check,
  Flower2,
  Gift,
  Loader2,
  Minus,
  Plus,
  ShoppingBag,
  X,
} from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { cartKey } from "@/entities/cart/use-cart";
import { useRouter } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { ApiError, apiGet, apiPost } from "@/shared/api/client";
import type {
  BouquetOptions,
  Cart,
  FlowerOption,
  WrappingOption,
} from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";
import { formatPrice } from "@/shared/lib/format";
import { Button } from "@/shared/ui/button";
import { Card, CardBody, EmptyState, Skeleton } from "@/shared/ui/primitives";

/** Stands in for a wrapping id when the customer chooses to go without one. */
const NO_WRAPPING = "none";

/**
 * The bouquet constructor.
 *
 * The whole composition is client state until the customer commits: assembling
 * server-side on every stepper click would create a row per keystroke and hold
 * stock nobody has agreed to buy. The server re-validates everything on submit,
 * so the running total here is a preview, not the authority.
 */
export function BouquetBuilder({ locale }: { locale: Locale }) {
  const t = useTranslations("constructor");
  const te = useTranslations("errors");
  const router = useRouter();
  const queryClient = useQueryClient();

  // flower id -> stems chosen
  const [picked, setPicked] = useState<Record<string, number>>({});
  // null while the customer has not opened the wrapping dialog yet, NO_WRAPPING
  // once they have chosen to go without one. Keeping "not chosen" distinct from
  // "chose nothing" is what lets the page ask for a decision without assuming
  // one on their behalf.
  const [wrappingChoice, setWrappingChoice] = useState<string | null>(null);
  const [wrappingOpen, setWrappingOpen] = useState(false);

  const options = useQuery({
    queryKey: ["bouquet", "options", locale],
    queryFn: () => apiGet<BouquetOptions>("/bouquet/options", { locale }),
  });

  const money = (amount: number) => formatPrice(amount, locale);

  const flowersByID = useMemo(() => {
    const map = new Map<string, FlowerOption>();
    for (const flower of options.data?.flowers ?? []) map.set(flower.id, flower);
    return map;
  }, [options.data]);

  const chosen = useMemo(
    () =>
      Object.entries(picked)
        .filter(([, quantity]) => quantity > 0)
        .map(([id, quantity]) => ({ flower: flowersByID.get(id)!, quantity }))
        .filter((entry) => entry.flower),
    [picked, flowersByID],
  );

  const wrapping = options.data?.wrappings.find((w) => w.id === wrappingChoice);

  const stemCount = chosen.reduce((sum, entry) => sum + entry.quantity, 0);
  const flowersTotal = chosen.reduce(
    (sum, entry) => sum + entry.flower.price * entry.quantity,
    0,
  );
  const total = flowersTotal + (wrapping?.price ?? 0);

  const minStems = options.data?.min_stems ?? 3;
  const maxStems = options.data?.max_stems ?? 201;
  const maxTypes = options.data?.max_types ?? 12;

  // Every reason the button is disabled, so the UI can say which one applies
  // instead of just going grey.
  const blocker =
    chosen.length === 0
      ? t("blockerEmpty")
      : stemCount < minStems
        ? t("blockerMinStems", { count: minStems })
        : stemCount > maxStems
          ? t("blockerMaxStems", { count: maxStems })
          : chosen.length > maxTypes
            ? t("blockerMaxTypes", { count: maxTypes })
            : wrappingChoice === null
              ? t("blockerWrapping")
              : null;

  const assemble = useMutation({
    mutationFn: () =>
      apiPost<Cart>("/bouquet", {
        locale,
        body: {
          items: chosen.map((entry) => ({
            flower_id: entry.flower.id,
            quantity: entry.quantity,
          })),
          // null is how the API reads "no wrapping" — the column it lands in
          // is nullable, and 0 is charged for it.
          wrapping_id: wrappingChoice === NO_WRAPPING ? null : wrappingChoice,
        },
      }),

    onSuccess: (cart) => {
      // The response is the updated cart, so it is written straight into the
      // cache — the badge and the cart page are correct before navigation.
      queryClient.setQueryData(cartKey(locale), cart);
      toast.success(t("added"));
      router.push("/cart");
    },

    onError: (error) => {
      if (error instanceof ApiError) {
        const detail = error.fields ? Object.values(error.fields)[0] : null;
        toast.error(detail ?? error.message);
        return;
      }
      toast.error(te("generic"));
    },
  });

  function setQuantity(flower: FlowerOption, next: number) {
    const clamped = Math.max(0, Math.min(next, flower.stock_quantity, flower.max_per_bouquet));

    setPicked((current) => {
      const next = { ...current };

      // Dropping below the flower's own minimum removes it entirely rather
      // than leaving a quantity the server would reject on submit.
      if (clamped === 0 || clamped < flower.min_per_bouquet) {
        delete next[flower.id];
        return next;
      }

      next[flower.id] = clamped;
      return next;
    });
  }

  if (options.isPending) {
    return (
      <div className="mt-10 grid gap-10 lg:grid-cols-[1fr_22rem]">
        <div className="grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }, (_, index) => (
            <Skeleton key={index} className="h-64 w-full" />
          ))}
        </div>
        <Skeleton className="h-96 w-full" />
      </div>
    );
  }

  if (options.isError || (options.data?.flowers.length ?? 0) === 0) {
    return (
      <EmptyState
        className="mt-10"
        icon={<Flower2 className="size-10" aria-hidden="true" />}
        title={t("emptyTitle")}
        description={t("emptyText")}
      />
    );
  }

  return (
    <div className="mt-10 grid gap-10 lg:grid-cols-[1fr_22rem] lg:gap-16">
      <div>
        <h2 className="font-display text-2xl">{t("stepFlowers")}</h2>
        <p className="mt-1 text-sm text-foreground-muted">
          {t("stepFlowersHint", { min: minStems, max: maxStems })}
        </p>

        <ul className="mt-6 grid gap-5 sm:grid-cols-2 xl:grid-cols-3">
          {options.data!.flowers.map((flower) => {
            const quantity = picked[flower.id] ?? 0;
            const atMax =
              quantity >= Math.min(flower.stock_quantity, flower.max_per_bouquet);

            return (
              <li key={flower.id}>
                <Card
                  className={cn(
                    "h-full transition-colors",
                    quantity > 0 && "border-primary",
                  )}
                >
                  <div className="relative aspect-[4/3] overflow-hidden rounded-t-[var(--radius-card)]">
                    {flower.image_url ? (
                      <Image
                        src={flower.image_url}
                        alt=""
                        fill
                        sizes="(max-width: 640px) 90vw, 30vw"
                        className="object-cover"
                      />
                    ) : (
                      // A flat swatch is a better placeholder than a grey box:
                      // colour is most of how someone picks a flower.
                      <div
                        className="h-full w-full"
                        style={{ backgroundColor: flower.color_hex || "#EDE7DD" }}
                        aria-hidden="true"
                      />
                    )}
                  </div>

                  <CardBody className="space-y-3 p-4">
                    <div>
                      <h3 className="font-display text-lg leading-tight">
                        {flower.name}
                      </h3>
                      <p className="text-sm text-foreground-muted">
                        {t("perStem", { price: money(flower.price) })}
                      </p>
                    </div>

                    <p
                      className={cn(
                        "text-xs",
                        flower.stock_quantity <= 10
                          ? "text-warning"
                          : "text-foreground-subtle",
                      )}
                    >
                      {t("inStockStems", { count: flower.stock_quantity })}
                    </p>

                    <div className="flex items-center justify-between gap-2">
                      <div className="inline-flex h-10 items-center rounded-[var(--radius-pill)] border border-border">
                        <button
                          type="button"
                          onClick={() => setQuantity(flower, quantity - 1)}
                          disabled={quantity === 0}
                          aria-label={`${flower.name} −1`}
                          className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-30"
                        >
                          <Minus className="size-3.5" aria-hidden="true" />
                        </button>

                        <span
                          aria-live="polite"
                          className="w-8 text-center text-sm tabular-nums"
                        >
                          {quantity}
                        </span>

                        <button
                          type="button"
                          onClick={() =>
                            setQuantity(
                              flower,
                              quantity === 0 ? flower.min_per_bouquet : quantity + 1,
                            )
                          }
                          disabled={atMax}
                          aria-label={`${flower.name} +1`}
                          className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-30"
                        >
                          <Plus className="size-3.5" aria-hidden="true" />
                        </button>
                      </div>

                      {quantity > 0 && (
                        <span className="text-sm font-medium tabular-nums">
                          {money(flower.price * quantity)}
                        </span>
                      )}
                    </div>

                    {flower.min_per_bouquet > 1 && (
                      <p className="text-xs text-foreground-subtle">
                        {t("minPerBouquet", { count: flower.min_per_bouquet })}
                      </p>
                    )}
                  </CardBody>
                </Card>
              </li>
            );
          })}
        </ul>

      </div>

      <aside className="lg:sticky lg:top-28 lg:self-start">
        <Card>
          <CardBody className="space-y-4">
            <h2 className="font-display text-2xl">{t("summary")}</h2>

            {chosen.length === 0 ? (
              <p className="text-sm text-foreground-muted">{t("summaryEmpty")}</p>
            ) : (
              <ul className="space-y-2 text-sm">
                {chosen.map((entry) => (
                  <li
                    key={entry.flower.id}
                    className="flex items-baseline justify-between gap-3"
                  >
                    <span className="min-w-0 text-foreground-muted">
                      {entry.flower.name}
                      <span className="text-foreground-subtle">
                        {" "}
                        × {entry.quantity}
                      </span>
                    </span>
                    <span className="shrink-0 tabular-nums">
                      {money(entry.flower.price * entry.quantity)}
                    </span>
                  </li>
                ))}
              </ul>
            )}

            {/* Wrapping lives behind this button rather than in a section of
                its own: it is one decision, made once, and it was pushing the
                flowers — the part that needs the room — off the screen. */}
            <div className="border-t border-border pt-3">
              {wrappingChoice === null ? (
                <Button
                  variant="outline"
                  block
                  onClick={() => setWrappingOpen(true)}
                >
                  <Gift aria-hidden="true" />
                  {t("wrappingChoose")}
                </Button>
              ) : (
                <div className="flex items-baseline justify-between gap-3 text-sm">
                  <button
                    type="button"
                    onClick={() => setWrappingOpen(true)}
                    className="min-w-0 truncate text-left text-foreground-muted underline decoration-border underline-offset-4 transition-colors hover:text-primary"
                  >
                    {/* Reading the label off the choice rather than off the
                        lookup: a wrapping withdrawn mid-session would
                        otherwise silently relabel itself "no wrapping". */}
                    {wrappingChoice === NO_WRAPPING
                      ? t("wrappingNone")
                      : (wrapping?.name ?? t("wrappingChoose"))}
                  </button>
                  <span className="shrink-0 tabular-nums">
                    {money(wrapping?.price ?? 0)}
                  </span>
                </div>
              )}
            </div>

            <div className="flex items-baseline justify-between border-t border-border pt-3">
              <span className="font-medium">{t("total")}</span>
              <span className="text-2xl font-medium tabular-nums">
                {money(total)}
              </span>
            </div>

            <p className="text-xs text-foreground-subtle">
              {t("stemCount", { count: stemCount })}
            </p>

            {blocker && (
              <p className="rounded-lg bg-surface-muted px-3 py-2.5 text-xs text-foreground-muted">
                {blocker}
              </p>
            )}

            <Button
              size="lg"
              block
              disabled={!!blocker || assemble.isPending}
              onClick={() => assemble.mutate()}
            >
              {assemble.isPending ? (
                <Loader2 className="animate-spin" aria-hidden="true" />
              ) : (
                <ShoppingBag aria-hidden="true" />
              )}
              {t("addToCart")}
            </Button>
          </CardBody>
        </Card>
      </aside>

      <WrappingDialog
        open={wrappingOpen}
        onOpenChange={setWrappingOpen}
        wrappings={options.data!.wrappings}
        selected={wrappingChoice}
        onSelect={(value) => {
          setWrappingChoice(value);
          setWrappingOpen(false);
        }}
        money={money}
      />
    </div>
  );
}

/**
 * The wrapping choice, as a modal.
 *
 * Selecting closes it: the list is short, every row is a complete choice, and
 * a confirm button under four options would only add a second click. "No
 * wrapping" is one of the rows rather than a way out of the dialog, so it
 * reads as a decision the customer made.
 */
function WrappingDialog({
  open,
  onOpenChange,
  wrappings,
  selected,
  onSelect,
  money,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  wrappings: WrappingOption[];
  selected: string | null;
  onSelect: (value: string) => void;
  money: (amount: number) => string;
}) {
  const t = useTranslations("constructor");
  const common = useTranslations("common");

  const rows: {
    id: string;
    name: string;
    description?: string;
    price: number;
    imageURL?: string;
  }[] = [
    {
      id: NO_WRAPPING,
      name: t("wrappingNone"),
      description: t("wrappingNoneHint"),
      price: 0,
    },
    ...wrappings.map((option) => ({
      id: option.id,
      name: option.name,
      description: option.description,
      price: option.price,
      imageURL: option.image_url,
    })),
  ];

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-50 bg-foreground/20 backdrop-blur-sm data-[state=closed]:animate-out data-[state=closed]:fade-out data-[state=open]:animate-in data-[state=open]:fade-in" />

        <Dialog.Content className="fixed left-1/2 top-1/2 z-50 flex max-h-[85vh] w-[min(34rem,92vw)] -translate-x-1/2 -translate-y-1/2 flex-col overflow-hidden rounded-[var(--radius-card)] bg-surface shadow-[var(--shadow-lifted)] duration-200 data-[state=closed]:animate-out data-[state=closed]:fade-out data-[state=open]:animate-in data-[state=open]:fade-in data-[state=open]:zoom-in-95">
          <div className="flex items-start justify-between gap-4 border-b border-border p-5">
            <div>
              <Dialog.Title className="font-display text-2xl">
                {t("wrappingTitle")}
              </Dialog.Title>
              <Dialog.Description className="mt-1 text-sm text-foreground-muted">
                {t("wrappingSubtitle")}
              </Dialog.Description>
            </div>

            <Dialog.Close asChild>
              <button
                type="button"
                aria-label={common("close")}
                className="-mr-1 inline-flex size-9 shrink-0 items-center justify-center rounded-full text-foreground-muted transition-colors hover:bg-surface-muted"
              >
                <X className="size-5" aria-hidden="true" />
              </button>
            </Dialog.Close>
          </div>

          <ul className="flex-1 space-y-3 overflow-y-auto p-5">
            {rows.map((row) => {
              const active = selected === row.id;

              return (
                <li key={row.id}>
                  <button
                    type="button"
                    onClick={() => onSelect(row.id)}
                    aria-pressed={active}
                    className={cn(
                      "flex w-full items-center gap-4 rounded-[var(--radius-card)] border p-4 text-left transition-colors",
                      active
                        ? "border-primary bg-primary-soft"
                        : "border-border hover:border-border-strong",
                    )}
                  >
                    {row.imageURL && (
                      <div className="relative size-16 shrink-0 overflow-hidden rounded-xl bg-surface-muted">
                        <Image
                          src={row.imageURL}
                          alt=""
                          fill
                          sizes="4rem"
                          className="object-cover"
                        />
                      </div>
                    )}

                    <div className="min-w-0 flex-1">
                      <p className="font-medium">{row.name}</p>
                      {row.description && (
                        <p className="mt-0.5 text-sm text-foreground-muted">
                          {row.description}
                        </p>
                      )}
                      <p className="mt-1 text-sm font-medium">
                        {row.price === 0 ? t("wrappingFree") : money(row.price)}
                      </p>
                    </div>

                    {active && (
                      <Check
                        className="size-5 shrink-0 text-primary"
                        aria-hidden="true"
                      />
                    )}
                  </button>
                </li>
              );
            })}
          </ul>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
