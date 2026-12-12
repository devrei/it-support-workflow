package ui

import "strings"

const socialImagePath = "/assets/social-preview.webp"

// PageMeta contains the stable, absolute metadata used by link unfurlers and
// search engines. Handlers choose the page-specific copy and canonical path.
type PageMeta struct {
	Title       string
	Description string
	Canonical   string
	Image       string
	ImageAlt    string
}

// NewPageMeta builds absolute canonical and social-image URLs from the public
// deployment origin. main validates that the origin uses HTTP or HTTPS.
func NewPageMeta(origin string, path string, title string, description string, imageAlt string) PageMeta {
	origin = strings.TrimRight(origin, "/")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return PageMeta{
		Title: title, Description: description, Canonical: origin + path,
		Image: origin + socialImagePath, ImageAlt: imageAlt,
	}
}
