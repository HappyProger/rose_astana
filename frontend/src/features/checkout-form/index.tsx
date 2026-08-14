"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useTranslations } from "next-intl";
import { Controller, useForm } from "react-hook-form";
import { toast } from "sonner";

import { useCart } from "@/entities/cart/use-cart";
import { useSiteSettings } from "@/entities/settings/use-site-settings";
import { useRouter } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { ApiError, apiPost } from "@/shared/api/client";
import type { Order } from "@/shared/api/types";
import { formatPrice } from "@/shared/lib/format";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";
import { PhoneInput } from "@/shared/ui/phone-input";
import { Card, CardBody, Separator, Skeleton } from "@/shared/ui/primitives";

import { checkoutSchema, type CheckoutFormValues } from "./schema";

// Everything here is paid before delivery: the shop has no courier of its
// own to hand cash or a card terminal to.
const PAYMENT_METHODS = [
  { value: "kaspi", labelKey: "paymentKaspi" },
  { value: "google_pay", labelKey: "paymentGooglePay" },
  { value: "apple_pay", labelKey: "paymentApplePay" },
  { value: "bank_transfer", labelKey: "paymentTransfer" },
] as const;

export function CheckoutForm({ locale }: { locale: Locale }) {
  const t = useTranslations("checkout");
  const tv = useTranslations("validation");
  const tc = useTranslations("cart");
  const te = useTranslations("errors");

  const router = useRouter();
  const { data: cart } = useCart();
  const { data: settings } = useSiteSettings();
  const delivery = settings?.delivery ?? null;

  const {
    control,
    register,
    handleSubmit,
    setError,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<CheckoutFormValues>({
    resolver: zodResolver(checkoutSchema),
    defaultValues: {
      payment_method: "kaspi",
      delivery_date: earliestDate(delivery?.min_lead_hours ?? 0),
      is_gift: false,
    },
  });

  const isGift = watch("is_gift");

  const checkout = useMutation({
    mutationFn: (values: CheckoutFormValues) => {
      // Gift fields only ever travel for a gift order. A toggled choice may
      // have left stale text behind; the API treats it as absent this way.
      const body = {
        ...values,
        recipient_name: values.is_gift ? values.recipient_name : undefined,
        recipient_phone: values.is_gift ? values.recipient_phone : undefined,
      };
      return apiPost<Order>("/orders", { locale, body });
    },

    onSuccess: (order) => {
      // The cart is emptied server-side by checkout, so a hard navigation to
      // the confirmation page re-reads it rather than trusting stale state.
      router.push({
        pathname: "/order/[number]",
        params: { number: order.order_number },
      });
    },

    onError: (error) => {
      if (error instanceof ApiError) {
        // Field errors from the API are attached to their inputs so the
        // customer is shown exactly which value the server rejected.
        if (error.fields) {
          for (const [field, message] of Object.entries(error.fields)) {
            setError(field as keyof CheckoutFormValues, { message });
          }
          toast.error(te("validation"));
          return;
        }
        toast.error(error.message);
        return;
      }
      toast.error(te("generic"));
    },
  });

  const money = (amount: number) => formatPrice(amount, locale);
  const subtotal = cart?.subtotal ?? 0;

  // When the settings snapshot has not loaded yet the fee is unknown. A null
  // here renders a placeholder rather than a guess, so a transient fetch
  // failure can never accidentally present delivery as free.
  const deliveryFee =
    delivery === null
      ? null
      : delivery.free_from > 0 && subtotal >= delivery.free_from
        ? 0
        : delivery.fee;

  /** Resolves a schema message key into the visitor's language. */
  const message = (key?: string) =>
    key ? tv(key as Parameters<typeof tv>[0]) : undefined;

  return (
    <form
      onSubmit={handleSubmit((values) => checkout.mutate(values))}
      className="mt-10 grid gap-10 lg:grid-cols-[1fr_22rem] lg:gap-16"
      noValidate
    >
      <div className="space-y-10">
        <section className="space-y-5">
          <h2 className="font-display text-2xl">{t("contactSection")}</h2>

          <Field
            label={t("name")}
            htmlFor="customer_name"
            required
            error={message(errors.customer_name?.message)}
          >
            <Input
              id="customer_name"
              autoComplete="name"
              placeholder={t("namePlaceholder")}
              invalid={!!errors.customer_name}
              {...register("customer_name")}
            />
          </Field>

          <Field
            label={t("phone")}
            htmlFor="customer_phone"
            required
            hint={t("phoneHint")}
            error={message(errors.customer_phone?.message)}
          >
            <Controller
              control={control}
              name="customer_phone"
              render={({ field }) => (
                <PhoneInput
                  id="customer_phone"
                  invalid={!!errors.customer_phone}
                  value={field.value ?? ""}
                  onChange={field.onChange}
                  onBlur={field.onBlur}
                  name={field.name}
                  ref={field.ref}
                />
              )}
            />
          </Field>

          <Field
            label={t("email")}
            htmlFor="customer_email"
            error={message(errors.customer_email?.message)}
          >
            <Input
              id="customer_email"
              type="email"
              autoComplete="email"
              placeholder={t("emailPlaceholder")}
              invalid={!!errors.customer_email}
              {...register("customer_email")}
            />
          </Field>
        </section>

        <section className="space-y-5">
          <h2 className="font-display text-2xl">{t("deliverySection")}</h2>

          <Field
            label={t("address")}
            htmlFor="delivery_address"
            required
            error={message(errors.delivery_address?.message)}
          >
            <Input
              id="delivery_address"
              autoComplete="street-address"
              placeholder={t("addressPlaceholder")}
              invalid={!!errors.delivery_address}
              {...register("delivery_address")}
            />
          </Field>

          <div className="grid gap-5 sm:grid-cols-2">
            <Field
              label={t("date")}
              htmlFor="delivery_date"
              required
              error={message(errors.delivery_date?.message)}
            >
              <Input
                id="delivery_date"
                type="date"
                // The picker itself refuses out-of-range dates, so an
                // impossible date cannot even be entered.
                min={earliestDate(delivery?.min_lead_hours ?? 0)}
                max={latestDate(delivery?.max_days_ahead ?? 60)}
                invalid={!!errors.delivery_date}
                {...register("delivery_date")}
              />
            </Field>

            <Field
              label={t("timeSlot")}
              htmlFor="delivery_time_slot"
              required
              error={message(errors.delivery_time_slot?.message)}
            >
              <select
                id="delivery_time_slot"
                aria-invalid={!!errors.delivery_time_slot || undefined}
                className="h-11 w-full rounded-xl border border-border bg-surface px-4 text-sm focus-visible:border-primary aria-invalid:border-danger"
                {...register("delivery_time_slot")}
              >
                <option value="">{t("selectTimeSlot")}</option>
                {(delivery?.time_slots ?? []).map((slot) => (
                  <option key={slot} value={slot}>
                    {slot}
                  </option>
                ))}
              </select>
            </Field>
          </div>
        </section>

        <section className="space-y-5">
          <h2 className="font-display text-2xl">{t("giftSection")}</h2>

          <div role="group" aria-label={t("giftSection")} className="grid gap-3 sm:grid-cols-2">
            <button
              type="button"
              aria-pressed={!isGift}
              onClick={() => setValue("is_gift", false, { shouldValidate: true })}
              className="flex cursor-pointer items-center gap-3 rounded-xl border border-border bg-surface px-4 py-3.5 text-left text-sm transition-colors aria-pressed:border-primary aria-pressed:bg-primary-soft"
            >
              {t("forSelf")}
            </button>
            <button
              type="button"
              aria-pressed={!!isGift}
              onClick={() => setValue("is_gift", true, { shouldValidate: true })}
              className="flex cursor-pointer items-center gap-3 rounded-xl border border-border bg-surface px-4 py-3.5 text-left text-sm transition-colors aria-pressed:border-primary aria-pressed:bg-primary-soft"
            >
              🎁 {t("isGift")}
            </button>
          </div>

          {isGift && (
            <div className="grid gap-5 sm:grid-cols-2">
              <Field
                label={t("recipientName")}
                htmlFor="recipient_name"
                required
                error={message(errors.recipient_name?.message)}
              >
                <Input
                  id="recipient_name"
                  autoComplete="off"
                  placeholder={t("recipientNamePlaceholder")}
                  invalid={!!errors.recipient_name}
                  {...register("recipient_name")}
                />
              </Field>

              <Field
                label={t("recipientPhone")}
                htmlFor="recipient_phone"
                required
                hint={t("recipientPhoneHint")}
                error={message(errors.recipient_phone?.message)}
              >
                <Controller
                  control={control}
                  name="recipient_phone"
                  render={({ field }) => (
                    <PhoneInput
                      id="recipient_phone"
                      // Not the buyer's own number, so the browser must not
                      // fill it in with theirs.
                      autoComplete="off"
                      invalid={!!errors.recipient_phone}
                      value={field.value ?? ""}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      name={field.name}
                      ref={field.ref}
                    />
                  )}
                />
              </Field>
            </div>
          )}
        </section>

        <section className="space-y-4">
          <h2 className="font-display text-2xl">{t("paymentSection")}</h2>

          <div className="grid gap-3 sm:grid-cols-2">
            {PAYMENT_METHODS.map((method) => (
              <label
                key={method.value}
                className="flex cursor-pointer items-center gap-3 rounded-xl border border-border bg-surface px-4 py-3.5 text-sm transition-colors has-[:checked]:border-primary has-[:checked]:bg-primary-soft"
              >
                <input
                  type="radio"
                  value={method.value}
                  className="size-4 accent-[var(--color-primary)]"
                  {...register("payment_method")}
                />
                {t(method.labelKey)}
              </label>
            ))}
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="font-display text-2xl">{t("commentSection")}</h2>

          <Field label={t("comment")} htmlFor="comment">
            <Textarea
              id="comment"
              placeholder={t("commentPlaceholder")}
              {...register("comment")}
            />
          </Field>
        </section>
      </div>

      <aside className="lg:sticky lg:top-28 lg:self-start">
        <Card>
          <CardBody className="space-y-4">
            <h2 className="font-display text-2xl">{t("orderSummary")}</h2>

            <ul className="space-y-3 text-sm">
              {(cart?.items ?? []).map((item) => (
                <li key={item.product_id} className="flex justify-between gap-4">
                  <span className="min-w-0 text-foreground-muted">
                    {item.name}
                    <span className="text-foreground-subtle"> × {item.quantity}</span>
                  </span>
                  <span className="shrink-0 font-medium">{money(item.total)}</span>
                </li>
              ))}
            </ul>

            <Separator />

            <dl className="space-y-2 text-sm">
              <div className="flex justify-between">
                <dt className="text-foreground-muted">{tc("subtotal")}</dt>
                <dd className="font-medium">{money(subtotal)}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-foreground-muted">{tc("deliveryFee")}</dt>
                <dd className="font-medium">
                  {deliveryFee === null ? (
                    <Skeleton className="h-4 w-14" />
                  ) : deliveryFee === 0 ? (
                    <span className="text-success">{tc("deliveryFree")}</span>
                  ) : (
                    money(deliveryFee)
                  )}
                </dd>
              </div>
            </dl>

            <Separator />

            <div className="flex items-baseline justify-between">
              <span className="font-medium">{tc("grandTotal")}</span>
              <span className="text-2xl font-medium">
                {money(subtotal + (deliveryFee ?? 0))}
              </span>
            </div>

            <Button
              type="submit"
              size="lg"
              block
              disabled={isSubmitting || checkout.isPending || !cart?.items.length}
            >
              {checkout.isPending && (
                <Loader2 className="animate-spin" aria-hidden="true" />
              )}
              {checkout.isPending ? t("submitting") : t("submit")}
            </Button>
          </CardBody>
        </Card>
      </aside>
    </form>
  );
}

/**
 * The earliest date that can satisfy the lead time.
 *
 * Once the shop can no longer fulfil anything today — the lead time pushes
 * past the end of the day — the picker starts at tomorrow instead of offering
 * a date every slot would reject.
 */
function earliestDate(minLeadHours: number): string {
  const now = new Date();
  const cutoff = new Date(now.getTime() + minLeadHours * 60 * 60 * 1000);

  const target = cutoff.getDate() !== now.getDate() ? cutoff : now;
  return toDateInput(target);
}

function latestDate(maxDaysAhead: number): string {
  const date = new Date();
  date.setDate(date.getDate() + maxDaysAhead);
  return toDateInput(date);
}

/** Formats for <input type="date">, which requires exactly YYYY-MM-DD. */
function toDateInput(date: Date): string {
  return [
    date.getFullYear(),
    String(date.getMonth() + 1).padStart(2, "0"),
    String(date.getDate()).padStart(2, "0"),
  ].join("-");
}
