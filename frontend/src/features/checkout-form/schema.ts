import { z } from "zod";

import { normalisePhone } from "@/shared/lib/format";

/**
 * Checkout validation.
 *
 * These rules deliberately mirror the API's own validation rather than
 * replacing it: the server is the authority and re-checks everything. Doing it
 * here as well is what lets a customer see "this phone looks wrong" as they
 * type instead of after a round trip.
 *
 * Messages are translation keys, resolved by the form so that a Kazakh visitor
 * sees Kazakh errors.
 */
export const checkoutSchema = z.object({
  customer_name: z
    .string()
    .trim()
    .min(2, "nameMin")
    .max(120, "nameMax"),

  customer_phone: z
    .string()
    // Normalised before validation so 8 (701) 123-45-67 and +7 701 1234567
    // both pass; the API only accepts the canonical form.
    .transform(normalisePhone)
    .pipe(z.string().regex(/^\+7\d{10}$/, "phoneInvalid")),

  // Empty string means "not provided" for an optional field in an HTML form,
  // so it is mapped to undefined rather than failing the email check.
  customer_email: z
    .string()
    .trim()
    .max(255)
    .optional()
    .transform((value) => (value === "" ? undefined : value))
    .refine(
      (value) => value === undefined || z.email().safeParse(value).success,
      "emailInvalid",
    ),

  delivery_address: z.string().trim().min(5, "addressMin").max(500),
  delivery_date: z.string().min(1, "dateRequired"),
  delivery_time_slot: z.string().min(1, "slotRequired"),

  payment_method: z.enum(
    ["kaspi", "bank_transfer", "google_pay", "apple_pay"],
    "paymentRequired",
  ),

  comment: z
    .string()
    .trim()
    .max(1000)
    .optional()
    .transform((value) => (value === "" ? undefined : value)),

  // A gift order carries who the bouquet is for and their phone. The fields
  // are optional in shape so a normal order sends nothing; superRefine below
  // makes them required the moment the buyer picks "this is a gift".
  is_gift: z.boolean().default(false),
  recipient_name: z
    .string()
    .trim()
    .max(120)
    .optional()
    .transform((value) => (value == null || value === "" ? undefined : value)),
  recipient_phone: z
    .string()
    .trim()
    .optional()
    .transform((value) => {
      if (value == null || value === "") return undefined;
      // Same normalisation as the buyer's phone: 8 (701) 123-45-67 and
      // +7 701 1234567 both reach the API in the canonical form it accepts.
      return normalisePhone(value);
    }),
}).superRefine((value, ctx) => {
  if (!value.is_gift) return;

  const name = value.recipient_name?.trim() ?? "";
  if (!name || name.length < 2) {
    ctx.addIssue({ code: "custom", path: ["recipient_name"], message: "giftNameInvalid" });
  }

  const phone = value.recipient_phone ?? "";
  if (!/^\+7\d{10}$/.test(phone)) {
    ctx.addIssue({ code: "custom", path: ["recipient_phone"], message: "giftPhoneInvalid" });
  }
});

export type CheckoutFormValues = z.input<typeof checkoutSchema>;
export type CheckoutFormOutput = z.output<typeof checkoutSchema>;
