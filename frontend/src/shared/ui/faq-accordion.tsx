"use client";

import * as Accordion from "@radix-ui/react-accordion";
import { Plus } from "lucide-react";

export interface FaqItem {
  id: string;
  question: string;
  answer: string;
}

/**
 * Collapsible question list.
 *
 * type="single" with collapsible lets any one answer be open, or none — which
 * matches how people actually read an FAQ, scanning questions and opening the
 * one that applies to them.
 */
export function FaqAccordion({ items }: { items: FaqItem[] }) {
  return (
    <Accordion.Root type="single" collapsible className="divide-y divide-border">
      {items.map((item) => (
        <Accordion.Item key={item.id} value={item.id}>
          <Accordion.Header>
            <Accordion.Trigger className="group flex w-full items-center justify-between gap-6 py-5 text-left transition-colors hover:text-primary">
              <span className="font-display text-lg md:text-xl">
                {item.question}
              </span>
              <Plus
                className="size-5 shrink-0 text-foreground-subtle transition-transform duration-300 group-data-[state=open]:rotate-45"
                aria-hidden="true"
              />
            </Accordion.Trigger>
          </Accordion.Header>

          <Accordion.Content
            // Radix exposes the measured height as a CSS variable, which is
            // what makes an animated open/close possible without JavaScript
            // measuring the element on every frame.
            className="overflow-hidden data-[state=closed]:animate-[accordion-up_250ms_ease] data-[state=open]:animate-[accordion-down_250ms_ease]"
          >
            <p className="pb-6 pr-12 leading-relaxed text-foreground-muted">
              {item.answer}
            </p>
          </Accordion.Content>
        </Accordion.Item>
      ))}
    </Accordion.Root>
  );
}
