# Dusted Codes design guidelines

Dusted Codes is Dustin’s personal site for articles, products and open source work. Keep the feel of a printed page with warm paper, charcoal type and hand-drawn illustrations. Use spacing, type weight and fine rules to separate sections. Give the writing room and make it easy to find the latest articles.

To draw another illustration, [choose a reference](#choosing-a-reference), [copy the sketch prompt](#generating-a-matching-sketch) and [export the WebP](#preparing-the-web-asset). The [original prompts](#original-inputs-and-prompts) document how the series developed.

## Brand and navigation

- Place the logo to the left of **Dusted Codes**. Keep both words together on one line in uppercase Nunito Sans at weight 900. The entire [wordmark](../cmd/blog/dist/templates/components/branding.html) links home.
- Keep [main navigation](../cmd/blog/dist/templates/components/nav.html) visible, uppercase and bold. Apply uppercase in CSS so the underlying link text retains its natural casing.
- Place the wordmark on the left and navigation on the right at `md` and above. On smaller screens, centre the wordmark above the links and let them wrap when necessary. Separate the header from the page with a fine rule.

## Colour

Use the named colours in the [Tailwind theme](../cmd/blog/css/input.tw.css). The warm charcoal gives headings more contrast than body copy without the harshness of pure black.

| Role | Theme colour | Hex |
| --- | --- | --- |
| Paper background | `paper` | `#f7f6f4` |
| Logo and headings | `heading` | `#343331` |
| Wordmark lettering, article text, navigation and inline links | `ink-7` | `#3f3e3c` |
| General body copy and labels | `ink-6` | `#575654` |
| Secondary metadata | `ink-5` | `#71706d` |
| Header, footer and section rules | `ink-2` | `#c5c3be` |
| Dividers between article rows | `ink-1` | `#e3e0db` |
| Dark accent for small labels, inline code, hover and focus states, small indicators | `roast` | `#a04815` |
| Light accent for link underlines, callout and quote edges, text selection | `crema` | `#dfa466` |

Keep the interface predominantly monochrome. The two coffee accents mark small details, underlines and hover or focus states. Keep headings, body copy and the wordmark charcoal, and rules grey. `roast` has enough contrast for text on `paper`, `ink-0` and `ink-1`. `crema` doesn’t, so never use it for text or as the only sign of a state. Underline links within sentences with `crema` and switch both text and underline to `roast` on hover. Give standalone links that lead to another page or section, such as **All articles →**, the `.nav-link` style instead: medium-weight `ink-7` text without an underline, turning `roast` on hover. The Msgdrop, .NET Ketchup and Giraffe logos always keep their original colours. Use a charcoal GitHub mark for projects without a logo of their own. Article photography, diagrams and syntax highlighting can retain meaningful colour.

## Typography

Use sans-serif type throughout, with monospace for code and short labels. Avoid serif faces. Keep headings in natural case outside the brand, navigation and small labels.

| Role | Family | Weight |
| --- | --- | --- |
| Wordmark | Nunito Sans (`font-display`) | 900 |
| Main navigation | Nunito Sans (`font-display`) | 700 |
| Intro, portfolio and article titles | Inter (`font-heading`) | 800 |
| Section headings, recent article titles and service names | Inter (`font-heading`) | 700 |
| Body copy | Inter (`font-sans`) | 400 |
| Code, short labels and recent article dates | Inconsolata (`font-mono`) | 400 |

Use tight tracking and balanced wrapping for prominent titles. Their size scales with `clamp(2.25rem, 5vw, 3.5rem)`. Use the shared heading styles for the remaining levels.

Headings share the Inter font files with body copy. The `font-heading` theme token follows `font-sans`.

## Layout and content

The [shared page layout](../cmd/blog/dist/templates/pages/_page.html) centres content within `60rem`. Start with a single column. At `md` (768px), illustrated introductions use two equal columns and story or project rows use a one-third / two-thirds split.

| Page | What to prioritise |
| --- | --- |
| Home | Lead with a short first-person introduction, an illustration and links to About and Hire. Show up to three recent articles from the archive, newest first, then **Featured products** with text links to Msgdrop and .NET Ketchup on the Products page, without their logos. Omit the recent section when there are no articles. |
| About | Pair the introduction with a personal scene. Break the story into short sections with headings beside the prose on wider screens. |
| Hire | Put contact details near the top. Keep services easy to scan with numbered, keyboard-operable `details` and `summary` rows and clear plus/minus indicators. |
| Products and Open Source | Place each project’s logo to the left of its name, centred vertically, with the short description and link below. Put the longer explanation alongside them on wide screens, with any further links below the group on the left to balance the two columns. On small screens those links follow the explanation. |
| Articles (`/blog`) | Follow the illustrated introduction with links to each year. Reuse the homepage’s [dated article rows](../cmd/blog/dist/templates/components/post-list.html), grouped by year, newest first. |
| Tags | Use a compact text header with a link back to Articles. Show dated rows, newest first, with related tags below each title. |
| Not found | Keep the shared header and footer. Pair a short message and links to Home and Articles with the line-drawn 404 illustration. |

### Article reading

- Centre the uppercase monospace publication date above the title. Give the title a line height of `1.3` so long lines have room to wrap.
- Centre the linked tags below the title. Use a background change on hover and keep tags free of underlines. Left-align the body and leave the right edge ragged.
- End with a sharing section in the same column as the body. Pair the heading with a back-to-top link and place the monochrome sharing icons below a fine rule.
- Limit the reading column to `65ch`. This is a width relative to the font’s zero glyph, not a fixed character count. Use `1.125rem` body text and a line height of `1.75` for paragraphs and list items.
- Use descriptive `##` headings for major sections and `###` for subsections. The [article template](../cmd/blog/dist/templates/pages/article.html) builds **On this page** from second-level headings with IDs, leaving out an article’s own “Table of contents” heading. Keep those IDs stable so existing links continue to work.
- Show the sticky right-hand contents list at `lg` (1024px) and above when at least two headings qualify. Keep the article readable without JavaScript and on smaller screens.
- Keep media within the column. Allow wide tables and code samples to scroll locally so the page itself stays within the viewport.

### Shared components

- Use `.intro` for illustrated introductions. Put the label, heading and copy in the first child and the image in the second. Use `.page-header` with a short `.label`, a `.page-title` and an optional introduction for text-only listings.
- Use `.alert`, with its warning icon, for short notices on pages. Use `<div class="tip">` for callouts in articles.
- Use `.project-logo` for project marks and `.tags` for tag lists.
- Let the shared layout set the gap above the footer. Don't add a bottom margin to the last section of a page.

## Illustration and voice

Write in Dustin’s voice, in the first person. Mention coffee where it fits naturally, such as catching up on community news or meeting to discuss a project. Keep those touches occasional.

### Choosing a reference

Start with one recognisable activity or object. The tone is quiet and personal. Let the subject explain the page. The café notebook suggests writing, while the giraffe has a specific connection to the Giraffe project. A gopher at a typewriter felt too playful for the writing archive.

Attach the actual images from [the site assets](../cmd/blog/dist/assets/images/) to the image generator. For a new portrait, use **Hire** and **About** together and specify the grooming. For a still life, start with **Articles**. For a small edit, start with the exact image being changed. The finished WebPs are sufficient for new work.

| Page and reference | What to carry forward |
| --- | --- |
| [Home](../cmd/blog/dist/assets/images/dustin-desk-sketch-v2.webp) | Neater swept hair and short, even stubble over the full jaw and cheeks. Laptop, plant, cappuccino, pen and notebook. |
| [About](../cmd/blog/dist/assets/images/dustin-london-sketch-v2.webp) | Clean-shaven, looking left, backpack and takeaway cup. Use the pale London skyline to judge background contrast. |
| [Hire](../cmd/blog/dist/assets/images/dustin-board-sketch.webp) | Short goatee and light moustache. Rolled sleeves, marker and a whiteboard with clear arrows and empty boxes. |
| [Products](../cmd/blog/dist/assets/images/dustin-products-sketch.webp) | Same character as Hire, opening a parcel. The winged envelope and newspaper stand for Msgdrop and .NET Ketchup. |
| [Open Source](../cmd/blog/dist/assets/images/giraffe-octocat-sketch.webp) | Giraffe and Octocat-inspired mascot sharing a MacBook. Keep both silhouettes distinct and the Apple mark small. No people. |
| [Articles](../cmd/blog/dist/assets/images/cafe-notebook-sketch.webp) | Unoccupied café table, coffee, open notebook and fountain pen. Handwritten marks and a small flowchart suggest a draft. No people or mascots. |

### Generating a matching sketch

Use the built-in image generator. Generate one scene per request. Number the attachments in order and give each a job. A **style** reference supplies the drawing technique, a **likeness** reference supplies the face, and a **layout** reference supplies the pose, crop and props. A reference can serve more than one purpose. Remove unused instructions and fill in the brackets before sending.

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

### Preparing the web asset

1. Keep the source and experiments outside the public asset directories. The originals for this set were opaque 1448 × 1086 PNGs. Check the crop before resizing. If the ratio differs, reframe the image first to avoid stretching it.
2. Export a 1000 × 750 WebP from the 4:3 source. Run this from the repository root, substituting the input and a fresh descriptive filename. Page images are cached for months, so use a new URL when an image changes.

   ```sh
   cwebp -q 89 -m 6 -resize 1000 750 -metadata none sketch.png \
     -o cmd/blog/dist/assets/images/example-sketch.webp
   ```

   The portraits and Open Source used quality 89. The café used 87. Check fine lines after compression.
3. Serve the file from `/images/example-sketch.webp` on the site itself. Follow [the archive template](../cmd/blog/dist/templates/pages/blog.html) and give the scene concise alt text. The [intro image styles](../cmd/blog/css/input.tw.css) use a 4:3 box, `mix-blend-multiply` and `brightness(1.02)` so the white edges disappear against the warm page. Avoid baking the page colour into the drawing.
4. Update the expected image paths in [handler tests](../cmd/blog/web/handler_test.go) and [integration tests](../cmd/blog/main_test.go). Include a newly illustrated page in the integration check that fetches each local image. Follow [the design checks](#checking-a-design-change) below. At phone width inspect the stacked image. At 768px and 1280px check the side-by-side layout. Look for a visible white rectangle, clipped edges, broken fingers or props, and detail lost at small sizes.

### Original inputs and prompts

These are the prompts used with the built-in image generator, grouped by pass and reflowed for readability. Where there is a shared prompt, append **one** page block and generate that scene separately. The image numbers refer to attachment order within each pass. No seed or model version was pinned. Expect variations.

For new work, start with the [matching sketch prompt](#generating-a-matching-sketch). The early passes explain how the likeness and style were developed. The later passes show how to build on an approved drawing. Private photos and intermediate drafts are unnecessary if you attach the current page references.

The original portrait inputs were numbered `dustin-1.jpeg` through `dustin-12.jpeg`. Photo 12 supplied Dustin’s smile. Photos 10 and 9 guided his hair and proportions. The other nine illustrations supplied secondary angles and hair shapes. They were combined into one 3 × 3 reference sheet with rows (1, 2, 3), (4, 5, 6) and (7, 8, 11), so the photos, sheet and scene fit in five attachments. When sources disagree, use the photographs for likeness. Exclude everyone else and all incidental surroundings.

The earlier [desk](../cmd/blog/dist/assets/images/dustin-desk.webp), [whiteboard](../cmd/blog/dist/assets/images/dustin-board.webp) and [London](../cmd/blog/dist/assets/images/dustin-london.webp) drawings illustrate the original compositions. Use the desk drawing to see where the gentler pencil shading came from. Use the six approved sketches above for the current likeness and style.

Keep personal source files local. Only the finished site artwork belongs under `cmd/blog/dist/assets/images/`. The [CDN workflow](../.github/workflows/cdn-sync.yml) publishes tracked media under `cdn/`. The twelve original filenames are ignored to prevent accidental staging. Keep future private references outside the repository.

<details>
<summary>1. Portrait studies for About and Hire</summary>

Attach photos 12, 10 and 9, then the nine-portrait sheet, then the older London or whiteboard scene as the layout reference. These first studies made the faces too realistic and the London portrait looked older than intended.

**Shared prompt**

```text
Use case: identity-preserve. Redraw a monochrome editorial pencil illustration for a
personal website. Landscape 4:3. Highest priority: an accurate, recognisable portrait
of the real adult man in the FIRST THREE photos (12, 10, 9). Use the smiling man's
actual face from photo 12, subtly tilted, with the hair and proportions in 10 and 9.
Study his natural facial asymmetry, longish oval face, thick straight dark eyebrows
with a slight peak, deep-set eyes, defined straight nose, understated crooked
closed-mouth smile, slight moustache and distinctive closely trimmed darker short
goatee covering chin and under lower lip, very light jaw stubble, small black plug
earring and thick brown hair swept upwards loosely, shorter sides. Preserve his real
age, natural build and face shape. The fourth image's nine colour or grayscale
stylised portraits are supplementary angle and hair references ONLY. Defer to the real
photographs wherever they differ. No beautifying, generic model face or exaggerated
muscles. The very LAST black-and-white scene is the edit target for composition,
wardrobe and drawing technique ONLY. Completely replace that drawing's incorrect face
with the man from the photos, seamlessly drawn by the same artist. Crisp expressive
dark graphite contours, finely hatched tonal modelling, white highlights, pure
grayscale on white. Preserve the soft, irregular sketch edges dissolving to pure white
on all four margins, with head and hair fully inside the frame. A single finished
drawing. No children or other people, phones, mirrors, text, logos or signature.
```

**About**

```text
About me. Keep the waist-up central figure in a simple T-shirt with backpack straps,
holding his takeaway coffee, looking slightly towards the left with that warm smile.
Preserve the inviting café on the left and the Thames, bridge and distant Westminster
clock tower on the right, drawn lighter to keep focus on his face.
```

**Hire**

```text
Hire me. Keep the adult man at right in a light button-down with rolled sleeves,
turning to meet our eyes over his shoulder with that friendly slight smile. His raised
hand holds a marker naturally to the whiteboard on the left, sketching a system of
simple empty rectangular boxes joined by a few clear arrows. Keep the board ledge,
spare marker and eraser. No lettering.
```

</details>

<details>
<summary>2. Simplified ink versions of About and Hire</summary>

Attach the corresponding study from pass 1 first, followed by photos 12, 10 and 9 and the sheet. This pass established the younger expression. Its flat shadows were softened in the next pass.

**Shared prompt**

```text
Use case: style-transfer. Draw a fresh, unmistakably stylised 2D editorial cartoon for
a personal blog. Landscape 4:3, monochrome. Image 1 is the layout to redraw from
scratch. Its pencil realism and aged face are wrong. Use images 2, 3, 4 (the photos of
the adult man) and image 5 (the grid of his stylised portraits) to capture his
likeness. Use the smile of the adult in image 2, his real features simplified into a
youthful, appealing illustrated character as in the grid.
Art direction: modern Franco-Belgian comic book, elegant flowing ink outlines of
varied width, bold graphic silhouettes, sparing flat pale grey and medium grey shadow
shapes with large white spaces. Strong shape language and personality. Hand-drawn,
charming, clear at thumbnail size. Keep the entire drawing on pure white, open
vignette with a little clean white space around every edge, no frame. No photographic
shading, gradients, pencil hatching, texture or realistic anatomy rendering.
Make him look like a young adult around 30, fresh, relaxed and bright-eyed. Smooth
white cheeks, clean forehead and under-eyes with NO crease lines, eye bags, grooves,
smile lines or stippling. Slightly elongated oval face, strong straight eyebrows,
expressive dark almond eyes, defined straight nose, subtle asymmetric closed-mouth
smile, small neatly shaped short goatee just on the chin, faint suggestion of a
moustache, small black plug earring. Voluminous dark swept-up hair drawn as a handful
of graphic curved shapes with white accents, short sides. Natural slim adult
proportions. Keep his whole hair silhouette within the page. Only one adult character,
no children, phones, lettering, captions, logos or watermarks.
```

**About**

```text
About page. It's especially important that he looks much younger than the first image.
Give him the easy smile and smooth face of the man in the photos. Waist-up, centred,
glancing left, casual T-shirt, backpack, takeaway coffee in hand. Simplify the scenery
into a few playful lighter ink shapes: awning and café table to the left, river,
Westminster bridge with a tiny double-decker bus and Elizabeth Tower on the right.
Keep the focus on the character.
```

**Hire**

```text
Hire page. Character on right, glancing back at us over his shoulder with a confident
easy smile, in a white button-down with rolled sleeves. Raised hand drawing with a
black marker on the whiteboard to the left. A simple diagram of empty boxes connected
by clean arrows, a ledge and spare marker. Keep the action clear and the background
airy.
```

</details>

<details>
<summary>3. The approved balance of ink and pencil</summary>

Attach the corresponding ink drawing from pass 2 and the original pencil drawing of Dustin at his desk. This produced the final Hire drawing and the first London sketch.

**Shared prompt**

```text
Use case: style-transfer. Redraw Image 1, the ink cartoon, in a style exactly halfway
between its clean graphic character illustration and Image 2's soft hand-drawn pencil
illustration of a man at a laptop. One standalone 4:3 landscape image for a personal
website. Use Image 1 as the subject, face, pose, wardrobe and composition. Use Image 2
ONLY for drawing technique; exclude the laptop, desk and all objects in Image 2.
The result should look like a beautiful hand-inked editorial illustration lightly
finished in graphite. Retain the striking readable silhouette, lightly stylised
comic-book features and simple shapes of Image 1. Make the heavy black outlines finer
and tapered, varying with the pressure of a pen. Replace hard flat grey polygons with
subtle, visibly hand-drawn silver pencil strokes and gentle patches of soft grey. Keep
some dark graphic accents. Weave a few flowing strands and white highlight streaks
through the dark swept-up hair. Suggest fabric folds with light, loose directional
hatching as in the desk drawing. Keep the face especially simple, bright and youthful,
with a hint of pencil volume under the jaw and along one side of the nose. Match Image
1's friendly young adult, subtle closed smile, confident brows, eyes, short neat chin
goatee, light moustache and small round black earring. Smooth cheeks and forehead.
Avoid age lines, eye bags, skin texture and photographic rendering. Keep this a
clearly stylised illustration. Restrained monochrome on pure white. Airy, open sketch
edges gently trailing off to white with a little white space around all sides. Keep
all hair inside frame. No panel border, text, signature, watermark or extra
characters.
```

**About**

```text
Keep Image 1's London coffee walk. Young man in T-shirt and backpack, glancing left,
holding his takeaway cup. Simplify the café awning and table, bridge, clock tower,
tiny bus and leaves into delicate lighter linework. Make the distant architecture much
paler and looser than the foreground figure, leaving the character dominant.
```

**Hire**

```text
Keep Image 1's whiteboard scene. Young man at right glancing back at us with marker
raised and sleeves rolled up. Keep the simple diagram of empty boxes and connected
arrows on the left clear and legible with slightly hand-drawn lines. Maintain the
small ledge, eraser and spare marker.
```

</details>

<details>
<summary>4. Home, Products and the first Open Source scene</summary>

Attach the whiteboard and London sketches from pass 3, in that order. For Home only, add the original desk drawing as image 3. This produced the final Products sketch.

**Shared prompt**

```text
Use case: illustration-story. Create one single 4:3 landscape editorial illustration
in the same series as the two supplied monochrome character sketches. Image 1 (man
drawing at whiteboard) and Image 2 (London walk) are the precise style and identity
references. Draw the EXACT same youthful illustrated man, matching his facial design,
proportions and distinctive tousled swept dark hair with flowing white highlights,
dark expressive eyebrows, neat short goatee just on the chin, hint of moustache, small
black plug earring and understated friendly smile. Keep his face bright, simple and
youthful. No aging, realism, wrinkles or skin texture.
Match their balance of crisp tapered black pen outlines and gentle graphite shading,
directional silver pencil hatching on fabric and objects, a few solid dark graphic
accents, white highlights. Charming hand-drawn character illustration, restrained
monochrome on pure white. Medium close composition, substantial head and clear
silhouette easy to read at 330px wide. Fill the landscape canvas with one integrated
vignette with a slim margin of clean white all around. All edges trail off gently into
pure white as in references. Whole hair inside frame. No border, captions, typography,
watermarks, colour or extra people.
```

**Home**

```text
Landing page. Image 3 (original desk scene) is the composition and pose to redraw.
Replace the old likeness and rendering with the exact character and drawing style of
images 1 and 2. Preserve image 3's tidy desk, rolled-sleeve button-down, three-quarter
view seated with a slight smile looking down at his open silver laptop on left, one
hand at the keyboard and the other by the handle of a cappuccino with latte art and
saucer. Keep the small potted plant at lower left, pen and notebook at lower right,
chair and empty white backdrop. No London or whiteboard elements.
```

**Products**

```text
Products page. A playful visual pun on shipping software. The man in a simple light
crew-neck sweatshirt on the RIGHT, waist up behind a newly opened corrugated cardboard
shipping box in the lower centre, one hand lightly on the near box flap. He looks with
delight towards the upper LEFT where a single small white paper envelope with folded
triangular seal and jaunty wings is flying up out of the box, with a delicate looping
dashed flight trail. A folded newspaper peeks at an angle out of the same box on the
left, a simple graphic of a small picture and parallel grey strokes suggesting text
columns, NO actual text. Make these two digital products very readable. The box is
unmarked, with clearly drawn folded flaps and a strip of tape. Lively diagonal
composition, simple, minimal, blank white background. No computer or other props.
```

**Open Source**

```text
Open source page. Draw a delightful pair programming moment. The illustrated man
wearing a simple light zip-up hoodie on the left, smiling and looking down at the
screen of an open laptop. A charming spotted giraffe bends its long neck inward from
the right, bringing its head beside his over his shoulder, also peering with curiosity
at the same screen, ears perked, short ossicones fully visible, gentle amused
expression. Their heads are clearly separated by a small white space. The giraffe is a
beautifully simplified ink and pencil character in the same style as the man. Laptop
in the lower centre foreground, back of its lid facing the viewer with one small dark
Git branch symbol (three small circles connected by a forked line). Keep their faces
dominant. No desk clutter, no room, no other scenery, white background. No writing.
```

</details>

<details>
<summary>5. Grooming and laptop details</summary>

For Home, attach the desk scene from pass 4. For About, attach the London sketch from pass 3. For Open Source, attach the giraffe scene from pass 4 and the desk scene from pass 4 for its Apple logo. The Home and About edits are the final versions.

**Shared prompt**

```text
Use case: precise-object-edit. Make a surgical local retouch to the supplied finished
illustration. Reproduce the entire original at its exact 4:3 landscape framing. Keep
every detail outside the specified small areas unchanged, including the man's
identity, youthful face shape, jaw contour, eyes, expression, gaze, smile, pose,
earring, clothing, hands, background, all objects, scale, white space, pure white
vignette edges, pen stroke weight and delicate monochrome graphite hatching. No global
restyling, new elements, added text, zoom, border or cropping.
```

**Home**

```text
Change only his hair and facial hair. (1) Very slightly tidy his hairstyle. Keep the
same swept back silhouette, dark tone, volume, part and drawn highlights, but gather
stray wisps into a few neater smooth waves with slightly less messy tips. (2) Give him
a FULL, very short evenly trimmed stubble beard, like two or three days' growth. Use a
light but clearly visible even stipple of tiny graphite strokes from both sideburns
down the lower cheeks and along the whole jaw, across the chin and upper lip,
connecting the moustache to the beard. Cover the entire beard area evenly. Replace the
isolated goatee. Keep the stubble short and fine, with skin visible through it, no
thick beard and no added volume on his jaw. Preserve the whole desk scene exactly.
```

**About**

```text
Only retouch the man's upper lip and chin. Make the young man completely clean-shaven.
Erase every moustache stroke, the tuft below the lower lip and all hair on his chin
and jaw. The skin above the upper lip and across chin and jaw must be clean, light and
smooth like the cheeks, with zero stubble or beard shadow. Preserve the exact smile
line and the shape of his chin. Keep his hairstyle identical and preserve the entire
London scene including the coffee cup and backpack.
```

**Open Source**

```text
Only two edits to image 1 (the giraffe scene). (1) Make the young man completely
clean-shaven. Erase every moustache stroke, the tuft below the lower lip and all hair
on his chin and jaw. The skin above the upper lip and across chin and jaw must be
clean, light and smooth like the cheeks, with zero stubble or beard shadow. Preserve
the exact smile line and the shape of his chin. (2) On the centre of the silver laptop
lid replace the three connected dots symbol with the small dark Apple logo found on
the back of a MacBook Pro: a single solid dark bitten apple silhouette with a bite on
the right and a detached tilted leaf above. Match the lid's perspective, about 15
percent of the laptop's width. Image 2 is ONLY a reference for the Apple logo. No
words. Keep the hairstyle, hoodie, giraffe and laptop shape in image 1 exactly as
drawn.
```

</details>

<details>
<summary>6. Open Source with the two mascots</summary>

Attach the edited giraffe scene from pass 5. Replace the person while retaining the laptop, giraffe and drawing technique.

**Prompt**

```text
Use case: precise-object-edit. Create one 4:3 landscape header illustration for an
Open Source page. Use this pencil sketch as the edit target. Retain the SAME charming
spotted giraffe on the RIGHT, leaning its head down with a curious smile, and the same
open silver MacBook with small bitten Apple logo in the lower centre foreground.
Completely REMOVE the human on the left including his entire body, hair, clothing,
arms and hands. Replace him with a playful imitation of GitHub’s Octocat mascot, drawn
by the same pen and pencil artist as the giraffe. Exactly two characters: the giraffe
and a little octopus-cat pair programming together, both engaged with the laptop.
Absolutely NO humans anywhere.
On the left give the Octocat an unmistakable large rounded black cat head, pointed
ears, a clean white oval face with dark oval eyes looking down at the laptop, tiny
nose and happy smile, a few fine whiskers, tiny dark body and distinctive curved
octopus tentacles. Show the tentacles clearly outside the laptop on the left, one
curling up playfully with small pale suckers, one reaching to the keyboard. Make it
cute, expressive and clearly recognizable at small size. No humanoid limbs or clothes.
The two faces balance each other with a small gap of white between them. Keep both
ears, ossicones, whiskers and curling tips fully in frame with a little breathing
room.
Preserve the reference's hand-drawn monochrome character illustration style. Crisp
tapering ink contours, dark charcoal with delicate graphite highlights on the cat,
airy directional pencil hatching, clean paper-white highlights and softly fading edges
onto a pure white background. Maintain the large, legible subjects and intimate
framing. No text, captions, extra props, frame or watermark.
```

</details>

<details>
<summary>7. Articles concept that was set aside</summary>

Attach the two-mascot drawing from pass 6 for technique only. This is the playful direction that was discarded for Articles.

**Prompt**

```text
Use case: illustration-story. Create ONE fresh landscape 4:3 illustration for the
Articles archive of a software engineering blog. The attached illustration is a
reference for the artist's drawing technique and white vignette treatment only.
Replace its entire scene with this new one. No humans, no human hands, no giraffe, no
cat, no laptop.
Draw a charming little Gopher inspired by the Go programming language mascot, busily
writing an article at a vintage mechanical typewriter. The single gopher sits behind
the typewriter toward the right, with two little rounded ears, soft pear-shaped body,
a pair of large, white, round eyes, lively dark pupils looking down towards its work,
a dark oval nose, two little front teeth and an intent delighted smile. Its two short
furry paws press the keys. Let the face be large and expressive, the fur soft mid-grey
with a white muzzle. The typewriter in the left foreground is seen in three-quarter
side view, keyboard facing the animal. Give it a beautiful dark charcoal body with
highlights, rows of small round keys and a carriage return lever. One white sheet with
a gently curved top feeds upward from the roller at upper left, with a small simple
hand-inked </> code symbol and a few faint short horizontal strokes suggesting a
draft. A little white ceramic cup of hot coffee with curling steam sits on a saucer at
the lower right. Keep it uncluttered and physically coherent. A few loose strokes
beneath the objects ground them on the same surface.
Closely match the provided monochrome editorial sketch: confident tapered black ink
contours of varied weight, soft silver graphite pencil shading and delicate
directional crosshatching, crisp paper-white highlights, airy and playful. Dark
accents balanced with large white areas. Readable silhouettes at 330 px wide. Keep all
the ears, paper and props inside the frame with a small clean white margin. Fill the
frame with the scene, feather sketch edges into a pure white background on every side.
No scenery, no border, no colour, no legible words, no logo, no signature or
watermark.
```

</details>

<details>
<summary>8. Final Articles café scene</summary>

Attach the clean-shaven London sketch from pass 5 for its café architecture and edge treatment. Start a fresh scene without the gopher.

**Prompt**

```text
Use case: illustration-story. Create one quiet, sophisticated monochrome editorial
illustration for a software engineer’s writing archive. Landscape 4:3. Use the
supplied London sketch ONLY for the pen-and-graphite drawing technique of its café
architecture, the white paper and the disappearing vignette edges. Completely new
scene, no characters.
A solitary unoccupied wooden café table by a tall street-facing window on a calm
London morning. View from slightly above, close enough to see the notes. In the lower
foreground a dark clothbound pocket notebook laid open at a natural angle, gently
curved white pages, a few clusters of loose, tiny, non-legible handwritten scribbles
and a small, informally drawn boxes-and-arrows diagram. A slim dark fountain pen rests
diagonally across the right page. Behind it, slightly to the left, one white porcelain
cup of dark coffee on a saucer, with a faint rise of steam. These objects are the
focus. Otherwise clear tabletop. A graceful empty bentwood café chair on the right and
a softly suggested window frame behind, with just a few very pale indications of
distant London terrace houses and leafy branches outside. Soft side light from the
window casts a long delicate diagonal shadow on the wood. A sense of stillness, just
stepped away mid-thought.
Understated, mature literary magazine illustration, confident varied ink line,
beautiful soft pencil marks, precise hand-drawn perspective and subtle crosshatching.
Reserve rich dark accents for the pen, coffee, book cover and chair. Quiet light
background, plenty of breathing room. Legible at 330px wide. An open composition with
naturally fading unfinished sketch edges trailing away into a slim pure white margin
on all four sides, no hard cutoffs or enclosing rectangle. Only black, grey and paper
white. No people, no hands, no reflections of people, no animals or mascots, no
cartoons, no laptop or typewriter, no clutter, no legible text, no signs, no logos or
signature.
```

</details>

## Checking a design change

1. Reuse the theme and component styles in [input.tw.css](../cmd/blog/css/input.tw.css). After template or CSS changes, run `npm run build-css` and include the generated `output.css` in the change.
2. [Preview locally](../README.md#local-development) at 375px, 768px and 1280px. Confirm the intended fonts load, the navigation fits and long titles wrap cleanly.
3. Check keyboard navigation, service disclosures and article links. Try a long article with code and a short article without a contents list.
4. Run `./build.sh` before committing. Follow [AGENTS.md](../AGENTS.md) for engineering and verification requirements.
