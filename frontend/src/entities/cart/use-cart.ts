"use client";

import {
  useMutation,
  useQuery,
  useQueryClient,
  type UseMutationOptions,
} from "@tanstack/react-query";
import { useLocale } from "next-intl";

import { apiDelete, apiPost, apiPut, ApiError } from "@/shared/api/client";
import type { Cart } from "@/shared/api/types";

export const cartKey = (locale: string) => ["cart", locale] as const;

/**
 * The visitor's cart.
 *
 * The cart is server-side state keyed by an httpOnly cookie, so it is read
 * through the API rather than mirrored into a client store. That keeps one
 * source of truth: a price change or a sold-out item is reflected the next
 * time the cart is read, which local state would silently miss.
 */
export function useCart() {
  const locale = useLocale();

  return useQuery({
    queryKey: cartKey(locale),
    queryFn: () => fetchCart(locale),
    // The cart is small and its accuracy matters more than its request count.
    staleTime: 0,
  });
}

async function fetchCart(locale: string): Promise<Cart> {
  const response = await fetch(
    `${process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1"}/cart?lang=${locale}`,
    { credentials: "include", headers: { Accept: "application/json" } },
  );

  if (!response.ok) {
    throw new ApiError(response.status, {
      code: "internal_error",
      message: "Failed to load the cart",
    });
  }

  const body = (await response.json()) as { data: Cart };
  return body.data;
}

/**
 * Shared mutation wiring: every cart write returns the updated cart, so the
 * cache is replaced with the server's answer instead of being invalidated and
 * refetched. That removes a round trip and, more importantly, removes the
 * window where the badge and the page disagree.
 */
function useCartMutation<TVariables>(
  mutationFn: (variables: TVariables, locale: string) => Promise<Cart>,
  options?: Omit<UseMutationOptions<Cart, Error, TVariables>, "mutationFn">,
) {
  const locale = useLocale();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (variables: TVariables) => mutationFn(variables, locale),
    ...options,
    // Forwarded with a rest spread rather than named parameters so this stays
    // correct if TanStack Query adds another callback argument.
    onSuccess: (...args) => {
      queryClient.setQueryData(cartKey(locale), args[0]);
      options?.onSuccess?.(...args);
    },
  });
}

export function useAddToCart(
  options?: Omit<
    UseMutationOptions<Cart, Error, { productId: string; quantity: number }>,
    "mutationFn"
  >,
) {
  return useCartMutation(
    ({ productId, quantity }, locale) =>
      apiPost<Cart>("/cart/items", {
        locale,
        body: { product_id: productId, quantity },
      }),
    options,
  );
}

export function useUpdateCartItem(
  options?: Omit<
    UseMutationOptions<Cart, Error, { productId: string; quantity: number }>,
    "mutationFn"
  >,
) {
  return useCartMutation(
    ({ productId, quantity }, locale) =>
      apiPut<Cart>(`/cart/items/${productId}`, { locale, body: { quantity } }),
    options,
  );
}

export function useRemoveCartItem(
  options?: Omit<UseMutationOptions<Cart, Error, string>, "mutationFn">,
) {
  return useCartMutation(
    (productId, locale) =>
      apiDelete<Cart>(`/cart/items/${productId}`, { locale }),
    options,
  );
}

/**
 * Assembled bouquets have their own endpoints.
 *
 * A bouquet id sent to a product route would match no row and quietly do
 * nothing, so the two kinds are kept apart rather than sharing a path with a
 * polymorphic id.
 */
export function useUpdateCartBouquet(
  options?: Omit<
    UseMutationOptions<Cart, Error, { bouquetId: string; quantity: number }>,
    "mutationFn"
  >,
) {
  return useCartMutation(
    ({ bouquetId, quantity }, locale) =>
      apiPut<Cart>(`/cart/bouquets/${bouquetId}`, { locale, body: { quantity } }),
    options,
  );
}

export function useRemoveCartBouquet(
  options?: Omit<UseMutationOptions<Cart, Error, string>, "mutationFn">,
) {
  return useCartMutation(
    (bouquetId, locale) => apiDelete<Cart>(`/cart/bouquets/${bouquetId}`, { locale }),
    options,
  );
}

export function useClearCart() {
  const locale = useLocale();
  const queryClient = useQueryClient();

  return useMutation({
    // This endpoint answers 204 rather than returning the cart, so the cache
    // is reset to a known-empty value instead of being replaced by a response.
    mutationFn: () => apiDelete("/cart", { locale }),
    onSuccess: () => {
      queryClient.setQueryData<Cart>(cartKey(locale), {
        items: [],
        subtotal: 0,
        item_count: 0,
        has_unavailable: false,
      });
    },
  });
}
