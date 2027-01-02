---
name: new-post
description: Scaffold or publish a new blog post on dusted.codes — create cmd/blog/dist/articles/YYYY_MM_DD-slug.md with the metadata header, fill in Open Graph image metadata from the file in ./cdn, and verify it renders. Use when the user wants to write, add, draft, publish, or fix the metadata of a blog post or article.
---

# New blog post

Posts live in `cmd/blog/dist/articles/` and are parsed by `internal/blog`. A malformed
filename or header makes the post silently disappear or fail `TestReadRealArticlesCorpus`,
so follow the format exactly.

## 1. Filename

`cmd/blog/dist/articles/YYYY_MM_DD-slug.md`

- Date is the publish date, with underscores. Default to today unless the user gives one.
- Slug: lowercase ASCII, words joined by `-`, no `.`/`_`; it becomes the URL `/{slug}`.
  Check it does not collide with an existing post or a fixed route (`blog`, `about`,
  `hire`, `products`, `open-source`, `version`, `feed`, `tagged`, `sitemap.xml`, `robots.txt`).

## 2. Header + body

```markdown
<!--
    Tags: go security
    Description: One sentence, ideally 120–160 characters, used for meta/OG/Twitter descriptions.
    Image.URL: https://cdn.dusted.codes/images/blog-posts/YYYY-MM-DD/banner.png
    Image.Width: 1792
    Image.Height: 1024
    Image.Size: 3460300
    Image.MimeType: image/png
-->

# Title

![Alt text](https://cdn.dusted.codes/images/blog-posts/YYYY-MM-DD/banner.png)

First paragraph...
```

- `Tags`: space-separated, lowercase, hyphenated. Reuse existing tags where possible:
  `grep -h "Tags:" cmd/blog/dist/articles/*.md | tr ' ' '\n' | sort | uniq -c | sort -rn`.
- `Description`: always write one. Without it, a ≤160-rune excerpt of the first paragraph
  with ≥50 runes is used.
- `Type: html` only when the body is raw HTML instead of Markdown.
- The `Image.*` block is optional, but give all five fields or none:
  `WithOpenGraphImage` ignores an incomplete image.

## 3. Writing style

Unless the user asks for a different tone, default to the site's house style (see
`cmd/blog/dist/articles/2026_12_20-pull-the-plug-on-pull-requests-tip-the-tokens.md` and
`cmd/blog/dist/articles/2022_06_28-fund-oss-through-package-managers.md` as references):

- **Tone**: Professional, grounded, and thoughtful, with light sprinkles of personality
  and subtle cheek to keep it readable and human. Willing to flirt with cockiness and
  being provocative—poking at industry orthodoxies with a wink—without actually crossing
  into sounding arrogant, combative, or stacked with punchlines. Avoid being stiff or
  academic either.
- **Conviction without swagger**: State opinions cleanly and cut soft hedges
  ("I'm starting to think", "fairly", "effectively", "maybe", "seems to"). Acknowledge
  real caveats and trade-offs fairly, just state them crisply.
- **Language & cadence**: Use British English (`judgement`, `behaviour`, `normalised`,
  `favourite`, `organisation`) and natural contractions (`don't`, `it's`, `isn't`).
  Mix steady explanatory paragraphs with occasional short, punchy single-sentence beats.
- **Restraint**: Use grounded, understated humour or analogies sparingly—one or two
  memorable lines beat a metaphor in every paragraph. Prefer flowing prose over
  corporate bullet lists in thought pieces. Avoid em-dash overuse and AI clichés.
- **Internal links**: Cross-link related existing posts with relative paths (e.g.
  `[Fund OSS through package managers](/fund-oss-through-package-managers)`) when natural.

## 4. Images

Use the shared [illustrate skill](../illustrate/SKILL.md) for article banner artwork and its subject restrictions.

Images go in `./cdn/images/blog-posts/YYYY-MM-DD/` (note: dashes, not underscores) and
are served from `https://cdn.dusted.codes/images/blog-posts/YYYY-MM-DD/<file>`.
Get the OG metadata from the local file instead of guessing:

```bash
img=cdn/images/blog-posts/YYYY-MM-DD/banner.png
sips -g pixelWidth -g pixelHeight "$img"   # Image.Width / Image.Height
stat -f%z "$img"                           # Image.Size (bytes)
file -b --mime-type "$img"                 # Image.MimeType
```

Pushes to `master` touching `cdn/**` automatically mirror `./cdn` to Cloudflare R2 via
`.github/workflows/cdn-sync.yml` (`aws s3 sync --delete`). Never run uploads locally
(e.g. `rclone`) and never write bucket or account IDs into the repo.

## 5. Verify

1. `go test -count=1 ./internal/blog/ ./cmd/blog/` (the real-corpus tests parse every article).
2. The CSS hook rebuilds `output.css` because Tailwind scans `*.md`. If you used new
   utility classes in HTML, check `git status` shows `cmd/blog/dist/assets/output.css`
   changed and include it in the commit.
3. Optionally preview with `cd cmd/blog && ENV_NAME=Development go run .` (it reads
   `dist/` relative to the working directory) and open `/{slug}`
   (see the `preview` skill for starting the dev server and taking screenshots).
4. Commit as `feat: add blog post "<title>"` (Conventional Commits; see AGENTS.md §6).
   Any change to an existing post (typos, grammar, content, metadata) is a `fix:` commit,
   never `docs:`.
