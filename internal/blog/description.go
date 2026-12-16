package blog

import (
	"html"
	"strings"
	"unicode/utf8"
)

const (
	// maxDescriptionRunes caps derived descriptions near the length search engines display.
	maxDescriptionRunes = 160

	// minDescriptionRunes skips short leading paragraphs (e.g. image-only paragraphs,
	// one-line asides) that make poor search result snippets.
	minDescriptionRunes = 50
)

// deriveDescription returns a plain-text excerpt of the first paragraph in rendered HTML
// that has at least minDescriptionRunes of text, truncated on a word boundary to at most
// maxDescriptionRunes. It returns "" when no such paragraph exists.
//
// The input is trusted author content, but the scan is still linear and never panics on
// malformed markup, so a broken post degrades to "no description" instead of failing.
func deriveDescription(rendered string) string {
	rest := rendered
	for {
		start := indexParagraphStart(rest)
		if start < 0 {
			return ""
		}
		rest = rest[start:]

		openEnd := strings.IndexByte(rest, '>')
		if openEnd < 0 {
			return ""
		}
		rest = rest[openEnd+1:]

		closeStart := strings.Index(rest, "</p>")
		if closeStart < 0 {
			return ""
		}

		text := plainText(rest[:closeStart])
		rest = rest[closeStart:]

		if utf8.RuneCountInString(text) >= minDescriptionRunes {
			return truncateWords(text, maxDescriptionRunes)
		}
	}
}

// indexParagraphStart returns the index of the next "<p>" or "<p " opening tag in s,
// skipping other tags that share the prefix such as <pre> or <path>.
func indexParagraphStart(s string) int {
	offset := 0
	for {
		i := strings.Index(s[offset:], "<p")
		if i < 0 {
			return -1
		}
		i += offset
		next := i + len("<p")
		if next < len(s) {
			switch s[next] {
			case '>', ' ', '\t', '\n', '\r':
				return i
			}
		}
		offset = next
	}
}

// plainText strips tags from an HTML fragment, decodes entities, and collapses whitespace.
func plainText(fragment string) string {
	var b strings.Builder
	b.Grow(len(fragment))

	inTag := false
	for _, r := range fragment {
		switch {
		case inTag:
			if r == '>' {
				inTag = false
			}
		case r == '<':
			inTag = true
		default:
			b.WriteRune(r)
		}
	}

	return strings.Join(strings.Fields(html.UnescapeString(b.String())), " ")
}

// truncateWords shortens s to at most limit runes, cutting on the last word boundary and
// appending an ellipsis when anything was removed.
func truncateWords(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}

	// Reserve one rune for the ellipsis.
	cut := 0
	for range limit - 1 {
		_, size := utf8.DecodeRuneInString(s[cut:])
		cut += size
	}
	truncated := s[:cut]

	// Only back off to a word boundary when the cut landed mid-word.
	if next, _ := utf8.DecodeRuneInString(s[cut:]); next != ' ' {
		if space := strings.LastIndexByte(truncated, ' '); space > 0 {
			truncated = truncated[:space]
		}
	}

	return strings.TrimRight(truncated, " ,;:.-–—") + "…"
}
