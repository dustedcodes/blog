---
name: illustrate
description: Generate or edit Dusted Codes page illustrations, the blog and social preview banner, or individual article banners in the site's ink and graphite style. Use for artwork, image exports and wiring the finished assets into the blog.
---

# Dusted Codes illustrations

Choose the destination first. The blog banner, article banner and Articles index illustration have different subjects and sizes.

| Destination | Reference and export |
| --- | --- |
| Page introduction, including the Articles index | [Page sketches](references/page-sketches.md) covers likeness, props, local edits and 1000 × 750 self-hosted WebP files. |
| Site-wide blog banner, README and default social preview | [Blog banner](references/banners.md#blog-banner) preserves the branding at exactly 1280 × 640. |
| A specific post and its social preview | [Article banner](references/banners.md#article-banner) illustrates the argument. **Never depict Dustin in an article banner**, including cameos, silhouettes or reflections. |

Read the relevant reference before drawing. For the evolution of a particular page, see the [original prompts by pass](references/original-prompts.md).

1. Inspect the actual images and relevant template or article. For edits, use the user's preferred version as the first input, even if a newer draft exists. Assign each additional reference a specific role. Keep private references and intermediate files outside the checkout.
2. Use the agent's available image generator with image references. Generate each scene separately. If generation is unavailable, report that limitation and supply the scene brief. Keep the exact prompt and input order for handoff.
3. Match the fine, tapered ink contours, soft graphite hatching and white space of the series. Keep silhouettes readable at thumbnail size, with darker focal details and paler backgrounds. For a local retouch, compare against the original and preserve unchanged areas by blending just the requested detail when necessary.
4. Inspect dimensions before export. Reframe or regenerate if necessary to avoid stretching. Check the final file at full size and at its display size. Give changed artwork a fresh descriptive filename without a version suffix so caches pick up the change.
5. When integrating, update the affected references and tests. Use the [preview workflow](../preview/SKILL.md) and run `./build.sh`. Keep CDN changes local. The repository's sync workflow publishes tracked files and deletes missing ones on pushes to master.
