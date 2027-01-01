package blog

import (
	"strings"
	"testing"
	"time"
)

func TestAddHeadingIDs(t *testing.T) {
	t.Parallel()

	tests := map[string]struct{ in, want string }{
		"plain":            {"<h2>The Venue</h2>", `<h2 id="the-venue">The Venue</h2>`},
		"keeps attributes": {`<h3 class="a">B</h3>`, `<h3 id="b" class="a">B</h3>`},
		"keeps id":         {`<h2 class="a" id="own">B</h2>`, `<h2 class="a" id="own">B</h2>`},
		"data-id is no id": {`<h2 data-id="x">B</h2>`, `<h2 id="b" data-id="x">B</h2>`},
		"markup, entities": {"<h2>Why <u>R&amp;D</u>?</h2>", `<h2 id="why-rd">Why <u>R&amp;D</u>?</h2>`},
		"repeated text":    {"<h4>Use case</h4><h4>Use case</h4>", `<h4 id="use-case">Use case</h4><h4 id="use-case-1">Use case</h4>`},
		"existing id later": {
			`<h2>A</h2><p id="a">x</p>`, `<h2 id="a-1">A</h2><p id="a">x</p>`,
		},
		"no text":      {"<h2></h2>", `<h2 id="heading"></h2>`},
		"multi-line":   {"<H2>\n  A\n  b\n</H2>", "<H2 id=\"a-b\">\n  A\n  b\n</H2>"},
		"not headings": {"<hr><header>x</header><h2", "<hr><header>x</header><h2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := addHeadingIDs(tt.in); got != tt.want {
				t.Errorf("addHeadingIDs(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParsePostAddsHeadingIDs(t *testing.T) {
	t.Parallel()

	for _, postType := range []string{"html", "markdown"} {
		post, err := parsePost("slug", time.Time{}, []byte("<!--\nType: "+postType+"\n-->\n# T\n\n<h2>Raw heading</h2>\n"))
		if err != nil {
			t.Fatalf("parsePost(%s) error: %v", postType, err)
		}
		if want := `<h2 id="raw-heading">Raw heading</h2>`; !strings.Contains(string(post.HTML), want) {
			t.Errorf("%s post HTML = %q, want it to contain %q", postType, post.HTML, want)
		}
	}
}

func FuzzAddHeadingIDs(f *testing.F) {
	f.Add("<h2>A</h2><h2 id=a>A</h2>")
	f.Add("<h2 <h3>x</h2></h3>")
	f.Add("<h2>\xff&#x;</h2><h2 id='")

	f.Fuzz(func(t *testing.T, in string) {
		once := addHeadingIDs(in)
		if twice := addHeadingIDs(once); twice != once {
			t.Fatalf("not idempotent: %q then %q", once, twice)
		}
	})
}
