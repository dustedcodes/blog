# Banners

Paths are relative to the repository root. Read the destination section and the export checks. The [banner prompts](banner-prompts.md) show the exact references and briefs for both formats.

## Blog banner

Attach the [restored London portrait](../../../../cmd/blog/dist/assets/images/dustin-london.webp) first for Dustin’s likeness and graphite technique. Use the banner linked at the top of `README.md` for its composition. Keep the riverside café, laptop and coffee, with the London skyline in paler pencil. Generate the scene with blank sky in the upper left, then add the branding separately.

Keep the full **1280 × 640** frame. Leave the upper left clear for the [site branding](../../../../cmd/blog/dist/templates/components/branding.html). Render the site's SVG to the left of uppercase **Dusted Codes** in Nunito Sans 900. Place “PROGRAMMING, COFFEE AND INDIE HACKING” beneath the whole row. Use the [homepage](../../../../cmd/blog/dist/templates/pages/index.html) label with its [CSS](../../../../cmd/blog/css/input.tw.css) for Inconsolata 500 and 0.1em tracking. Set the banner tagline in light grey (`ink-4`, `#8c8a87`). Load the bundled fonts before capturing the lettering. Check legibility at social card size.

For integration, save a JPEG under `cdn/images/general/`. Update the README image, `defaultOGImage*` in `cmd/blog/web/helpers.go` and the site preview assertions in `cmd/blog/web/handler_test.go` and `cmd/blog/main_test.go`. Check the homepage preview.

## Article banner

Find the newest published post by the date in `cmd/blog/dist/articles/YYYY_MM_DD-slug.md` when asked for the latest. Read the title, argument and conclusion. Choose one concrete scene that conveys the idea without repeating the headline. Follow the author exclusion in [the skill](../SKILL.md). Use the [café sketch](../../../../cmd/blog/dist/assets/images/cafe-notebook-sketch.webp) for technique only. Avoid portrait references. Explicitly exclude people when the scene works without them.

Preserve the existing aspect ratio for a replacement. Recent posts use **1344 × 756** JPEGs. Keep the key action near the centre with space for social crops. Omit branding and text unless specifically requested.

For white-background pencil illustrations, use an inline `<img class="sketch">` with dimensions and alt text. This blends white into the paper and softens strokes along all four edges. Check the result against the actual page background at mobile and desktop widths. Leave the class off photographs and screenshots.

For integration, use [new-post image metadata](../../new-post/SKILL.md#4-images). Set all five image fields from the finished file, update the inline image URL and write accurate alt text. Keep the post body and publication date intact. Check the rendered article and its social card and feed enclosure. Posts with incomplete image metadata use the Articles index sketch. When changing that sketch, update the fallback in `articleImage` in `cmd/blog/web/helpers.go` and its tests.

## Export and verify

Inspect source dimensions and framing first. For a matching ratio use ImageMagick from the repository root, with the desired dimensions and destination in place of the example arguments.

```sh
magick identify "$source"
magick "$source" -background white -alpha remove -alpha off -resize "$dimensions" -strip -sampling-factor 4:4:4 -quality 93 "$out"
magick identify -format '%wx%h\n' "$out"
wc -c < "$out"
file -b --mime-type "$out"
```

Verify that the final size is exact. Examine the edges, faces, hands, fine lines and lettering. Compare the JPEG byte count with any enclosure length. In local development check the rewritten `/cdn/` URLs. In production HTML and feeds expect the configured CDN origin.
