package catalog

import "strings"

type Novel struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Author        string   `json:"author"`
	Status        string   `json:"status"`
	LatestChapter string   `json:"latestChapter"`
	Updated       string   `json:"updated"`
	Summary       string   `json:"summary"`
	Genres        []string `json:"genres"`
}

type Catalog struct {
	novels []Novel
}

func NewDemoCatalog() *Catalog {
	return &Catalog{novels: []Novel{
		{
			ID:            "the-quiet-archivist",
			Title:         "The Quiet Archivist",
			Author:        "Mira Vale",
			Status:        "Ongoing",
			LatestChapter: "Chapter 48",
			Updated:       "Updated 2h ago",
			Summary:       "A forbidden archive remembers every future that the kingdom tries to forget.",
			Genres:        []string{"Fantasy", "Mystery"},
		},
		{
			ID:            "glass-crown",
			Title:         "Glass Crown, Iron Heart",
			Author:        "Noah Ren",
			Status:        "Completed",
			LatestChapter: "Chapter 126",
			Updated:       "Updated yesterday",
			Summary:       "An exiled heir returns to a court where every promise has a price.",
			Genres:        []string{"Romance", "Fantasy"},
		},
		{
			ID:            "the-last-lantern",
			Title:         "The Last Lantern Keeper",
			Author:        "Sora Kestrel",
			Status:        "Ongoing",
			LatestChapter: "Chapter 31",
			Updated:       "Updated 3d ago",
			Summary:       "When the city lights go out, one keeper must guide the dead home.",
			Genres:        []string{"Mystery", "Action"},
		},
	}}
}

func (c *Catalog) List(search, genre string) []Novel {
	query := strings.ToLower(strings.TrimSpace(search))
	requestedGenre := strings.ToLower(strings.TrimSpace(genre))
	matches := make([]Novel, 0, len(c.novels))

	for _, novel := range c.novels {
		if query != "" && !matchesQuery(novel, query) {
			continue
		}
		if requestedGenre != "" && !hasGenre(novel.Genres, requestedGenre) {
			continue
		}
		matches = append(matches, novel)
	}

	return matches
}

func matchesQuery(novel Novel, query string) bool {
	if strings.Contains(strings.ToLower(novel.Title), query) || strings.Contains(strings.ToLower(novel.Author), query) {
		return true
	}
	return hasGenre(novel.Genres, query)
}

func hasGenre(genres []string, requested string) bool {
	for _, genre := range genres {
		if strings.ToLower(genre) == requested {
			return true
		}
	}
	return false
}
