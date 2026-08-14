"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Pencil, Plus, Send } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";

import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminBotSubscriber } from "@/shared/api/types";
import {
  ConfirmDelete,
  ErrorNotice,
  PageHeader,
  TableShell,
  TableSkeleton,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

import { BotSubscriberForm } from "./bot-subscriber-form";

export default function BotSubscribersPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.botSubscribers");
  const common = useTranslations("admin.common");
  const [editing, setEditing] = useState<AdminBotSubscriber | null>(null);
  const [creating, setCreating] = useState(false);

  const subscribers = useQuery({
    queryKey: ["admin", "bot-subscribers"],
    queryFn: () =>
      adminApi.get<AdminBotSubscriber[]>("/admin/bot-subscribers"),
  });

  const remove = useMutation({
    mutationFn: (id: number) => adminApi.delete(`/admin/bot-subscribers/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: ["admin", "bot-subscribers"],
      });
      toast.success(t("deleted"));
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : common("deleteFailed"),
      ),
  });

  const openEdit = (subscriber: AdminBotSubscriber) => {
    setCreating(false);
    setEditing(subscriber);
  };

  const openCreate = () => {
    setEditing(null);
    setCreating(true);
  };

  const close = () => {
    setEditing(null);
    setCreating(false);
  };

  const formOpen = creating || !!editing;

  return (
    <>
      <PageHeader
        title={t("title")}
        description={t("subtitle")}
        action={
          <Button onClick={openCreate}>
            <Plus aria-hidden="true" />
            {t("new")}
          </Button>
        }
      />

      {subscribers.isError && <ErrorNotice error={subscribers.error} />}

      <div className={formOpen ? "grid gap-6 xl:grid-cols-[1fr_24rem]" : ""}>
        <div>
          {subscribers.isPending ? (
            <TableSkeleton rows={5} cols={5} />
          ) : subscribers.data?.length === 0 ? (
            <Card>
              <CardBody className="py-12 text-center text-foreground-muted">
                <Send
                  className="mx-auto mb-2 size-6 text-foreground-subtle"
                  aria-hidden="true"
                />
                {t("empty")}
              </CardBody>
            </Card>
          ) : (
            <TableShell>
              <thead>
                <tr>
                  <Th>{t("colChat")}</Th>
                  <Th>{t("colEvents")}</Th>
                  <Th>{t("colKind")}</Th>
                  <Th>{t("colStatus")}</Th>
                  <Th className="w-28" />
                </tr>
              </thead>

              <tbody>
                {subscribers.data?.map((subscriber) => (
                  <tr
                    key={subscriber.id}
                    className="transition-colors hover:bg-surface-muted/50"
                  >
                    <Td>
                      <p className="font-medium">
                        {subscriber.name || subscriber.chat_id}
                      </p>
                      <p className="text-xs font-mono text-foreground-subtle">
                        {subscriber.chat_id}
                      </p>
                    </Td>
                    <Td>
                      {subscriber.events.length === 0 ? (
                        <span className="text-xs text-foreground-subtle">
                          —
                        </span>
                      ) : (
                        <div className="flex flex-wrap gap-1">
                          {subscriber.events.map((event) => (
                            <Badge key={event} tone="primary">
                              {t(`event${eventToKey(event)}`)}
                            </Badge>
                          ))}
                        </div>
                      )}
                    </Td>
                    <Td className="text-xs text-foreground-muted">
                      {t(`kind${subscriber.kind === "user" ? "User" : "Group"}`)}
                    </Td>
                    <Td>
<Badge tone={subscriber.active ? "success" : "neutral"}>
  {subscriber.active ? common("active") : common("hidden")}
</Badge>
                    </Td>
                    <Td>
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={common("edit")}
                          onClick={() => openEdit(subscriber)}
                        >
                          <Pencil aria-hidden="true" />
                        </Button>
                        <ConfirmDelete
                          onConfirm={() => remove.mutate(subscriber.id)}
                          pending={
                            remove.isPending &&
                            remove.variables === subscriber.id
                          }
                        />
                      </div>
                    </Td>
                  </tr>
                ))}
              </tbody>
            </TableShell>
          )}
        </div>

        {formOpen && (
          <BotSubscriberForm subscriber={editing} onClose={close} />
        )}
      </div>
    </>
  );
}

// new_order → NewOrder, order_status_changed → StatusChanged — the flat
// translation keys in admin.botSubscribers.events*.
function eventToKey(event: string): string {
  switch (event) {
    case "new_order":
      return "NewOrder";
    case "order_status_changed":
      return "StatusChanged";
    default:
      return event;
  }
}