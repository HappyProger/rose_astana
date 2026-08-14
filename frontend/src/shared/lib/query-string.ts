/**
 * Builds a URL from a path and a set of query parameters.
 *
 * Empty, null and undefined values are dropped rather than serialised as
 * `key=`, so a cleared filter disappears from the address bar instead of
 * leaving a trail of blank parameters behind.
 */
export function withQuery(
  pathname: string,
  params: Record<string, string | number | boolean | null | undefined>,
): string {
  const search = new URLSearchParams();

  for (const [key, value] of Object.entries(params)) {
    if (value !== null && value !== undefined && value !== "") {
      search.set(key, String(value));
    }
  }

  const queryString = search.toString();
  return queryString ? `${pathname}?${queryString}` : pathname;
}
