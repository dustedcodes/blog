// Package model defines view models and URL builders for the blog HTML templates.
package model

import (
	"cmp"
	"html/template"
	"net/url"
	"slices"
	"time"

	"github.com/dustedcodes/blog/internal/blog"
)

// Assets holds the resolved virtual URL paths for bundled CSS and JS assets.
type Assets struct {
	CSSPath string
	JSPath  string
}

// Base holds template data shared across every rendered page.
type Base struct {
	Title           string
	SubTitle        string
	Year            int
	Assets          *Assets
	URLs            *URLs
	DisqusShortname string
	OpenGraphImage  blog.OpenGraphImage
}

// WithTitle returns a copy of b with Title replaced.
func (b Base) WithTitle(title string) Base {
	b.Title = title
	return b
}

// WithOpenGraphImage returns a copy of b with OpenGraphImage replaced when img is complete.
func (b Base) WithOpenGraphImage(img blog.OpenGraphImage) Base {
	if !img.Complete() {
		return b
	}

	b.OpenGraphImage = img

	return b
}

// Empty is the view model for static pages without extra data.
type Empty struct {
	Base Base
}

// UserMessage is the view model for pages displaying one or more HTML messages.
type UserMessage struct {
	Base     Base
	Messages []template.HTML
}

// Tag represents a blog post tag and its link URL.
type Tag struct {
	Value string
	URL   string
}

// BlogPostLink is a summary entry for a blog post used in listings.
type BlogPostLink struct {
	Title       string
	Permalink   string
	PublishDate time.Time
	Tags        []Tag
}

// PublishedOn formats the publish date for human display.
func (b BlogPostLink) PublishedOn() string {
	return b.PublishDate.Format("02 Jan 2006")
}

// Blog is the view model for the blog archive page grouped by year.
type Blog struct {
	Base        Base
	Catalog     map[int][]BlogPostLink
	SortedYears []int
}

// BlogPost is the view model for an individual blog post page.
type BlogPost struct {
	Base             Base
	ID               string
	PublishDate      time.Time
	Content          template.HTML
	Tags             []Tag
	EncodedTitle     string
	Permalink        string
	EncodedPermalink string
}

// Tagged is the view model for the tag-filtered blog listing page.
type Tagged struct {
	Base      Base
	BlogPosts []BlogPostLink
}

// PublishedOn formats the publish date for human display.
func (b BlogPost) PublishedOn() string {
	return b.PublishDate.Format("02 Jan 2006")
}

// PublishedOnMachineReadable formats the publish date as an ISO 8601 datetime attribute.
func (b BlogPost) PublishedOnMachineReadable() string {
	return b.PublishDate.Format("2006-01-02T15:04:05")
}

// Empty wraps b in an Empty view model.
func (b Base) Empty() Empty {
	return Empty{Base: b}
}

// UserMessage wraps b with a single HTML message.
func (b Base) UserMessage(msg template.HTML) UserMessage {
	return UserMessage{
		Base:     b,
		Messages: []template.HTML{msg},
	}
}

// UserMessages wraps b with one or more HTML messages.
func (b Base) UserMessages(msgs ...template.HTML) UserMessage {
	return UserMessage{
		Base:     b,
		Messages: msgs,
	}
}

// Blog builds the year-grouped archive view model from blogPosts.
func (b Base) Blog(blogPosts []*blog.Post) Blog {
	catalog := map[int][]BlogPostLink{}
	var years []int

	for _, post := range blogPosts {
		year := post.Year()
		if !slices.Contains(years, year) {
			years = append(years, year)
		}
		tags := make([]Tag, 0, len(post.Tags))
		for _, tag := range post.Tags {
			tags = append(tags, Tag{
				Value: tag,
				URL:   b.URLs.TagURL(tag),
			})
		}
		catalog[year] = append(
			catalog[year],
			BlogPostLink{
				Title:       post.Title,
				Permalink:   b.URLs.BlogPostURL(post.ID),
				PublishDate: post.PublishDate,
				Tags:        tags,
			})
	}

	slices.SortFunc(years, func(a, c int) int {
		return cmp.Compare(c, a)
	})

	for _, year := range years {
		slices.SortFunc(catalog[year], func(a, c BlogPostLink) int {
			return c.PublishDate.Compare(a.PublishDate)
		})
	}

	return Blog{
		Base:        b,
		Catalog:     catalog,
		SortedYears: years,
	}
}

// Tagged builds a reverse-chronological listing view model for filtered blogPosts.
func (b Base) Tagged(blogPosts []*blog.Post) Tagged {
	blogPostLinks := make([]BlogPostLink, 0, len(blogPosts))

	for _, post := range blogPosts {
		tags := make([]Tag, 0, len(post.Tags))
		for _, tag := range post.Tags {
			tags = append(tags, Tag{
				Value: tag,
				URL:   b.URLs.TagURL(tag),
			})
		}
		blogPostLinks = append(blogPostLinks, BlogPostLink{
			Title:       post.Title,
			Permalink:   b.URLs.BlogPostURL(post.ID),
			PublishDate: post.PublishDate,
			Tags:        tags,
		})
	}

	slices.SortFunc(blogPostLinks, func(a, c BlogPostLink) int {
		return c.PublishDate.Compare(a.PublishDate)
	})

	return Tagged{
		Base:      b,
		BlogPosts: blogPostLinks,
	}
}

// BlogPost builds the view model for a single blog post page.
func (b Base) BlogPost(
	blogPostID string,
	content template.HTML,
	publishDate time.Time,
	tags []string,
) BlogPost {
	permalink := b.URLs.BlogPostURL(blogPostID)
	tagURLs := make([]Tag, 0, len(tags))
	for _, tag := range tags {
		tagURLs = append(tagURLs, Tag{
			Value: tag,
			URL:   b.URLs.TagURL(tag),
		})
	}
	return BlogPost{
		Base:             b,
		ID:               blogPostID,
		PublishDate:      publishDate,
		Content:          content,
		Tags:             tagURLs,
		EncodedTitle:     url.QueryEscape(b.Title),
		Permalink:        permalink,
		EncodedPermalink: url.QueryEscape(permalink),
	}
}
