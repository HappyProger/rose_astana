"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useTranslations } from "next-intl";
import { useMemo } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { ApiError, apiPost } from "@/shared/api/client";
import type { AuthResponse } from "@/shared/api/types";
import { Button } from "@/shared/ui/button";
import { Field, Input } from "@/shared/ui/input";

import { useAuthStore } from "./store";

function buildSchema(v: (key: string) => string) {
  return z.object({
    email: z.email(v("emailInvalid")),
    password: z.string().min(1, v("passwordRequired")),
  });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

export function LoginForm() {
  const t = useTranslations("admin.login");
  const validation = useTranslations("admin.validation");
  const setSession = useAuthStore((state) => state.setSession);

  const schema = useMemo(
    () => buildSchema(validation as (key: string) => string),
    [validation],
  );

  const {
    register,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { email: "", password: "" },
  });

  const signIn = useMutation({
    mutationFn: (values: FormValues) =>
      apiPost<AuthResponse>("/auth/login", { body: values }),

    onSuccess: (session) => setSession(session.access_token, session.user),

    onError: (error) => {
      // The API answers identically for an unknown address and a wrong
      // password, and so does this: naming which one was wrong would let
      // anyone test whether a given email has an account here.
      const message =
        error instanceof ApiError && error.code === "unauthorized"
          ? t("invalidCredentials")
          : t("loginFailed");

      setError("password", { message });
    },
  });

  return (
    <div className="flex min-h-dvh items-center justify-center bg-background p-6">
      <div className="w-full max-w-sm">
        <div className="mb-8 text-center">
          <span className="font-display text-3xl text-primary">Gulder</span>
          <h1 className="mt-4 font-display text-2xl">{t("welcome")}</h1>
          <p className="mt-1 text-sm text-foreground-muted">{t("forStaff")}</p>
        </div>

        <form
          onSubmit={handleSubmit((values) => signIn.mutate(values))}
          className="space-y-4 rounded-[var(--radius-card)] border border-border bg-surface p-6 shadow-[var(--shadow-soft)]"
          noValidate
        >
          <Field label={t("email")} htmlFor="email" error={errors.email?.message}>
            <Input
              id="email"
              type="email"
              autoComplete="username"
              autoFocus
              invalid={!!errors.email}
              {...register("email")}
            />
          </Field>

          <Field
            label={t("password")}
            htmlFor="password"
            error={errors.password?.message}
          >
            <Input
              id="password"
              type="password"
              autoComplete="current-password"
              invalid={!!errors.password}
              {...register("password")}
            />
          </Field>

          <Button type="submit" block size="lg" disabled={signIn.isPending}>
            {signIn.isPending && (
              <Loader2 className="animate-spin" aria-hidden="true" />
            )}
            {signIn.isPending ? t("signingIn") : t("signIn")}
          </Button>
        </form>
      </div>
    </div>
  );
}