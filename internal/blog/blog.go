// Package blog reads, parses, and renders Markdown and HTML blog posts from an fs.FS.
package blog

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/dustedcodes/go-pkg/logging/slogctx"
	"github.com/yuin/goldmark"
	syntax "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"

	"github.com/dustedcodes/go-pkg/security/digest"
)

const (
	// DefaultBlogPostPath is the default directory containing Markdown blog posts.
	DefaultBlogPostPath = "dist/articles"

	// maxScannerTokenBytes caps the maximum line length when scanning a blog post.
	maxScannerTokenBytes = 1 << 20 // 1 MiB
)

var (
	// ErrBlogPostNotFound is returned when a requested blog post ID does not exist.
	ErrBlogPostNotFound = errors.New("blog post not found")

	// ErrNilFS is returned when a nil fs.FS is passed to ReadPost or ReadPosts.
	ErrNilFS = errors.New("blog post filesystem must not be nil")

	syntaxStyle = chroma.MustNewStyle(
		"custom",
		chroma.StyleEntries{
			chroma.Background:           "#cccccc bg:#1d1d1d",
			chroma.Comment:              "#8f8f8f",
			chroma.CommentSpecial:       "#8f8f8f",
			chroma.Keyword:              "#d179a3",
			chroma.KeywordDeclaration:   "#d179a3",
			chroma.KeywordNamespace:     "#d179a3",
			chroma.KeywordType:          "#d179a3",
			chroma.Operator:             "#d179a3",
			chroma.OperatorWord:         "#d179a3",
			chroma.NameClass:            "#c2d975",
			chroma.NameBuiltin:          "#b4ddff",
			chroma.NameFunction:         "#ecc77d",
			chroma.NameException:        "#c2d975",
			chroma.NameVariable:         "#dedede",
			chroma.LiteralString:        "#ffa08f",
			chroma.LiteralNumber:        "#abfebc",
			chroma.LiteralStringBoolean: "#abfebc",
			chroma.GenericHeading:       "#dedede",
			chroma.GenericSubheading:    "#dedede",
			chroma.GenericDeleted:       "#dedede",
			chroma.GenericInserted:      "#dedede",
			chroma.GenericError:         "#dedede",
			chroma.GenericEmph:          "#dedede",
			chroma.GenericStrong:        "#dedede",
			chroma.GenericPrompt:        "#dedede",
			chroma.GenericOutput:        "#dedede",
			chroma.GenericTraceback:     "#dedede",
			chroma.GenericUnderline:     "#dedede",
			chroma.Error:                "#dedede",
		})
)

// OpenGraphImage holds Open Graph metadata for a blog post's preview image.
type OpenGraphImage struct {
	URL      string
	Width    int
	Height   int
	Size     int
	MimeType string
}

// Complete reports whether all required Open Graph image fields are populated.
func (img OpenGraphImage) Complete() bool {
	return len(img.URL) > 0 &&
		img.Width > 0 &&
		img.Height > 0 &&
		img.Size > 0 &&
		len(img.MimeType) > 0
}

// Post represents a parsed and rendered blog post.
type Post struct {
	ID             string
	Title          string
	PublishDate    time.Time
	Tags           []string
	HashCode       string
	OpenGraphImage OpenGraphImage
	HTML           template.HTML

	// Description is a plain-text summary for search engines and link previews: the
	// post's Description metadata when set, otherwise an excerpt of its first
	// substantial paragraph, or "" when the post has neither.
	Description string
}

// Year returns the publication year of the blog post.
func (p *Post) Year() int {
	return p.PublishDate.Year()
}

func computeTemplate(markdown string) (template.HTML, error) {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.Strikethrough,
			syntax.NewHighlighting(
				syntax.WithCustomStyle(syntaxStyle),
				syntax.WithFormatOptions(
					chromahtml.TabWidth(4),
					chromahtml.WithLineNumbers(false),
					chromahtml.PreventSurroundingPre(false),
				),
			),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
	)

	var buf bytes.Buffer
	if err := md.Convert([]byte(markdown), &buf); err != nil {
		return template.HTML(""), fmt.Errorf("error converting Markdown into HTML: %w", err)
	}

	//nolint:gosec // Trusted author-controlled Markdown rendered at startup with goldmark.
	return template.HTML(addHeadingIDs(buf.String())), nil
}

func parsePost(
	blogPostID string,
	publishDate time.Time,
	buffer []byte,
) (*Post, error) {
	bufferWithoutBOM := bytes.TrimPrefix(buffer, []byte("\xef\xbb\xbf"))

	var metadata []string
	var title string

	var body strings.Builder

	readMeta := false
	readBody := false

	scanner := bufio.NewScanner(bytes.NewReader(bufferWithoutBOM))
	scanner.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxScannerTokenBytes)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "<!--") {
			readMeta = true
			continue
		}
		if strings.HasPrefix(line, "-->") {
			readMeta = false
			readBody = true
			continue
		}

		switch {
		case readMeta:
			metadata = append(metadata, line)
		case strings.TrimSpace(line) == "" && body.Len() == 0:
			continue
		case strings.HasPrefix(line, "# ") && body.Len() == 0:
			title = strings.TrimSpace(strings.TrimPrefix(line, "# "))
		case readBody:
			body.WriteString(line)
			body.WriteString("\n")
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning blog post: %w", err)
	}

	if title == "" {
		return nil, errors.New("blog post title is missing")
	}

	content := body.String()
	isHTML := false

	var tags []string
	var ogImage OpenGraphImage
	var description string

	for _, meta := range metadata {
		trimmed := strings.TrimSpace(meta)
		if trimmed == "" {
			continue
		}
		rawKey, rawVal, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("malformed blog post metadata line: %q", trimmed)
		}
		key := strings.ToLower(strings.TrimSpace(rawKey))
		val := strings.TrimSpace(rawVal)

		switch key {
		case "tags":
			tags = strings.Fields(val)
		case "type":
			isHTML = strings.EqualFold(val, "html")
		case "description":
			description = strings.Join(strings.Fields(val), " ")
		case "image.url":
			ogImage.URL = val
		case "image.width":
			if width, err := strconv.Atoi(val); err == nil {
				ogImage.Width = width
			}
		case "image.height":
			if height, err := strconv.Atoi(val); err == nil {
				ogImage.Height = height
			}
		case "image.size":
			if size, err := strconv.Atoi(val); err == nil {
				ogImage.Size = size
			}
		case "image.mimetype":
			ogImage.MimeType = val
		default:
			return nil, fmt.Errorf("unknown blog post metadata key: %s", key)
		}
	}

	contentType := "markdown"
	if isHTML {
		contentType = "html"
	}
	// Fixed-position fields first, then the variable-length tag list. digest.Fields
	// length-prefixes every field, so shifting bytes between fields (e.g. moving text
	// from the title into the body) always changes the hash.
	hashCode := digest.Fields(slices.Concat([]string{
		title,
		content,
		contentType,
		publishDate.UTC().Format(time.RFC3339),
		ogImage.URL,
		strconv.Itoa(ogImage.Width),
		strconv.Itoa(ogImage.Height),
		strconv.Itoa(ogImage.Size),
		ogImage.MimeType,
		description,
	}, tags)...)

	blogPost := &Post{
		ID:             blogPostID,
		Title:          title,
		PublishDate:    publishDate,
		Tags:           tags,
		HashCode:       hashCode,
		OpenGraphImage: ogImage,
	}

	if isHTML {
		//nolint:gosec // Trusted author-controlled HTML blog post content from disk.
		blogPost.HTML = template.HTML(addHeadingIDs(content))
	} else {
		renderedHTML, err := computeTemplate(content)
		if err != nil {
			return nil, fmt.Errorf("error computing template: %w", err)
		}
		blogPost.HTML = renderedHTML
	}

	blogPost.Description = description
	if blogPost.Description == "" {
		blogPost.Description = deriveDescription(string(blogPost.HTML))
	}

	return blogPost, nil
}

// parseFileName splits a "YYYY_MM_DD-slug.md" file name into its publish date and slug.
func parseFileName(fileName string) (time.Time, string, error) {
	stem, ok := strings.CutSuffix(fileName, ".md")
	if !ok {
		return time.Time{}, "", fmt.Errorf("file %q does not have .md suffix", fileName)
	}
	datePart, slug, ok := strings.Cut(stem, "-")
	if !ok || slug == "" {
		return time.Time{}, "", fmt.Errorf("file %q does not match YYYY_MM_DD-slug.md", fileName)
	}
	publishDate, err := time.Parse("2006_01_02", datePart)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("error parsing date from file %q: %w", fileName, err)
	}
	return publishDate, slug, nil
}

// ReadPost loads and parses a single blog post matching blogPostID from fsys.
func ReadPost(ctx context.Context, fsys fs.FS, blogPostID string) (*Post, error) {
	if fsys == nil {
		return nil, ErrNilFS
	}
	if blogPostID == "" || strings.ContainsAny(blogPostID, `/\`) {
		slogctx.Warn(ctx, "Blog post not found.", slog.String("blogPostID", blogPostID))
		return nil, ErrBlogPostNotFound
	}

	files, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("error reading blog post directory: %w", err)
	}

	var (
		fileName    string
		publishDate time.Time
	)
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		parsedDate, slug, parseErr := parseFileName(name)
		if parseErr != nil {
			continue
		}
		if slug == blogPostID {
			fileName = name
			publishDate = parsedDate
			break
		}
	}

	if fileName == "" {
		slogctx.Warn(ctx, "Blog post not found.", slog.String("blogPostID", blogPostID))
		return nil, ErrBlogPostNotFound
	}

	fileBuffer, err := fs.ReadFile(fsys, fileName)
	if err != nil {
		return nil, fmt.Errorf("error reading blog post file %q: %w", fileName, err)
	}

	blogPost, err := parsePost(blogPostID, publishDate, fileBuffer)
	if err != nil {
		return nil, fmt.Errorf("error parsing blog post %q: %w", fileName, err)
	}

	return blogPost, nil
}

// ReadPosts loads and parses all valid Markdown blog posts from fsys.
func ReadPosts(ctx context.Context, fsys fs.FS) ([]*Post, error) {
	if fsys == nil {
		return nil, ErrNilFS
	}

	files, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("error reading blog post directory: %w", err)
	}

	blogPosts := make([]*Post, 0, len(files))

	for _, f := range files {
		fileName := f.Name()
		if f.IsDir() {
			slogctx.Warn(ctx, "Cannot read blog post because it is a directory.",
				slog.String("filename", fileName))
			continue
		}

		if !strings.HasSuffix(fileName, ".md") {
			slogctx.Warn(ctx, "Skipping file because it doesn't appear to be a Markdown file.",
				slog.String("filename", fileName))
			continue
		}

		publishDate, blogPostID, err := parseFileName(fileName)
		if err != nil {
			slogctx.Error(ctx, "Skipping blog post with invalid file name.",
				slog.String("filename", fileName),
				slog.Any("error", err))
			continue
		}

		fileBuffer, err := fs.ReadFile(fsys, fileName)
		if err != nil {
			slogctx.Error(ctx, "An error occurred when reading a .md file from disk.",
				slog.String("filename", fileName),
				slog.Any("error", err))
			continue
		}

		blogPost, err := parsePost(blogPostID, publishDate, fileBuffer)
		if err != nil {
			slogctx.Error(ctx, "Skipping blog post because of parsing error.",
				slog.String("filename", fileName),
				slog.Any("error", err))
			continue
		}

		blogPosts = append(blogPosts, blogPost)

		slogctx.Debug(ctx, "Successfully parsed blog post.",
			slog.String("filename", fileName))
	}

	slogctx.Info(ctx, "Finished parsing blog posts.",
		slog.Int("count", len(blogPosts)))

	return blogPosts, nil
}
