package blog

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

const longSentence = "Giraffe is a functional web framework for building rich web applications on top of ASP.NET Core."

func TestDeriveDescription(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("word ", 60)

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"no paragraph", "<div>" + longSentence + "</div>", ""},
		{"simple", "<p>" + longSentence + "</p>", longSentence},
		{
			"strips inline tags", "<p><strong>Giraffe</strong> is a <a href=\"https://giraffe.wiki\">functional</a> web framework for building rich apps.</p>",
			"Giraffe is a functional web framework for building rich apps.",
		},
		{
			"decodes entities", "<p>&quot;Why&quot;, I love this word &amp; it is probably my favourite question.</p>",
			"\"Why\", I love this word & it is probably my favourite question.",
		},
		{
			"collapses whitespace", "<p>Giraffe   is\n\ta functional\n web framework for building rich web apps.</p>",
			"Giraffe is a functional web framework for building rich web apps.",
		},
		{"skips short and image-only paragraphs", "<p><img src=\"a.png\" alt=\"logo\"></p>\n<p>Note: short.</p>\n<p>" + longSentence + "</p>", longSentence},
		{"skips pre and path tags", "<pre><code>package main fmt.Println(\"hello world from a long code block\")</code></pre><svg><path d=\"M0\"/></svg><p class=\"x\">" + longSentence + "</p>", longSentence},
		{"paragraph with attributes", "<p class=\"tip\">" + longSentence + "</p>", longSentence},
		{"unclosed paragraph", "<p>" + longSentence, ""},
		{"unterminated open tag", "<p class=\"x\"", ""},
		{"unterminated inner tag", "<p>" + longSentence + " <a href=</p>", longSentence},
		{"truncates long text", "<p>" + long + "</p>", strings.TrimSpace(strings.Repeat("word ", 32)) + "…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := deriveDescription(tc.in); got != tc.want {
				t.Errorf("deriveDescription() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTruncateWords(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in    string
		limit int
		want  string
	}{
		{"short", 10, "short"},
		{"exactly ten", 11, "exactly ten"},
		{"hello world again", 12, "hello world…"},
		{"hello, world again", 12, "hello…"},
		{"supercalifragilistic", 8, "superca…"},
		{"ünïcödé wörds hère", 10, "ünïcödé…"},
	}
	for _, tc := range cases {
		got := truncateWords(tc.in, tc.limit)
		if got != tc.want {
			t.Errorf("truncateWords(%q, %d) = %q, want %q", tc.in, tc.limit, got, tc.want)
		}
		if n := utf8.RuneCountInString(got); n > tc.limit {
			t.Errorf("truncateWords(%q, %d) has %d runes, want <= %d", tc.in, tc.limit, n, tc.limit)
		}
	}
}

func TestParsePostDescription(t *testing.T) {
	t.Parallel()

	date := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)

	derived, err := parsePost("slug", date, []byte("<!--\n-->\n# Title\n\n![logo](a.png)\n\n"+longSentence+"\n"))
	if err != nil {
		t.Fatalf("parsePost() error: %v", err)
	}
	if derived.Description != longSentence {
		t.Errorf("derived Description = %q, want %q", derived.Description, longSentence)
	}

	explicit, err := parsePost("slug", date, []byte("<!--\nDescription:   A  hand-written   summary.  \n-->\n# Title\n\n"+longSentence+"\n"))
	if err != nil {
		t.Fatalf("parsePost() error: %v", err)
	}
	if explicit.Description != "A hand-written summary." {
		t.Errorf("explicit Description = %q, want metadata value", explicit.Description)
	}

	html, err := parsePost("slug", date, []byte("<!--\nType: html\n-->\n# Title\n<p>"+longSentence+"</p>\n"))
	if err != nil {
		t.Fatalf("parsePost() error: %v", err)
	}
	if html.Description != longSentence {
		t.Errorf("HTML post Description = %q, want %q", html.Description, longSentence)
	}

	none, err := parsePost("slug", date, []byte("<!--\n-->\n# Title\n\nToo short.\n"))
	if err != nil {
		t.Fatalf("parsePost() error: %v", err)
	}
	if none.Description != "" {
		t.Errorf("Description = %q, want empty for posts without a substantial paragraph", none.Description)
	}
}

func FuzzDeriveDescription(f *testing.F) {
	f.Add("<p>" + longSentence + "</p>")
	f.Add("<p class=\"a\"><a href=x>" + longSentence + "</a></p>")
	f.Add("<p")
	f.Add("<p>&amp;&#x;&lt;" + strings.Repeat("ü ", 100) + "</p>")
	f.Add("<pre><p ><path></p>")

	f.Fuzz(func(t *testing.T, in string) {
		got := deriveDescription(in)
		if n := utf8.RuneCountInString(got); n > maxDescriptionRunes {
			t.Fatalf("description has %d runes, want <= %d", n, maxDescriptionRunes)
		}
		if got != strings.TrimSpace(got) {
			t.Fatalf("description %q has surrounding whitespace", got)
		}
	})
}
