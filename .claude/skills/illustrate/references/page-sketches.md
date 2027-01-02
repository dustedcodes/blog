# Page illustrations

## Choosing a reference

Start with one recognisable activity or object. The tone is quiet and personal. Let the subject explain the page. The café notebook suggests writing, while the giraffe has a specific connection to the Giraffe project. A gopher at a typewriter felt too playful for the writing archive.

Attach the actual images from [the site assets](../../../../cmd/blog/dist/assets/images/) to the image generator. For a new portrait, use **Hire** and **About** together and specify the grooming. For a still life, start with **Articles**. For a small edit, start with the exact image being changed. The finished WebPs are sufficient for new work.

| Page and reference | What to carry forward |
| --- | --- |
| [Home](../../../../cmd/blog/dist/assets/images/dustin-desk-sketch-v4.webp) | Tousled waves with bright highlights and fuller, short stubble across the cheeks and jaw. Laptop, plant, cappuccino, pen and notebook. |
| [About](../../../../cmd/blog/dist/assets/images/dustin-london-sketch-v2.webp) | Clean-shaven, looking left, backpack and takeaway cup. Use the pale London skyline to judge background contrast. |
| [Hire](../../../../cmd/blog/dist/assets/images/dustin-board-sketch.webp) | Short goatee and light moustache. Rolled sleeves, marker and a whiteboard with clear arrows and empty boxes. |
| [Products](../../../../cmd/blog/dist/assets/images/dustin-products-sketch.webp) | Same character as Hire, opening a parcel. The winged envelope and newspaper stand for Msgdrop and .NET Ketchup. |
| [Open Source](../../../../cmd/blog/dist/assets/images/giraffe-octocat-sketch.webp) | Giraffe and Octocat-inspired mascot sharing a MacBook. Keep both silhouettes distinct and the Apple mark small. No people. |
| [Articles](../../../../cmd/blog/dist/assets/images/cafe-notebook-sketch.webp) | Unoccupied café table, coffee, open notebook and fountain pen. Handwritten marks and a small flowchart suggest a draft. No people or mascots. |

## Generating a matching sketch

Number the attachments in order and give each a job. A **style** reference supplies the drawing technique, a **likeness** reference supplies the face, and a **layout** reference supplies the pose, crop and props. A reference can serve more than one purpose. Remove unused instructions and fill in the brackets before sending.

```text
Draw a single landscape 4:3 editorial sketch for the [page] introduction.
Use image 1 for [style only / style and likeness]. Use image 2 for [role].
Scene: [one subject and action, where it sits in the frame, essential props].
Show [specific details]. Leave out [unwanted people, objects or scenery].

Match the series' fine, tapered black ink contours and soft silver graphite
shading. Use a few dark accents, paper-white highlights and light directional
hatching to describe volume. Keep distant details much paler than the subject.
Use an uncluttered composition with a silhouette that reads at 330 px wide.
Keep all important details inside the frame. Let the outer pencil strokes
fade naturally into a slim, pure white margin on all four sides.

Monochrome on opaque white. No hard frame, coloured or textured paper,
photographic rendering, heavy flat shadows, captions, legible writing,
watermarks, signature or extra logos.
```

**For a portrait**, add the following to the scene brief.

```text
Keep Dustin's youthful, slightly elongated oval face, strong dark eyebrows,
expressive almond-shaped eyes, straight nose, small black plug earring and
subtle asymmetric closed smile. Draw the dark swept-up hair in a few flowing
locks with white highlights, shorter at the sides. Facial hair: [choose one
reference]. Keep cheeks, forehead and under-eyes smooth. A hint of pencil
under the jaw and beside the nose is enough. Put most of the texture in the
hair, fabric and objects. Keep the whole hair silhouette in frame.
```

**For an empty scene**, name the focal objects and explicitly exclude people, hands, reflections and mascots. For example, try an empty window seat with a book left open on the cushion. Use the café sketch for linework and light only. Ask for indistinct marks if the scene contains handwriting.

**For a small edit**, attach the current sketch first. If another image supplies a detail such as the laptop logo, identify that detail explicitly.

```text
Edit image 1. Change only [detail and location]. Use image 2 only for [detail].
Preserve the composition, crop, expression, pose, props, background, line
weight, pencil shading and white margins everywhere else. Keep the original
4:3 framing. Return the complete illustration.
```

Compare the result with the input. If the likeness drifts, reattach the closest approved portrait. If the face looks older, remove skin texture and deep smile or eye lines. If the drawing looks too flat, taper the outlines and replace the hard grey shapes with pencil strokes. Change one thing at a time. Reuse the last good image if a revision changes unrelated details.

## Preparing the web asset

1. Keep the source and experiments outside the public asset directories. The originals for this set were opaque 1448 × 1086 PNGs. Check the crop before resizing. If the ratio differs, reframe the image first to avoid stretching it.
2. Export a 1000 × 750 WebP from the 4:3 source. Run this from the repository root, substituting the input and a fresh descriptive filename. Page images are cached for months, so use a new URL when an image changes.

   ```sh
   cwebp -q 89 -m 6 -resize 1000 750 -metadata none sketch.png \
     -o cmd/blog/dist/assets/images/example-sketch.webp
   ```

   The portraits and Open Source used quality 89. The café used 87. Check fine lines after compression.
3. Serve the file from `/images/example-sketch.webp` on the site itself. Follow [the archive template](../../../../cmd/blog/dist/templates/pages/blog.html) and give the scene concise alt text. The [intro image styles](../../../../cmd/blog/css/input.tw.css) use a 4:3 box, `mix-blend-multiply` and `brightness(1.02)` so the white edges disappear against the warm page. Avoid baking the page colour into the drawing.
4. Update the expected image paths in [handler tests](../../../../cmd/blog/web/handler_test.go) and [integration tests](../../../../cmd/blog/main_test.go). Include a newly illustrated page in the integration check that fetches each local image. Follow [the design checks](../../../../docs/DESIGN.md#checking-a-design-change). At phone width inspect the stacked image. At 768px and 1280px check the side-by-side layout. Look for a visible white rectangle, clipped edges, broken fingers or props, and detail lost at small sizes.
