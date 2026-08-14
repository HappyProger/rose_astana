export interface LegalSection {
  heading: string;
  paragraphs: string[];
}

/**
 * Renders a legal document.
 *
 * Kept as structured data rather than a wall of markup so both documents share
 * one layout, and the reading measure stays narrow — legal text is only read
 * when someone needs it, and long lines make that worse.
 */
export function LegalDocument({
  title,
  sections,
  updatedLabel,
}: {
  title: string;
  sections: LegalSection[];
  updatedLabel: string;
}) {
  return (
    <div className="container-page py-16 md:py-24">
      <div className="mx-auto max-w-3xl">
        <h1 className="text-4xl md:text-5xl">{title}</h1>
        <p className="mt-3 text-sm text-foreground-subtle">{updatedLabel}</p>

        <div className="mt-12 space-y-10">
          {sections.map((section, index) => (
            <section key={section.heading} className="space-y-3">
              <h2 className="font-display text-2xl">
                <span className="mr-2 text-foreground-subtle">{index + 1}.</span>
                {section.heading}
              </h2>
              {section.paragraphs.map((paragraph, paragraphIndex) => (
                <p
                  key={paragraphIndex}
                  className="leading-relaxed text-foreground-muted"
                >
                  {paragraph}
                </p>
              ))}
            </section>
          ))}
        </div>
      </div>
    </div>
  );
}
