"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { CheckCircle2, Loader2, Star } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import type { Locale } from "@/i18n/routing";
import { ApiError, apiPost } from "@/shared/api/client";
import type { Review } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";

const schema = z.object({
  author_name: z.string().trim().min(2, "nameMin").max(120, "nameMax"),
  rating: z.number().int().min(1, "ratingRequired").max(5),
  body: z.string().trim().min(10, "reviewMin").max(2000),
});

type FormValues = z.infer<typeof schema>;

export function ReviewForm({
  locale,
  productSlug,
}: {
  locale: Locale;
  /** Present on a product page; omitted for a review of the shop itself. */
  productSlug?: string;
}) {
  const t = useTranslations("reviews");
  const tv = useTranslations("validation");
  const te = useTranslations("errors");

  const [submitted, setSubmitted] = useState(false);

  const {
    register,
    control,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { rating: 0, author_name: "", body: "" },
  });

  const submit = useMutation({
    mutationFn: (values: FormValues) =>
      apiPost<Review>("/reviews", {
        locale,
        body: { ...values, product_slug: productSlug },
      }),
    onSuccess: () => {
      // Nothing is added to the list: the review is held for moderation, so
      // showing it immediately would imply it is already public.
      setSubmitted(true);
      reset();
    },
    onError: (error) => {
      if (error instanceof ApiError) {
        toast.error(
          error.code === "rate_limited" ? te("rateLimited") : error.message,
        );
        return;
      }
      toast.error(te("generic"));
    },
  });

  const message = (key?: string) =>
    key ? tv(key as Parameters<typeof tv>[0]) : undefined;

  if (submitted) {
    return (
      <div className="flex flex-col items-center gap-4 py-8 text-center">
        <CheckCircle2 className="size-10 text-success" aria-hidden="true" />
        <p className="text-foreground-muted">{t("submitted")}</p>
        <Button variant="ghost" onClick={() => setSubmitted(false)}>
          {t("leaveReview")}
        </Button>
      </div>
    );
  }

  return (
    <form
      onSubmit={handleSubmit((values) => submit.mutate(values))}
      className="space-y-5"
      noValidate
    >
      <div>
        <h2 className="font-display text-2xl">{t("formTitle")}</h2>
      </div>

      <Field
        label={t("rating")}
        htmlFor="rating"
        required
        error={message(errors.rating?.message)}
      >
        <Controller
          name="rating"
          control={control}
          render={({ field }) => (
            <div
              role="radiogroup"
              aria-label={t("rating")}
              className="flex gap-1"
            >
              {[1, 2, 3, 4, 5].map((value) => (
                <button
                  key={value}
                  type="button"
                  role="radio"
                  aria-checked={field.value === value}
                  aria-label={`${value}`}
                  onClick={() => field.onChange(value)}
                  className="rounded-full p-1 transition-transform hover:scale-110"
                >
                  <Star
                    className={cn(
                      "size-7 transition-colors",
                      value <= field.value
                        ? "fill-accent text-accent"
                        : "text-border-strong",
                    )}
                    aria-hidden="true"
                  />
                </button>
              ))}
            </div>
          )}
        />
      </Field>

      <Field
        label={t("authorName")}
        htmlFor="author_name"
        required
        error={message(errors.author_name?.message)}
      >
        <Input
          id="author_name"
          autoComplete="name"
          invalid={!!errors.author_name}
          {...register("author_name")}
        />
      </Field>

      <Field
        label={t("text")}
        htmlFor="body"
        required
        error={message(errors.body?.message)}
      >
        <Textarea
          id="body"
          placeholder={t("textPlaceholder")}
          invalid={!!errors.body}
          {...register("body")}
        />
      </Field>

      <Button type="submit" block disabled={submit.isPending}>
        {submit.isPending && <Loader2 className="animate-spin" aria-hidden="true" />}
        {t("submit")}
      </Button>
    </form>
  );
}
