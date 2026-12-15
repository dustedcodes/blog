package model

import "fmt"

// URLs builds absolute and asset URLs for templates, feeds, and sitemaps.
type URLs struct {
	RequestURL string
	BaseURL    string
	CDN        string
}

// Products returns the absolute URL for the products page.
func (u *URLs) Products() string {
	return u.BaseURL + "/products"
}

// OpenSource returns the absolute URL for the open-source page.
func (u *URLs) OpenSource() string {
	return u.BaseURL + "/open-source"
}

// Hire returns the absolute URL for the hire page.
func (u *URLs) Hire() string {
	return u.BaseURL + "/hire"
}

// About returns the absolute URL for the about page.
func (u *URLs) About() string {
	return u.BaseURL + "/about"
}

// RSSFeed returns the absolute URL for the RSS feed.
func (u *URLs) RSSFeed() string {
	return u.BaseURL + "/feed/rss"
}

// AtomFeed returns the absolute URL for the Atom feed.
func (u *URLs) AtomFeed() string {
	return u.BaseURL + "/feed/atom"
}

// BlogPostURL returns the absolute permalink for blogPostID.
func (u *URLs) BlogPostURL(blogPostID string) string {
	return fmt.Sprintf("%s/%s", u.BaseURL, blogPostID)
}

// TagURL returns the absolute URL for a tag archive page.
func (u *URLs) TagURL(tagName string) string {
	return fmt.Sprintf("%s/tagged/%s", u.BaseURL, tagName)
}

// Logo returns the CDN URL for the site logo image.
func (u *URLs) Logo() string {
	return u.CDN + "/images/general/logo.png"
}
