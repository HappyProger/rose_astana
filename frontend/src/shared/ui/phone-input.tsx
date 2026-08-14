"use client";

import * as React from "react";

import { Input } from "@/shared/ui/input";

/**
 * The country code every number here starts with. Kazakhstan is the only
 * country this shop delivers to, so it is a constant rather than a picker: a
 * customer types the ten digits they know and nothing else.
 */
const PREFIX = "+7";

/** Longest national number after the country code. */
const NATIONAL_LENGTH = 10;

/**
 * Digits the customer actually entered, with the country code stripped.
 *
 * The rendered value always begins with the prefix, so it is removed as text
 * rather than as a digit — otherwise a half-typed "+7 (7" would be
 * indistinguishable from a national number beginning with 7, which most
 * Kazakh mobile numbers do.
 */
function nationalDigits(raw: string): string {
  if (raw.startsWith(PREFIX)) {
    // Everything after the mask's own prefix is what was entered, however
    // many digits of it there are.
    return raw
      .slice(PREFIX.length)
      .replace(/\D/g, "")
      .slice(0, NATIONAL_LENGTH);
  }

  // Pasted over the whole field, so it may carry its own country code:
  // 8 701…, 7 701… and a bare 701… all end up as the same ten digits.
  let digits = raw.replace(/\D/g, "");
  if (digits.length > NATIONAL_LENGTH) {
    digits = digits.replace(/^[78]/, "");
  }

  return digits.slice(0, NATIONAL_LENGTH);
}

/** Renders national digits as `+7 (701) 123-45-67`, as far as they go. */
function format(digits: string): string {
  if (digits.length === 0) return `${PREFIX} `;

  let out = `${PREFIX} (${digits.slice(0, 3)}`;
  if (digits.length > 3) out += `) ${digits.slice(3, 6)}`;
  if (digits.length > 6) out += `-${digits.slice(6, 8)}`;
  if (digits.length > 8) out += `-${digits.slice(8, 10)}`;
  return out;
}

/** The displayed value for anything already stored, e.g. `+77011234567`. */
export function toPhoneDisplay(stored: string | null | undefined): string {
  return format(nationalDigits(stored ?? ""));
}

/**
 * The canonical value to send to the API.
 *
 * An untouched field holds nothing but the country code, and that must reach
 * the server as an empty string rather than as a phone number of "+7" — the
 * difference between "no second phone" and a broken one.
 */
export function toPhoneValue(display: string): string {
  const digits = nationalDigits(display);
  if (digits.length === 0) return "";
  if (digits.length === NATIONAL_LENGTH) return `${PREFIX}${digits}`;
  // Half a number is returned as typed, so validation can reject it and the
  // customer sees what they actually entered.
  return display.trim();
}

/**
 * Phone field for Kazakh numbers.
 *
 * It starts with "+7" already in the field and keeps it there: the country
 * code is not a decision any customer of this shop has to make, and a
 * placeholder showing "+7" while the field is empty led people to type it
 * again. Digits are grouped as they are entered, so a long string of numbers
 * stays checkable at a glance.
 *
 * Editing in the middle of the number returns the caret to the end — the
 * value is reformatted on every keystroke. For a ten-digit field that is
 * rarely worth the machinery to avoid.
 */
export function PhoneInput({
  value,
  onChange,
  ...props
}: Omit<React.ComponentProps<typeof Input>, "value" | "onChange" | "type"> & {
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <Input
      {...props}
      type="tel"
      inputMode="tel"
      autoComplete={props.autoComplete ?? "tel"}
      value={format(nationalDigits(value))}
      onChange={(event) => onChange(format(nationalDigits(event.target.value)))}
    />
  );
}
