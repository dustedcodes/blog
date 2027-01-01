package blog

import (
	"html"
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
)

var (
	// headingPattern captures a heading's opening tag name, its attributes and its content.
	headingPattern = regexp.MustCompile(`(?is)<(h[1-6])(\s[^>]*)?>(.*?)</h[1-6]\s*>`)

	// idPattern captures the value of a quoted or unquoted id attribute.
	idPattern = regexp.MustCompile(`(?i)\sid\s*=\s*["']?([^"'\s>]*)`)
)

// addHeadingIDs gives every heading in an HTML fragment that lacks an id one derived from
// its text, so that headings written as raw HTML can be linked to and are listed in the
// article's table of contents. It uses goldmark's generator, so the ids follow the same
// scheme as Markdown headings, and it never reuses an id already present in the fragment.
func addHeadingIDs(fragment string) string {
	ids := parser.NewContext().IDs()
	for _, match := range idPattern.FindAllStringSubmatch(fragment, -1) {
		ids.Put([]byte(match[1]))
	}

	return headingPattern.ReplaceAllStringFunc(fragment, func(heading string) string {
		match := headingPattern.FindStringSubmatch(heading)
		name, attributes, content := match[1], match[2], match[3]
		if idPattern.MatchString(attributes) {
			return heading
		}
		id := ids.Generate([]byte(plainText(content)), ast.KindHeading)
		openingName := len("<") + len(name)
		return heading[:openingName] + ` id="` + html.EscapeString(string(id)) + `"` + heading[openingName:]
	})
}
