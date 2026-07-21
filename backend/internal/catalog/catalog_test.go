package catalog

import "testing"

func TestListFiltersBySearchAndGenre(t *testing.T) {
	catalog := NewDemoCatalog()

	searchResults := catalog.List("archivist", "")
	if len(searchResults) != 1 || searchResults[0].ID != "the-quiet-archivist" {
		t.Fatalf("unexpected search results: %+v", searchResults)
	}

	genreResults := catalog.List("", "romance")
	if len(genreResults) != 1 || genreResults[0].ID != "glass-crown" {
		t.Fatalf("unexpected genre results: %+v", genreResults)
	}
}

func TestListReturnsAllNovelsWithoutFilters(t *testing.T) {
	catalog := NewDemoCatalog()

	results := catalog.List("", "")
	if len(results) != 3 {
		t.Fatalf("expected 3 novels, got %d", len(results))
	}
}
