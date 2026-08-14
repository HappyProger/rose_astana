"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";

import { ImagePicker } from "@/features/admin-upload/image-picker";
import { adminApi } from "@/shared/api/admin-client";
import { apiGet, ApiError } from "@/shared/api/client";
import type { HeroSettings, SiteSettings } from "@/shared/api/types";
import { ErrorNotice, PageHeader } from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";
import { Card, CardBody, Skeleton } from "@/shared/ui/primitives";

/**
 * Homepage hero editor.
 *
 * This replaced a banner CRUD with placements, sort order and a scheduling
 * window: the storefront only ever rendered one hero, so what the shop
 * actually needed was a headline and a photograph it could change itself.
 *
 * The content is a settings key rather than a table of its own — there is
 * exactly one hero, and the settings editor already solves storing one blob of
 * editable content per key.
 */
export default function HomeContentPage() {
  const t = useTranslations("admin.home");
  const settings = useQuery({
    queryKey: ["admin", "settings"],
    queryFn: () => apiGet<SiteSettings>("/settings"),
  });

  if (settings.isPending) {
    return (
      <>
        <PageHeader title={t("title")} />
        <Skeleton className="h-96 w-full max-w-3xl" />
      </>
    );
  }

  if (settings.isError) return <ErrorNotice error={settings.error} />;

  return (
    <>
      <PageHeader title={t("title")} description={t("subtitle")} />
      {/* Keyed by the loaded value so the form seeds itself once from real
          data, the way the settings sections do. */}
      <HeroForm value={settings.data.hero} />
    </>
  );
}

function HeroForm({ value }: { value: HeroSettings }) {
  const t = useTranslations("admin.home");
  const common = useTranslations("admin.common");
  const queryClient = useQueryClient();

  const [draft, setDraft] = useState(value);
  // The picker hands back a fresh URL on upload; the saved value only carries
  // one after a round trip, so the preview reads from here.
  const [imageUrl, setImageUrl] = useState(value.image_url ?? null);

  const set = (patch: Partial<HeroSettings>) =>
    setDraft((current) => ({ ...current, ...patch }));

  const save = useMutation({
    mutationFn: () =>
      adminApi.put("/admin/settings/home_hero", {
        body: {
          value: {
            title_ru: draft.title_ru,
            title_kk: draft.title_kk,
            subtitle_ru: draft.subtitle_ru,
            subtitle_kk: draft.subtitle_kk,
            image_path: draft.image_path,
          },
        },
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "settings"] });
      toast.success(common("saved"));
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : common("saveFailed"),
      ),
  });

  return (
    <div className="grid max-w-5xl gap-6 xl:grid-cols-[minmax(0,1fr)_22rem]">
      <Card>
        <CardBody className="space-y-5">
          <Field label={t("titleRu")} htmlFor="hero_title_ru">
            <Input
              id="hero_title_ru"
              maxLength={200}
              value={draft.title_ru}
              onChange={(event) => set({ title_ru: event.target.value })}
            />
          </Field>

          <Field label={t("titleKk")} htmlFor="hero_title_kk">
            <Input
              id="hero_title_kk"
              maxLength={200}
              value={draft.title_kk}
              onChange={(event) => set({ title_kk: event.target.value })}
            />
          </Field>

          <Field label={t("subtitleRu")} htmlFor="hero_subtitle_ru">
            <Textarea
              id="hero_subtitle_ru"
              maxLength={400}
              value={draft.subtitle_ru}
              onChange={(event) => set({ subtitle_ru: event.target.value })}
            />
          </Field>

          <Field label={t("subtitleKk")} htmlFor="hero_subtitle_kk">
            <Textarea
              id="hero_subtitle_kk"
              maxLength={400}
              value={draft.subtitle_kk}
              onChange={(event) => set({ subtitle_kk: event.target.value })}
            />
          </Field>

          <ImagePicker
            value={draft.image_path}
            previewUrl={imageUrl}
            folder="hero"
            label={t("photo")}
            onChange={(path, url) => {
              set({ image_path: path ?? "" });
              setImageUrl(url);
            }}
          />
          <p className="-mt-2 text-xs text-foreground-subtle">
            {t("photoHint")}
          </p>

          <Button onClick={() => save.mutate()} disabled={save.isPending}>
            {save.isPending && (
              <Loader2 className="animate-spin" aria-hidden="true" />
            )}
            {common("save")}
          </Button>
        </CardBody>
      </Card>

      {/* Preview. Not pixel-exact with the storefront, but it answers the one
          question the form cannot: whether the headline stays readable on top
          of this particular photograph. */}
      <Card className="xl:sticky xl:top-24 xl:self-start">
        <CardBody className="space-y-3">
          <h2 className="font-display text-xl">{t("preview")}</h2>

          <div className="relative isolate aspect-[4/3] overflow-hidden rounded-[var(--radius-card)] bg-surface-muted">
            {imageUrl && (
              <>
                <Image
                  src={imageUrl}
                  alt=""
                  fill
                  sizes="22rem"
                  className="object-cover"
                />
                <div className="absolute inset-0 bg-gradient-to-r from-foreground/70 via-foreground/40 to-transparent" />
              </>
            )}

            <div className="absolute inset-0 flex flex-col justify-center gap-2 p-5">
              <p
                className={`font-display text-2xl leading-tight ${
                  imageUrl ? "text-white" : "text-foreground"
                }`}
              >
                {draft.title_ru || t("titlePlaceholder")}
              </p>
              <p
                className={`text-sm ${
                  imageUrl ? "text-white/85" : "text-foreground-muted"
                }`}
              >
                {draft.subtitle_ru}
              </p>
            </div>
          </div>

          <p className="text-xs text-foreground-subtle">{t("previewHint")}</p>
        </CardBody>
      </Card>
    </div>
  );
}
