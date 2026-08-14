"use client";

import { motion } from "motion/react";
import type { ReactNode } from "react";

/**
 * Fades and lifts its children into view once, when they are first scrolled to.
 *
 * The movement is deliberately small — 16px over a third of a second. On a
 * boutique site the animation should register as the page settling, not as an
 * effect; anything larger reads as a template.
 *
 * `whileInView` with `once` means no observer stays attached after the element
 * has appeared, and the reduced-motion rule in globals.css collapses the
 * duration to nothing for visitors who ask for that.
 */
export function Reveal({
  children,
  delay = 0,
  className,
}: {
  children: ReactNode;
  /** Stagger for items in a grid, in seconds. */
  delay?: number;
  className?: string;
}) {
  return (
    <motion.div
      className={className}
      initial={{ opacity: 0, y: 16 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, amount: 0.15 }}
      transition={{
        duration: 0.5,
        delay,
        ease: [0.22, 1, 0.36, 1],
      }}
    >
      {children}
    </motion.div>
  );
}
