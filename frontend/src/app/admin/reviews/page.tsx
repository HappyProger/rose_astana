"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, EyeOff, Star } from "lucide-react";
import { useSearchParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { adminApi, adminList } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminReview, PaginationMeta } from "@/shared/api/types";
import {
  ConfirmDelete,
  dateTime,
  ErrorNotice,
  PageHeader,
} from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { cn } from "@/shared/lib/cn";
import { Badge, Card, CardBody, Skeleton } from "@/shared/ui/primitives";

const PER_PAGE = 20;

type Filter = "pending" | "approved" | "all";

export default function ReviewsPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.reviews");
  const common = useTranslations("admin.common");
  const { locale } = useAdminLocale();
  const searchParams = useSearchParams();

  // The dashboard links here with ?approved=false, so the moderation queue
  // opens directly on what needs attention.
  const [filter, setFilter] = useState<Filter>(
    searchParams.get("approved") === "false" ? "pending" : "pending",
  );
  const [page, setPage] = useState(1);

  const approvedParam =
    filter === "all" ? undefined : filter === "approved" ? true : false;

  const reviews = useQuery({
    queryKey: ["admin", "reviews", { filter, page }],
    queryFn: () =>
      adminList<AdminReview[]>("/admin/reviews", {
        query: { approved: approvedParam, page, per_page: PER_PAGE },
      }),
    placeholderData: keepPreviousData,
  });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ["admin", "reviews"] });
    // The dashboard shows a pending count that this changes.
    void queryClient.invalidateQueries({ queryKey: ["admin", "stats"] });
  };

  const setApproved = useMutation({
    mutationFn: ({ id, approved }: { id: string; approved: boolean }) =>
      adminApi.patch<AdminReview>(`/admin/reviews/${id}/approve`, {
        body: { is_approved: approved },
      }),
    onSuccess: (_review, variables) => {
      invalidate();
      toast.success(
        variables.approved ? t("publishedToast") : t("hiddenToast"),
      );
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : t("updateFailed"),
      ),
  });

  const remove = useMutation({
    mutationFn: (id: string) => adminApi.delete(`/admin/reviews/${id}`),
    onSuccess: () => {
      invalidate();
      toast.success(t("deleted"));
    },
    onError: () => toast.error(common("deleteFailed")),
  });

  const meta: PaginationMeta | undefined = reviews.data?.meta;
  const items = reviews.data?.data ?? [];

  return (
    <>
      <PageHeader
        title={t("title")}
        description={t("subtitle")}
      />

      <div className="mb-6 flex flex-wrap gap-2">
        {(
          [
            { value: "pending", label: t("tabPending") },
            { value: "approved", label: t("tabApproved") },
            { value: "all", label: t("tabAll") },
          ] as const
        ).map((tab) => (
          <button
            key={tab.value}
            type="button"
            aria-pressed={filter === tab.value}
            onClick={() => {
              setFilter(tab.value);
              setPage(1);
            }}
            className={cn(
              "rounded-[var(--radius-pill)] px-4 py-1.5 text-sm transition-colors",
              filter === tab.value
                ? "bg-primary text-primary-foreground"
                : "bg-surface-muted text-foreground-muted hover:text-foreground",
            )}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {reviews.isError && <ErrorNotice error={reviews.error} />}

      {reviews.isPending ? (
        <div className="space-y-4">
          {[0, 1, 2].map((index) => (
            <Skeleton key={index} className="h-36 w-full" />
          ))}
        </div>
      ) : items.length === 0 ? (
        <Card>
          <CardBody className="py-12 text-center text-foreground-subtle">
            {filter === "pending" ? t("noPending") : t("noResults")}
          </CardBody>
        </Card>
      ) : (
        <ul className="space-y-4">
          {items.map((review) => (
            <li key={review.id}>
              <Card>
                <CardBody className="space-y-3">
                  <div className="flex flex-wrap items-start justify-between gap-3">
                    <div>
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{review.author_name}</span>
                        <span
                          className="inline-flex items-center gap-0.5"
                          aria-label={t("ratingOf", { rating: review.rating })}
                        >
                          {Array.from({ length: 5 }, (_, index) => (
                            <Star
                              key={index}
                              className={cn(
                                "size-3.5",
                                index < review.rating
                                  ? "fill-accent text-accent"
                                  : "text-border-strong",
                              )}
                              aria-hidden="true"
                            />
                          ))}
                        </span>
                      </div>

                      <p className="mt-0.5 text-xs text-foreground-subtle">
                        {dateTime(review.created_at, locale)}
                        {review.product_name && ` · ${review.product_name}`}
                      </p>
                    </div>

                    <Badge tone={review.is_approved ? "success" : "warning"}>
                      {review.is_approved ? t("published") : t("onModeration")}
                    </Badge>
                  </div>

                  <p className="whitespace-pre-line text-sm leading-relaxed text-foreground-muted">
                    {review.body}
                  </p>

                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    {review.is_approved ? (
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={setApproved.isPending}
                        onClick={() =>
                          setApproved.mutate({ id: review.id, approved: false })
                        }
                      >
                        <EyeOff aria-hidden="true" />
                        {t("hide")}
                      </Button>
                    ) : (
                      <Button
                        size="sm"
                        disabled={setApproved.isPending}
                        onClick={() =>
                          setApproved.mutate({ id: review.id, approved: true })
                        }
                      >
                        <Check aria-hidden="true" />
                        {t("approve")}
                      </Button>
                    )}

                    <ConfirmDelete
                      onConfirm={() => remove.mutate(review.id)}
                      pending={remove.isPending && remove.variables === review.id}
                    />
                  </div>
                </CardBody>
              </Card>
            </li>
          ))}
        </ul>
      )}

      {meta && meta.total_pages > 1 && (
        <div className="mt-6 flex items-center justify-center gap-3">
          <Button
            variant="outline"
            size="sm"
            disabled={!meta.has_prev}
            onClick={() => setPage((current) => current - 1)}
          >
            {common("prev")}
          </Button>
          <span className="text-sm text-foreground-muted">
            {common("pageOf", { page: meta.page, pages: meta.total_pages })}
          </span>
          <Button
            variant="outline"
            size="sm"
            disabled={!meta.has_next}
            onClick={() => setPage((current) => current + 1)}
          >
            {common("next")}
          </Button>
        </div>
      )}
    </>
  );
}
