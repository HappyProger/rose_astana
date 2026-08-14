import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

/**
 * Merges class names, letting later Tailwind utilities win over earlier ones.
 *
 * Plain string concatenation would leave both `px-4` and `px-8` in the class
 * list and let CSS source order decide, which makes a component's `className`
 * prop unreliable for overriding its own defaults.
 */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
