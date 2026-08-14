"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Plus, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";

import { adminApi } from "@/shared/api/admin-client";
import { apiGet, ApiError } from "@/shared/api/client";
import type {
  ContactSettings,
  DeliverySettings,
  SeoSettings,
  SiteSettings,
  SocialSettings,
} from "@/shared/api/types";
import { ErrorNotice, PageHeader } from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";
import { PhoneInput, toPhoneValue } from "@/shared/ui/phone-input";
import { Badge, Card, CardBody, Skeleton } from "@/shared/ui/primitives";

/**
 * Site settings.
 *
 * Each section saves its own key independently rather than the page saving all
 * four at once: an admin editing the phone number should not risk overwriting
 * a delivery policy someone changed a minute ago.
 *
 * Values are read from the public /settings endpoint because it already
 * assembles every section with its defaults applied — the admin list endpoint
 * returns raw rows, which would show blanks for keys never written.
 */
export default function SettingsPage() {
  const t = useTranslations("admin.settings");
  const settings = useQuery({
    queryKey: ["admin", "settings"],
    queryFn: () => apiGet<SiteSettings>("/settings"),
  });

  if (settings.isPending) {
    return (
      <>
        <PageHeader title={t("title")} />
        <div className="space-y-6">
          {[0, 1, 2].map((index) => (
            <Skeleton key={index} className="h-64 w-full" />
          ))}
        </div>
      </>
    );
  }

  if (settings.isError) return <ErrorNotice error={settings.error} />;

  return (
    <>
      <PageHeader title={t("title")} description={t("subtitle")} />

      <div className="max-w-3xl space-y-6">
        <ContactsSection value={settings.data.contacts} />
        <DeliverySection value={settings.data.delivery} />
        <SocialSection value={settings.data.social} />
        <SeoSection value={settings.data.seo} />
      </div>
    </>
  );
}

/** Shared save wiring: one key, one PUT, one toast. */
function useSaveSetting(key: string) {
  const queryClient = useQueryClient();
  const common = useTranslations("admin.common");

  return useMutation({
    mutationFn: (value: unknown) =>
      adminApi.put(`/admin/settings/${key}`, { body: { value } }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "settings"] });
      toast.success(common("saved"));
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : common("createFailed"),
      ),
  });
}

function Section({
  title,
  description,
  children,
  onSave,
  pending,
}: {
  title: string;
  description?: string;
  children: React.ReactNode;
  onSave: () => void;
  pending: boolean;
}) {
  const common = useTranslations("admin.common");

  return (
    <Card>
      <CardBody className="space-y-5">
        <div>
          <h2 className="font-display text-xl">{title}</h2>
          {description && (
            <p className="mt-1 text-sm text-foreground-muted">{description}</p>
          )}
        </div>

        {children}

        <Button onClick={onSave} disabled={pending}>
          {pending && <Loader2 className="animate-spin" aria-hidden="true" />}
          {common("save")}
        </Button>
      </CardBody>
    </Card>
  );
}

// Each section seeds its draft from the server value once, on mount, and never
// re-syncs. That is deliberate: a background refetch — triggered by saving a
// neighbouring section — must not overwrite half-typed edits in this one. The
// parent only mounts these after the settings query resolves, so the initial
// value is always real data rather than a placeholder.
function ContactsSection({ value }: { value: ContactSettings }) {
  const t = useTranslations("admin.settings");
  const [draft, setDraft] = useState(value);
  const save = useSaveSetting("contacts");

  const set = (patch: Partial<ContactSettings>) =>
    setDraft((current) => ({ ...current, ...patch }));

  return (
    <Section
      title={t("contacts")}
      description={t("contactsDesc")}
      // The three phone fields are stored canonically as +7XXXXXXXXXX: they
      // end up in tel: links and in WhatsApp URLs, and a field left at nothing
      // but the country code has to save as empty rather than as "+7".
      onSave={() =>
        save.mutate({
          ...draft,
          phone: toPhoneValue(draft.phone),
          phone_secondary: toPhoneValue(draft.phone_secondary),
          whatsapp: toPhoneValue(draft.whatsapp),
        })
      }
      pending={save.isPending}
    >
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label={t("contactPhone")}
          htmlFor="s_phone"
          hint={t("contactPhoneHint")}
        >
          <PhoneInput
            id="s_phone"
            value={draft.phone}
            onChange={(phone) => set({ phone })}
          />
        </Field>

        <Field label={t("contactPhone2")} htmlFor="s_phone2">
          <PhoneInput
            id="s_phone2"
            value={draft.phone_secondary}
            onChange={(phone_secondary) => set({ phone_secondary })}
          />
        </Field>

        <Field label={t("contactWhatsapp")} htmlFor="s_wa">
          <PhoneInput
            id="s_wa"
            value={draft.whatsapp}
            onChange={(whatsapp) => set({ whatsapp })}
          />
        </Field>

        <Field label={t("contactEmail")} htmlFor="s_email">
          <Input
            id="s_email"
            type="email"
            value={draft.email}
            onChange={(event) => set({ email: event.target.value })}
          />
        </Field>

        <Field label={t("contactAddressRu")} htmlFor="s_addr_ru">
          <Input
            id="s_addr_ru"
            value={draft.address_ru}
            onChange={(event) => set({ address_ru: event.target.value })}
          />
        </Field>

        <Field label={t("contactAddressKk")} htmlFor="s_addr_kk">
          <Input
            id="s_addr_kk"
            value={draft.address_kk}
            onChange={(event) => set({ address_kk: event.target.value })}
          />
        </Field>

        <Field label={t("contactHoursRu")} htmlFor="s_hours_ru">
          <Input
            id="s_hours_ru"
            value={draft.hours_ru}
            onChange={(event) => set({ hours_ru: event.target.value })}
          />
        </Field>

        <Field label={t("contactHoursKk")} htmlFor="s_hours_kk">
          <Input
            id="s_hours_kk"
            value={draft.hours_kk}
            onChange={(event) => set({ hours_kk: event.target.value })}
          />
        </Field>
      </div>
    </Section>
  );
}

function DeliverySection({ value }: { value: DeliverySettings }) {
  const t = useTranslations("admin.settings");
  const [draft, setDraft] = useState(value);
  const [newSlot, setNewSlot] = useState("");
  const save = useSaveSetting("delivery");

  const set = (patch: Partial<DeliverySettings>) =>
    setDraft((current) => ({ ...current, ...patch }));

  return (
    <Section
      title={t("delivery")}
      description={t("deliveryDesc")}
      onSave={() => save.mutate(draft)}
      pending={save.isPending}
    >
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label={t("deliveryFee")} htmlFor="s_fee">
          <Input
            id="s_fee"
            type="number"
            min={0}
            value={draft.fee}
            onChange={(event) => set({ fee: Number(event.target.value) })}
          />
        </Field>

        <Field
          label={t("deliveryFreeFrom")}
          htmlFor="s_free"
          hint={t("deliveryFreeFromHint")}
        >
          <Input
            id="s_free"
            type="number"
            min={0}
            value={draft.free_from}
            onChange={(event) => set({ free_from: Number(event.target.value) })}
          />
        </Field>

        <Field
          label={t("deliveryMinLead")}
          htmlFor="s_lead"
          hint={t("deliveryMinLeadHint")}
        >
          <Input
            id="s_lead"
            type="number"
            min={0}
            value={draft.min_lead_hours}
            onChange={(event) =>
              set({ min_lead_hours: Number(event.target.value) })
            }
          />
        </Field>

        <Field
          label={t("deliveryMaxDays")}
          htmlFor="s_max_days"
          hint={t("deliveryMaxDaysHint")}
        >
          <Input
            id="s_max_days"
            type="number"
            min={1}
            value={draft.max_days_ahead}
            onChange={(event) =>
              set({ max_days_ahead: Number(event.target.value) })
            }
          />
        </Field>
      </div>

      <div>
        <p className="mb-2 text-sm font-medium">{t("slots")}</p>

        <div className="flex flex-wrap gap-2">
          {draft.time_slots.map((slot) => (
            <Badge key={slot} tone="primary" className="gap-1.5 py-1.5">
              {slot}
              <button
                type="button"
                onClick={() =>
                  set({ time_slots: draft.time_slots.filter((s) => s !== slot) })
                }
                aria-label={t("slotRemove", { slot })}
                className="rounded-full hover:text-danger"
              >
                <X className="size-3" aria-hidden="true" />
              </button>
            </Badge>
          ))}
        </div>

        <div className="mt-3 flex max-w-xs gap-2">
          <Input
            value={newSlot}
            onChange={(event) => setNewSlot(event.target.value)}
            placeholder={t("slotPlaceholder")}
            aria-label={t("slotAria")}
            className="h-10"
          />
          <Button
            variant="subtle"
            size="sm"
            onClick={() => {
              const slot = newSlot.trim();
              // The checkout validator matches the chosen slot against this
              // list exactly, so a duplicate or a blank would be dead weight.
              if (!slot || draft.time_slots.includes(slot)) return;
              set({ time_slots: [...draft.time_slots, slot] });
              setNewSlot("");
            }}
          >
            <Plus aria-hidden="true" />
          </Button>
        </div>

        {draft.time_slots.length === 0 && (
          <p className="mt-2 text-xs text-danger">{t("noSlots")}</p>
        )}
      </div>
    </Section>
  );
}

function SocialSection({ value }: { value: SocialSettings }) {
  const t = useTranslations("admin.settings");
  const [draft, setDraft] = useState(value);
  const save = useSaveSetting("social");

  const set = (patch: Partial<SocialSettings>) =>
    setDraft((current) => ({ ...current, ...patch }));

  return (
    <Section
      title={t("social")}
      description={t("socialDesc")}
      onSave={() => save.mutate(draft)}
      pending={save.isPending}
    >
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Instagram" htmlFor="s_ig">
          <Input
            id="s_ig"
            placeholder="https://instagram.com/…"
            value={draft.instagram}
            onChange={(event) => set({ instagram: event.target.value })}
          />
        </Field>

        <Field label="Telegram" htmlFor="s_tg">
          <Input
            id="s_tg"
            placeholder="https://t.me/…"
            value={draft.telegram}
            onChange={(event) => set({ telegram: event.target.value })}
          />
        </Field>

        <Field label="TikTok" htmlFor="s_tt">
          <Input
            id="s_tt"
            value={draft.tiktok}
            onChange={(event) => set({ tiktok: event.target.value })}
          />
        </Field>

        <Field label="Facebook" htmlFor="s_fb">
          <Input
            id="s_fb"
            value={draft.facebook}
            onChange={(event) => set({ facebook: event.target.value })}
          />
        </Field>
      </div>
    </Section>
  );
}

function SeoSection({ value }: { value: SeoSettings }) {
  const t = useTranslations("admin.settings");
  const [draft, setDraft] = useState(value);
  const save = useSaveSetting("seo");

  const set = (patch: Partial<SeoSettings>) =>
    setDraft((current) => ({ ...current, ...patch }));

  return (
    <Section
      title={t("seo")}
      description={t("seoDesc")}
      onSave={() => save.mutate(draft)}
      pending={save.isPending}
    >
      <Field label={t("seoTitleRu")} htmlFor="s_title_ru">
        <Input
          id="s_title_ru"
          value={draft.title_ru}
          onChange={(event) => set({ title_ru: event.target.value })}
        />
      </Field>

      <Field label={t("seoTitleKk")} htmlFor="s_title_kk">
        <Input
          id="s_title_kk"
          value={draft.title_kk}
          onChange={(event) => set({ title_kk: event.target.value })}
        />
      </Field>

      <Field
        label={t("seoDescRu")}
        htmlFor="s_desc_ru"
        hint={t("seoDescRuHint")}
      >
        <Textarea
          id="s_desc_ru"
          className="min-h-20"
          value={draft.description_ru}
          onChange={(event) => set({ description_ru: event.target.value })}
        />
      </Field>

      <Field label={t("seoDescKk")} htmlFor="s_desc_kk">
        <Textarea
          id="s_desc_kk"
          className="min-h-20"
          value={draft.description_kk}
          onChange={(event) => set({ description_kk: event.target.value })}
        />
      </Field>
    </Section>
  );
}