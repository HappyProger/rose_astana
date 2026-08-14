import type { SVGProps } from "react";

/**
 * Brand glyphs drawn inline.
 *
 * lucide-react v1 removed its brand icons, so these are reproduced here as
 * plain geometry in the same 24px stroke-based style as the rest of the icon
 * set. Keeping them local also means the social links do not depend on an
 * icon package's future decisions about trademarks.
 */

const base: SVGProps<SVGSVGElement> = {
  viewBox: "0 0 24 24",
  fill: "none",
  stroke: "currentColor",
  strokeWidth: 1.75,
  strokeLinecap: "round",
  strokeLinejoin: "round",
  "aria-hidden": true,
};

export function InstagramIcon(props: SVGProps<SVGSVGElement>) {
  return (
    <svg {...base} {...props}>
      <rect x="2.5" y="2.5" width="19" height="19" rx="5.5" />
      <circle cx="12" cy="12" r="4" />
      {/* The lens highlight is a filled dot rather than a stroked circle, so
          it stays visible at small sizes. */}
      <circle cx="17.6" cy="6.4" r="1.15" fill="currentColor" stroke="none" />
    </svg>
  );
}

export function TikTokIcon(props: SVGProps<SVGSVGElement>) {
  return (
    <svg {...base} {...props}>
      <path d="M15 3v9.6a3.9 3.9 0 1 1-3.2-3.84" />
      <path d="M15 3a4.8 4.8 0 0 0 4.6 4.5" />
    </svg>
  );
}

export function WhatsAppIcon(props: SVGProps<SVGSVGElement>) {
  return (
    <svg {...base} {...props}>
      <path d="M21 11.6a8.7 8.7 0 0 1-12.9 7.6L3 20.6l1.5-4.9A8.7 8.7 0 1 1 21 11.6Z" />
      <path d="M8.6 9.1c0 3.1 2.6 5.6 5.7 5.6l.9-1.6-2-1-.9.9a5 5 0 0 1-1.9-1.9l.9-.9-1-2-1.7.9Z" />
    </svg>
  );
}
