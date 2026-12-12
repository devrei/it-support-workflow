package knowledge

import "testing"

func TestSearchReturnsRelevantCitedPassage(t *testing.T) {
	index, err := NewIndex()
	if err != nil {
		t.Fatalf("NewIndex() error = %v", err)
	}
	results := index.Search("My team cannot connect to the VPN after an update", 3)
	if len(results) == 0 {
		t.Fatal("Search() returned no results")
	}
	if results[0].ID != "kb-vpn" {
		t.Fatalf("first result = %q, want kb-vpn", results[0].ID)
	}
	if results[0].Source != "internal/knowledge/articles/vpn.md" || results[0].Excerpt == "" {
		t.Fatal("result did not include its source and passage")
	}
}

func TestSearchDoesNotReturnUnrelatedArticles(t *testing.T) {
	index, err := NewIndex()
	if err != nil {
		t.Fatalf("NewIndex() error = %v", err)
	}
	if results := index.Search("astronomy telescope", 3); len(results) != 0 {
		t.Fatalf("Search() returned %d unrelated results", len(results))
	}
}
