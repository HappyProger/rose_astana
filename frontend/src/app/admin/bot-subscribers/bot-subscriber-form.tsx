"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useMemo } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type {
  AdminBotSubscriber,
  BotSubscriberEvent,
} from "@/shared/api/types";
import { Button } from "@/shared/ui/button";
import { Field, Input } from "@/shared/ui/input";
import { Card, CardBody } from "@/shared/ui/primitives";

const EVENT_OPTIONS: { value: BotSubscriberEvent; key: string }[] = [
  { value: "new_order", key: "eventNewOrder" },
  { value: "order_status_changed", key: "eventStatusChanged" },
];

function buildSchema(v: (key: string) => string) {
  return z.object({
    chat_id: z.string().trim().min(1, v("required")).max(100),
    name: z.string().trim().max(200),
    kind: z.enum(["user", "group"]),
    events: z
      .array(z.enum(["new_order", "order_status_changed"]))
      .min(1, v("required")),
    active: z.boolean(),
  });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

const EMPTY: FormValues = {
  chat_id: "",
  name: "",
  kind: "group",
  events: ["new_order", "order_status_changed"],
  active: true,
};

/**
 * Create/edit card for one Telegram subscription.
 *
 * The parent mounts this component only while the form is open, so useForm is
 * always seeded from the subscriber that opened it — no effect is needed to
 * re-sync a draft when the selection changes.
 */
export function BotSubscriberForm({
  subscriber,
  onClose,
}: {
  subscriber: AdminBotSubscriber | null;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.botSubscribers");
  const common = useTranslations("admin.common");
  const validation = useTranslations("admin.validation");
  const schema = useMemo(
    () => buildSchema(validation as (key: string) => string),
    [validation],
  );

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    setError,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: subscriber
      ? {
          chat_id: subscriber.chat_id,
          name: subscriber.name,
          kind: subscriber.kind,
          events: subscriber.events,
          active: subscriber.active,
        }
      : EMPTY,
  });

  const selectedEvents = watch("events");

  const save = useMutation({
    mutationFn: (values: FormValues) =>
      subscriber
        ? adminApi.put<AdminBotSubscriber>(
            `/admin/bot-subscribers/${subscriber.id}`,
            { body: values },
          )
        : adminApi.post<AdminBotSubscriber>("/admin/bot-subscribers", {
            body: values,
          }),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: ["admin", "bot-subscribers"],
      });
      toast.success(subscriber ? t("saved") : t("createSuccess"));
      onClose();
    },
    onError: (error) => {
      if (error instanceof ApiError && error.fields) {
        for (const [field, message] of Object.entries(error.fields)) {
          setError(field as keyof FormValues, { message });
        }
        return;
      }
      toast.error(
        error instanceof ApiError ? error.message : common("createFailed"),
      );
    },
  });

  return (
    <Card className="xl:sticky xl:top-24 xl:self-start">
      <CardBody>
        <div className="mb-5 flex items-center justify-between">
          <h2 className="font-display text-xl">
            {subscriber ? t("editing") : t("new")}
          </h2>
          <button
            type="button"
            onClick={onClose}
            aria-label={common("close")}
            className="rounded-full p-1.5 text-foreground-subtle hover:bg-surface-muted"
          >
            <X className="size-4" aria-hidden="true" />
          </button>
        </div>

        <form
          onSubmit={handleSubmit((values) => save.mutate(values))}
          className="space-y-4"
          noValidate
        >
          <Field
            label={t("chatId")}
            htmlFor="sub_chat_id"
            required
            hint={t("chatIdHint")}
            error={errors.chat_id?.message}
          >
            <Input id="sub_chat_id" {...register("chat_id")} />
          </Field>

          <Field
            label={t("name")}
            htmlFor="sub_name"
            error={errors.name?.message}
          >
            <Input id="sub_name" {...register("name")} />
          </Field>

          <Field label={t("kind")} htmlFor="sub_kind" required>
            <select
              id="sub_kind"
              className="h-11 w-full rounded-xl border border-border bg-surface px-4 text-sm focus-visible:border-primary"
              {...register("kind")}
            >
              <option value="group">{t("kindGroup")}</option>
              <option value="user">{t("kindUser")}</option>
            </select>
          </Field>

          <div className="space-y-1">
            <p className="text-sm font-medium">{t("events")}</p>
            <p className="text-xs text-foreground-subtle">{t("eventsHint")}</p>
            <div className="space-y-2 pt-2">
              {EVENT_OPTIONS.map((option) => (
                <label
                  key={option.value}
                  className="flex cursor-pointer items-center gap-3 text-sm"
                >
                  <input
                    type="checkbox"
                    checked={selectedEvents.includes(option.value)}
                    onChange={(event) => {
                      const next = event.target.checked
                        ? [...selectedEvents, option.value]
                        : selectedEvents.filter((value) => value !== option.value);
                      setValue("events", next, { shouldValidate: true });
                    }}
                    className="size-4 accent-[var(--color-primary)]"
                  />
                  {t(option.key)}
                </label>
              ))}
            </div>
            {errors.events?.message && (
              <p role="alert" className="text-xs font-medium text-danger">
                {errors.events.message}
              </p>
            )}
          </div>

          <label className="flex cursor-pointer items-center gap-3 text-sm">
            <input
              type="checkbox"
              className="size-4 accent-[var(--color-primary)]"
              {...register("active")}
            />
            {t("active")}
          </label>

          <Button type="submit" block disabled={save.isPending}>
            {save.isPending && (
              <Loader2 className="animate-spin" aria-hidden="true" />
            )}
            {common("save")}
          </Button>
        </form>
      </CardBody>
    </Card>
  );
}