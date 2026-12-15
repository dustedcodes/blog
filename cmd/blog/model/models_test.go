package model_test

import (
	"html/template"
	"testing"
	"time"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
)

func TestURLs(t *testing.T) {
	t.Parallel()

	u := &model.URLs{
		RequestURL:      "/blog",
		BaseURL:         "https://dusted.codes",
		CDN:             "https://cdn.dusted.codes",
		DisqusShortname: "dustedcodes",
	}

	checks := []struct {
		name string
		got  string
		want string
	}{
		{"Products", u.Products(), "https://dusted.codes/products"},
		{"OpenSource", u.OpenSource(), "https://dusted.codes/open-source"},
		{"Hire", u.Hire(), "https://dusted.codes/hire"},
		{"About", u.About(), "https://dusted.codes/about"},
		{"RSSFeed", u.RSSFeed(), "https://dusted.codes/feed/rss"},
		{"AtomFeed", u.AtomFeed(), "https://dusted.codes/feed/atom"},
		{"BlogPostURL", u.BlogPostURL("hello"), "https://dusted.codes/hello"},
		{"BlogPostCommentsURL", u.BlogPostCommentsURL("hello"), "https://dusted.codes/hello#disqus_thread"},
		{"TagURL", u.TagURL("golang"), "https://dusted.codes/tagged/golang"},
		{"DisqusCountScript", u.DisqusCountScript(), "//dustedcodes.disqus.com/count.js"},
		{"Logo", u.Logo(), "https://cdn.dusted.codes/images/general/logo.png"},
	}

	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s() = %q, want %q", c.name, c.got, c.want)
		}
	}
}

func TestBaseAndBlogModels(t *testing.T) {
	t.Parallel()

	defaultImg := blog.OpenGraphImage{
		URL:      "https://cdn.dusted.codes/default.jpg",
		Width:    1200,
		Height:   630,
		Size:     756000,
		MimeType: "image/jpeg",
	}
	base := model.Base{
		Title: "Dusted Codes",
		URLs: &model.URLs{
			BaseURL: "https://dusted.codes",
			CDN:     "https://cdn.dusted.codes",
		},
		OpenGraphImage: defaultImg,
	}

	// Incomplete image must not overwrite default OG image.
	unchanged := base.WithOpenGraphImage(blog.OpenGraphImage{URL: "https://example.com/partial.png"})
	if unchanged.OpenGraphImage != defaultImg {
		t.Errorf("incomplete OG image overwrote default: %+v", unchanged.OpenGraphImage)
	}

	customImg := blog.OpenGraphImage{
		URL:      "https://cdn.dusted.codes/custom.png",
		Width:    800,
		Height:   400,
		Size:     10000,
		MimeType: "image/png",
	}
	updated := base.WithTitle("Custom").WithOpenGraphImage(customImg)
	if updated.Title != "Custom" || updated.OpenGraphImage != customImg {
		t.Errorf("WithTitle/WithOpenGraphImage failed: %+v", updated)
	}

	posts := []*blog.Post{
		{
			ID:          "old-2023",
			Title:       "Old 2023",
			PublishDate: time.Date(2023, time.March, 10, 0, 0, 0, 0, time.UTC),
			Tags:        []string{"go"},
		},
		{
			ID:          "jan-2024",
			Title:       "Jan 2024",
			PublishDate: time.Date(2024, time.January, 5, 0, 0, 0, 0, time.UTC),
			Tags:        []string{"go", "web"},
		},
		{
			ID:          "nov-2024",
			Title:       "Nov 2024",
			PublishDate: time.Date(2024, time.November, 20, 0, 0, 0, 0, time.UTC),
			Tags:        []string{"web"},
		},
	}

	blogModel := base.Blog(posts)
	if len(blogModel.SortedYears) != 2 || blogModel.SortedYears[0] != 2024 || blogModel.SortedYears[1] != 2023 {
		t.Fatalf("SortedYears = %v, want [2024 2023]", blogModel.SortedYears)
	}
	if got := blogModel.Catalog[2024]; len(got) != 2 || got[0].Title != "Nov 2024" || got[1].Title != "Jan 2024" {
		t.Errorf("Catalog[2024] = %+v, want newest first", got)
	}
	if got := blogModel.Catalog[2024][0].PublishedOn(); got != "20 Nov 2024" {
		t.Errorf("PublishedOn() = %q, want 20 Nov 2024", got)
	}

	tagged := base.Tagged(posts)
	if len(tagged.BlogPosts) != 3 || tagged.BlogPosts[0].Title != "Nov 2024" || tagged.BlogPosts[2].Title != "Old 2023" {
		t.Errorf("Tagged() order unexpected: %+v", tagged.BlogPosts)
	}

	postModel := updated.BlogPost("nov-2024", template.HTML("<p>hi</p>"), posts[2].PublishDate, posts[2].Tags)
	if postModel.PublishedOn() != "20 Nov 2024" {
		t.Errorf("BlogPost.PublishedOn() = %q, want 20 Nov 2024", postModel.PublishedOn())
	}
	if postModel.PublishedOnMachineReadable() != "2024-11-20T00:00:00" {
		t.Errorf("PublishedOnMachineReadable() = %q, want 2024-11-20T00:00:00", postModel.PublishedOnMachineReadable())
	}
	if postModel.Permalink != "https://dusted.codes/nov-2024" {
		t.Errorf("Permalink = %q, want https://dusted.codes/nov-2024", postModel.Permalink)
	}

	if msg := base.UserMessage(template.HTML("ok")); len(msg.Messages) != 1 {
		t.Errorf("UserMessage len = %d, want 1", len(msg.Messages))
	}
	if msgs := base.UserMessages(template.HTML("a"), template.HTML("b")); len(msgs.Messages) != 2 {
		t.Errorf("UserMessages len = %d, want 2", len(msgs.Messages))
	}
}
