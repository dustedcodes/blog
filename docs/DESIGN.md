# Dusted Codes design guidelines

Dusted Codes is Dustin’s personal site for articles, products and open source work. Keep the feel of a printed page with warm paper, charcoal type and hand-drawn illustrations. Use spacing, type weight and fine rules to separate sections. Give the writing room and make it easy to find the latest articles.

Use the shared [illustrate skill](../.claude/skills/illustrate/SKILL.md) for page sketches, the blog banner and article artwork. It includes the visual references, original prompts and export instructions.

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

## Voice

Write in Dustin’s voice, in the first person. Mention coffee where it fits naturally, such as catching up on community news or meeting to discuss a project. Keep those touches occasional.

## Checking a design change

1. Reuse the theme and component styles in [input.tw.css](../cmd/blog/css/input.tw.css). After template or CSS changes, run `npm run build-css` and include the generated `output.css` in the change.
2. [Preview locally](../README.md#local-development) at 375px, 768px and 1280px. Confirm the intended fonts load, the navigation fits and long titles wrap cleanly.
3. Check keyboard navigation, service disclosures and article links. Try a long article with code and a short article without a contents list.
4. Run `./build.sh` before committing. Follow [AGENTS.md](../AGENTS.md) for engineering and verification requirements.
