package model_test

import (
	"html/template"
	"slices"
	"testing"
	"time"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
)

func TestURLs(t *testing.T) {
	t.Parallel()

	u := &model.URLs{
		BaseURL: "https://dusted.codes",
		CDN:     "https://cdn.dusted.codes",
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
		{"TagURL", u.TagURL("golang"), "https://dusted.codes/tagged/golang"},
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

	archive := model.NewArchive(base.URLs, posts)
	blogModel := base.Blog(archive)
	if len(blogModel.SortedYears) != 2 || blogModel.SortedYears[0] != 2024 || blogModel.SortedYears[1] != 2023 {
		t.Fatalf("SortedYears = %v, want [2024 2023]", blogModel.SortedYears)
	}
	if got := blogModel.Catalog[2024]; len(got) != 2 || got[0].Title != "Nov 2024" || got[1].Title != "Jan 2024" {
		t.Errorf("Catalog[2024] = %+v, want newest first", got)
	}
	if got := blogModel.Catalog[2024][0].PublishedOn(); got != "20 Nov 2024" {
		t.Errorf("PublishedOn() = %q, want 20 Nov 2024", got)
	}

	goLinks, ok := archive.TaggedWith("go")
	if !ok {
		t.Fatal(`TaggedWith("go") ok = false, want true`)
	}
	tagged := base.Tagged(goLinks)
	if len(tagged.BlogPosts) != 2 || tagged.BlogPosts[0].Title != "Jan 2024" || tagged.BlogPosts[1].Title != "Old 2023" {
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

func TestArchive(t *testing.T) {
	t.Parallel()

	urls := &model.URLs{BaseURL: "https://dusted.codes"}
	sameDay := time.Date(2025, time.May, 1, 0, 0, 0, 0, time.UTC)
	posts := []*blog.Post{
		{ID: "oldest", Title: "Oldest", PublishDate: time.Date(2019, time.June, 1, 0, 0, 0, 0, time.UTC), Tags: []string{"go"}},
		nil,
		{ID: "same-day-a", Title: "Same Day A", PublishDate: sameDay, Tags: []string{"go", "web", "go"}},
		{ID: "same-day-b", Title: "Same Day B", PublishDate: sameDay, Tags: []string{"c#"}},
		{ID: "newest", Title: "Newest", PublishDate: time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), Tags: []string{"web"}},
		{ID: "untagged", Title: "Untagged", PublishDate: time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)},
	}
	archive := model.NewArchive(urls, posts)

	t.Run("catalog is grouped by year newest-first and stable for equal dates", func(t *testing.T) {
		t.Parallel()
		got := model.Base{}.Blog(archive)
		if !slices.Equal(got.SortedYears, []int{2026, 2025, 2019}) {
			t.Fatalf("SortedYears = %v, want [2026 2025 2019]", got.SortedYears)
		}
		titles := func(links []model.BlogPostLink) []string {
			out := make([]string, 0, len(links))
			for _, l := range links {
				out = append(out, l.Title)
			}
			return out
		}
		if recent := titles(got.Recent); !slices.Equal(recent, []string{"Newest", "Same Day A", "Same Day B"}) {
			t.Errorf("recent posts = %v", recent)
		}
		for year, want := range map[int][]string{
			2026: {"Newest"},
			2025: {"Same Day A", "Same Day B"},
			2019: {"Oldest", "Untagged"},
		} {
			if got := titles(got.Catalog[year]); !slices.Equal(got, want) {
				t.Errorf("Catalog[%d] = %v, want %v", year, got, want)
			}
		}
	})

	t.Run("tag listings", func(t *testing.T) {
		t.Parallel()
		for tag, wantIDs := range map[string][]string{
			"go":  {"https://dusted.codes/same-day-a", "https://dusted.codes/oldest"},
			"web": {"https://dusted.codes/newest", "https://dusted.codes/same-day-a"},
			"c#":  {"https://dusted.codes/same-day-b"},
		} {
			links, ok := archive.TaggedWith(tag)
			if !ok {
				t.Errorf("TaggedWith(%q) ok = false, want true", tag)
				continue
			}
			got := make([]string, 0, len(links))
			for _, l := range links {
				got = append(got, l.Permalink)
			}
			// A post that repeats a tag is listed once.
			if !slices.Equal(got, wantIDs) {
				t.Errorf("TaggedWith(%q) permalinks = %v, want %v", tag, got, wantIDs)
			}
		}

		links, _ := archive.TaggedWith("web")
		if tags := links[1].Tags; len(tags) != 3 || tags[1] != (model.Tag{Value: "web", URL: "https://dusted.codes/tagged/web"}) {
			t.Errorf("Same Day A tags = %+v, want tag links with URLs", tags)
		}
	})

	t.Run("unknown tags are reported missing", func(t *testing.T) {
		t.Parallel()
		for _, tag := range []string{"", "rust", "Go", "go "} {
			if links, ok := archive.TaggedWith(tag); ok || links != nil {
				t.Errorf("TaggedWith(%q) = (%v, %v), want (nil, false)", tag, links, ok)
			}
		}
	})

	t.Run("nil and empty inputs never panic", func(t *testing.T) {
		t.Parallel()
		var nilArchive *model.Archive
		if links, ok := nilArchive.TaggedWith("go"); ok || links != nil {
			t.Errorf("nil Archive TaggedWith = (%v, %v), want (nil, false)", links, ok)
		}
		if got := (model.Base{}).Blog(nil); len(got.SortedYears) != 0 || got.Catalog == nil || len(got.Catalog) != 0 {
			t.Errorf("Blog(nil) = %+v, want empty listing with non-nil catalog", got)
		}
		empty := model.NewArchive(nil, nil)
		if got := (model.Base{}).Blog(empty); len(got.SortedYears) != 0 || len(got.Catalog) != 0 {
			t.Errorf("Blog(empty archive) = %+v, want empty listing", got)
		}
		noURLs := model.NewArchive(nil, posts[:1])
		if links, ok := noURLs.TaggedWith("go"); !ok || links[0].Permalink != "/oldest" {
			t.Errorf("NewArchive(nil URLs) links = %+v, want relative permalink", links)
		}
	})

	t.Run("caller mutation of the input slice does not affect the archive", func(t *testing.T) {
		t.Parallel()
		input := []*blog.Post{{ID: "a", Title: "A", PublishDate: sameDay, Tags: []string{"go"}}}
		a := model.NewArchive(urls, input)
		input[0] = &blog.Post{ID: "b", Title: "B", PublishDate: sameDay, Tags: []string{"rust"}}
		if links, ok := a.TaggedWith("go"); !ok || links[0].Title != "A" {
			t.Errorf("archive changed after caller mutated input: %+v", links)
		}
	})
}
