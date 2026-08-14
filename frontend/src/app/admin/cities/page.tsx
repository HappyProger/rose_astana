"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { MapPin } from "lucide-react";
import { useTranslations } from "next-intl";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminCity } from "@/shared/api/types";
import {
  ErrorNotice,
  PageHeader,
  TableShell,
  TableSkeleton,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Input } from "@/shared/ui/input";
import { Card, CardBody } from "@/shared/ui/primitives";

const QUERY_KEY = ["admin", "cities"];

/** The visibility and order of one city — the only fields the panel may write. */
type CityPatch = {
  id: string;
  sort_order: number;
  is_active: boolean;
};

/**
 * Cities page.
 *
 * The city list itself is reference data: every city of Kazakhstan ships with
 * the database, so there is nothing here to create, rename or delete. What the
 * shop decides is which of them it delivers to and in what order they appear in
 * the storefront picker, and those are the only two controls on the row.
 */
export default function CitiesPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.cities");
  const common = useTranslations("admin.common");
  const [search, setSearch] = useState("");

  const cities = useQuery({
    queryKey: QUERY_KEY,
    queryFn: () => adminApi.get<AdminCity[]>("/admin/cities"),
  });

  // Seventy-odd rows arrive in one response, so the filter runs here rather
  // than as a query parameter: no round trip, and it narrows as you type.
  const visible = useMemo(() => {
    const needle = search.trim().toLowerCase();
    if (!needle) return cities.data ?? [];
    return (cities.data ?? []).filter((city) =>
      `${city.name_ru} ${city.name_kk} ${city.slug}`.toLowerCase().includes(needle),
    );
  }, [cities.data, search]);

  const activeCount = (cities.data ?? []).filter((city) => city.is_active).length;

  const save = useMutation({
    mutationFn: ({ id, ...body }: CityPatch) =>
      adminApi.put<AdminCity>(`/admin/cities/${id}`, { body }),
    // A checkbox that waits for a round trip before it moves feels broken, so
    // the row is updated first and rolled back if the request fails.
    onMutate: async (patch) => {
      await queryClient.cancelQueries({ queryKey: QUERY_KEY });
      const previous = queryClient.getQueryData<AdminCity[]>(QUERY_KEY);
      queryClient.setQueryData<AdminCity[]>(QUERY_KEY, (rows) =>
        rows?.map((row) => (row.id === patch.id ? { ...row, ...patch } : row)),
      );
      return { previous };
    },
    onError: (error, _patch, context) => {
      if (context?.previous) {
        queryClient.setQueryData(QUERY_KEY, context.previous);
      }
      toast.error(
        error instanceof ApiError ? error.message : common("saveFailed"),
      );
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: QUERY_KEY });
    },
  });

  return (
    <>
      <PageHeader title={t("title")} description={t("subtitle")} />

      {cities.isError && <ErrorNotice error={cities.error} />}

      <div className="mb-6 flex flex-wrap items-center gap-4">
        <Input
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          placeholder={t("searchPlaceholder")}
          aria-label={t("searchPlaceholder")}
          className="max-w-xs"
        />
        {!cities.isPending && (
          <p className="text-sm text-foreground-muted">
            {t("activeCount", {
              active: activeCount,
              total: cities.data?.length ?? 0,
            })}
          </p>
        )}
      </div>

      {!cities.isPending && visible.length === 0 ? (
        <Card>
          <CardBody className="py-12 text-center text-foreground-muted">
            <MapPin
              className="mx-auto mb-2 size-6 text-foreground-subtle"
              aria-hidden="true"
            />
            {cities.data?.length === 0 ? t("empty") : t("noMatches")}
          </CardBody>
        </Card>
      ) : (
        <TableShell>
          <thead>
            <tr>
              <Th className="w-24">{t("order")}</Th>
              <Th>{common("nameRu")}</Th>
              <Th>{common("slug")}</Th>
              <Th className="w-40">{t("colShow")}</Th>
            </tr>
          </thead>

          {cities.isPending ? (
            <TableSkeleton rows={8} cols={4} />
          ) : (
            <tbody>
              {visible.map((city) => (
                <tr
                  key={city.id}
                  className="transition-colors hover:bg-surface-muted/50"
                >
                  <Td>
                    <Input
                      type="number"
                      min={0}
                      max={10000}
                      defaultValue={city.sort_order}
                      aria-label={`${t("order")}: ${city.name_ru}`}
                      title={t("sortHintDropdown")}
                      className="h-9 w-20 px-2 text-center tabular-nums"
                      // Saved on blur rather than on every keystroke: typing
                      // "25" would otherwise fire a request for "2" as well.
                      onBlur={(event) => {
                        const next = Number(event.target.value);
                        if (!Number.isInteger(next) || next < 0 || next > 10000) {
                          event.target.value = String(city.sort_order);
                          return;
                        }
                        if (next === city.sort_order) return;
                        save.mutate({
                          id: city.id,
                          sort_order: next,
                          is_active: city.is_active,
                        });
                      }}
                      onKeyDown={(event) => {
                        if (event.key === "Enter") event.currentTarget.blur();
                      }}
                    />
                  </Td>
                  <Td>
                    <p className="font-medium">{city.name_ru}</p>
                    <p className="text-xs text-foreground-subtle">{city.name_kk}</p>
                  </Td>
                  <Td className="font-mono text-xs text-foreground-muted">
                    {city.slug}
                  </Td>
                  <Td>
                    <label className="flex cursor-pointer items-center gap-2.5 text-sm">
                      <input
                        type="checkbox"
                        className="size-4 accent-[var(--color-primary)]"
                        checked={city.is_active}
                        onChange={(event) =>
                          save.mutate({
                            id: city.id,
                            sort_order: city.sort_order,
                            is_active: event.target.checked,
                          })
                        }
                      />
                      <span
                        className={
                          city.is_active
                            ? "text-foreground"
                            : "text-foreground-subtle"
                        }
                      >
                        {city.is_active ? common("active") : common("hidden")}
                      </span>
                    </label>
                  </Td>
                </tr>
              ))}
            </tbody>
          )}
        </TableShell>
      )}
    </>
  );
}
