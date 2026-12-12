package knowledge

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

//go:embed articles/*.md
var articleFiles embed.FS

// Article is an approved passage with stable citation and source metadata.
type Article struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Service  string `json:"service"`
	Excerpt  string `json:"excerpt"`
	Source   string `json:"source"`
	keywords string
}

// Index is an immutable in-memory view of the embedded article corpus.
type Index struct {
	articles []Article
}

// NewIndex parses and validates every embedded Markdown article.
func NewIndex() (*Index, error) {
	paths, err := fs.Glob(articleFiles, "articles/*.md")
	if err != nil {
		return nil, fmt.Errorf("list knowledge articles: %w", err)
	}
	index := &Index{articles: make([]Article, 0, len(paths))}
	for _, path := range paths {
		contents, err := articleFiles.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read knowledge article %s: %w", path, err)
		}
		article, err := parseArticle(path, string(contents))
		if err != nil {
			return nil, err
		}
		index.articles = append(index.articles, article)
	}
	return index, nil
}

// Articles returns a copy so callers cannot mutate the shared corpus.
func (i *Index) Articles() []Article {
	articles := make([]Article, len(i.articles))
	copy(articles, i.articles)
	return articles
}

// Article resolves a stable article ID.
func (i *Index) Article(id string) (Article, bool) {
	for _, article := range i.articles {
		if article.ID == id {
			return article, true
		}
	}
	return Article{}, false
}

// Search performs deliberately small, inspectable retrieval over the approved
// demo corpus. The language model receives passages, never the entire corpus.
func (i *Index) Search(query string, limit int) []Article {
	if limit < 1 {
		return nil
	}
	queryTerms := terms(query)
	type scored struct {
		article Article
		score   int
	}
	matches := make([]scored, 0, len(i.articles))
	for _, article := range i.articles {
		title := strings.ToLower(article.Title + " " + article.Service + " " + article.keywords)
		body := strings.ToLower(article.Excerpt)
		score := 0
		for _, term := range queryTerms {
			if strings.Contains(title, term) {
				score += 4
			}
			if strings.Contains(body, term) {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, scored{article: article, score: score})
		}
	}
	sort.SliceStable(matches, func(left, right int) bool {
		if matches[left].score == matches[right].score {
			return matches[left].article.ID < matches[right].article.ID
		}
		return matches[left].score > matches[right].score
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	results := make([]Article, len(matches))
	for position, match := range matches {
		results[position] = match.article
	}
	return results
}

func parseArticle(path string, contents string) (Article, error) {
	parts := strings.SplitN(contents, "---", 3)
	if len(parts) != 3 || strings.TrimSpace(parts[0]) != "" {
		return Article{}, fmt.Errorf("parse knowledge article %s: missing metadata", path)
	}
	metadata := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(parts[1]), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok {
			metadata[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	for _, required := range []string{"id", "title", "service", "keywords"} {
		if metadata[required] == "" {
			return Article{}, fmt.Errorf("parse knowledge article %s: missing %s", path, required)
		}
	}
	body := strings.TrimSpace(parts[2])
	return Article{
		ID: metadata["id"], Title: metadata["title"], Service: metadata["service"],
		Excerpt: body, Source: "internal/knowledge/" + path, keywords: metadata["keywords"],
	}, nil
}

func terms(value string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, term := range strings.FieldsFunc(strings.ToLower(value), func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsNumber(character)
	}) {
		if len(term) < 3 {
			continue
		}
		if _, err := strconv.Atoi(term); err == nil {
			continue
		}
		if !seen[term] {
			seen[term] = true
			result = append(result, term)
		}
	}
	return result
}
