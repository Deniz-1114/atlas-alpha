package providers

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"anthology-dav/config"
)

type VsichkiFilmiProvider struct{}

func init() {
	Register(&VsichkiFilmiProvider{})
}

func (p *VsichkiFilmiProvider) ID() string   { return "vsichkifilmi" }
func (p *VsichkiFilmiProvider) Name() string { return "VsichkiFilmi" }

func (p *VsichkiFilmiProvider) baseURL() string {
	return config.RemoteString("urls.movies.vsichkifilmi.base", "https://vsichkifilmi.net")
}

var (
	vsichkiFilmCardRe = regexp.MustCompile(`(?is)<a[^>]+href="(/film/[^"/?#]+)"[^>]*>(.*?)</a>`)
	vsichkiSerialCardRe = regexp.MustCompile(`(?is)<a[^>]+href="(/serial/[^"/?#]+)"[^>]*>(.*?)</a>`)
	vsichkiTitleRe = regexp.MustCompile(`(?is)<h1[^>]*>(.*?)</h1>`)
	vsichkiVoEEmbedRe = regexp.MustCompile(`(?i)voe\.sx/e/([a-zA-Z0-9]+)`)
	vsichkiEpButtonRe = regexp.MustCompile(`(?is)Епизод\s*(\d+)`)
	vsichkiPlayerButtonRe = regexp.MustCompile(`(?is)Плеър\s*(\d+)`)
)

func (p *VsichkiFilmiProvider) parseCards(htmlStr string) []MediaItem {
	var items []MediaItem
	seen := make(map[string]bool)

	// Movies
	for _, m := range vsichkiFilmCardRe.FindAllStringSubmatch(htmlStr, -1) {
		slug := m[1]
		if slug == "" || seen[slug] {
			continue
		}
		inner := m[2]
		title := CleanMediaTitle(inner)
		if title == "" {
			title = slug
		}
		seen[slug] = true
		items = append(items, MediaItem{
			ID:    p.baseURL() + slug,
			Title: title,
			Year:  ExtractYear(inner),
			Type:  MediaTypeMovie,
		})
	}

	// Series
	for _, m := range vsichkiSerialCardRe.FindAllStringSubmatch(htmlStr, -1) {
		slug := m[1]
		if slug == "" || seen[slug] {
			continue
		}
		inner := m[2]
		title := CleanMediaTitle(inner)
		if title == "" {
			title = slug
		}
		seen[slug] = true
		items = append(items, MediaItem{
			ID:    p.baseURL() + slug,
			Title: title,
			Year:  ExtractYear(inner),
			Type:  MediaTypeSeries,
		})
	}
	return items
}

func (p *VsichkiFilmiProvider) GetCatalog(ctx context.Context, page int) ([]MediaItem, error) {
	base := p.baseURL()
	path := "/movies"
	if page > 1 {
		path = fmt.Sprintf("/movies/page/%d", page)
	}
	htmlStr, _, err := FetchStringHTTP11(ctx, base+path, DefaultHeaders(base+"/"))
	if err != nil {
		return nil, err
	}
	return p.parseCards(htmlStr), nil
}

func (p *VsichkiFilmiProvider) Search(ctx context.Context, query string) ([]MediaItem, error) {
	// vsichkifilmi.net uses client-side React search (Next.js), no server-side search API.
	// Fallback: fetch first few catalog pages and filter locally.
	// This is slow but works for finding popular/recent items.
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, nil
	}

	var allItems []MediaItem
	for page := 1; page <= 3; page++ {
		items, err := p.GetCatalog(ctx, page)
		if err != nil {
			break
		}
		for _, item := range items {
			// Clean title for matching (remove runtime/rating prefix)
			cleanTitle := cleanVsichkiTitle(item.Title)
			itemTitle := strings.ToLower(cleanTitle)
			if strings.Contains(itemTitle, query) {
				allItems = append(allItems, item)
			}
		}
		if len(items) == 0 {
			break
		}
	}
	return allItems, nil
}

var vsichkiTitleCleanRe = regexp.MustCompile(`(?i)^\s*(?:\d+\s*мин\.\s*)?(?:\d+\.?\d*\s*/\s*10\s*)?(?:топ\s*филм\s*)?\d{4}\s*`)

func cleanVsichkiTitle(t string) string {
	cleaned := strings.TrimSpace(vsichkiTitleCleanRe.ReplaceAllString(t, ""))
	// Also remove leading "0 " or numbers that might remain
	cleaned = regexp.MustCompile(`^\s*\d+\s*`).ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

func (p *VsichkiFilmiProvider) GetDetails(ctx context.Context, mediaID string) (*MediaDetail, error) {
	pageURL := strings.TrimPrefix(mediaID, "vsichkifilmi:")
	if !strings.HasPrefix(pageURL, "http") {
		pageURL = ResolveRelativeURL(pageURL, p.baseURL())
	}
	htmlStr, _, err := FetchStringHTTP11(ctx, pageURL, DefaultHeaders(p.baseURL()+"/"))
	if err != nil {
		return nil, err
	}

	title := "VsichkiFilmi"
	if m := vsichkiTitleRe.FindStringSubmatch(htmlStr); len(m) > 1 {
		title = CleanMediaTitle(m[1])
	}

	isMovie := strings.Contains(pageURL, "/film/")
	isSeries := strings.Contains(pageURL, "/serial/")

	if isMovie {
		// Extract voe.sx embed for movie
		var streamID string
		if m := vsichkiVoEEmbedRe.FindStringSubmatch(htmlStr); len(m) > 1 {
			streamID = "https://voe.sx/e/" + m[1]
		} else {
			streamID = pageURL
		}
		return &MediaDetail{
			MediaItem: MediaItem{
				ID:    pageURL,
				Title: title,
				Type:  MediaTypeMovie,
			},
			StreamID: streamID,
		}, nil
	}

	if isSeries {
		// Series episodes are loaded via React, but we can find episode embeds in the page
		// Look for episode buttons and their corresponding embeds
		seasonMap := make(map[int][]Episode)
		seen := make(map[string]bool)

		// Find all voe.sx embeds on the page
		for _, m := range vsichkiVoEEmbedRe.FindAllStringSubmatch(htmlStr, -1) {
			embedID := m[1]
			embedURL := "https://voe.sx/e/" + embedID

			// Try to determine episode number from context
			// We'll just assign sequential episodes for now
			epNum := len(seasonMap[1]) + 1
			key := fmt.Sprintf("1_%d", epNum)
			if seen[key] {
				continue
			}
			seen[key] = true
			seasonMap[1] = append(seasonMap[1], Episode{
				ID:       embedURL,
				StreamID: embedURL,
				Title:    fmt.Sprintf("Епизод %d", epNum),
				Season:   1,
				Number:   epNum,
			})
		}

		// Also look for explicit episode numbers
		for _, m := range vsichkiEpButtonRe.FindAllStringSubmatch(htmlStr, -1) {
			if len(m) > 1 {
				eNum, _ := strconv.Atoi(m[1])
				if eNum > 0 {
					// Check if we have this episode already
					key := fmt.Sprintf("1_%d", eNum)
					if !seen[key] && eNum <= len(seasonMap[1])+1 {
						// We need to find the corresponding embed - for now skip
						// The embed IDs are dynamic
					}
				}
			}
		}

		if len(seasonMap) == 0 {
			seasonMap[1] = []Episode{
				{
					ID:       pageURL,
					StreamID: pageURL,
					Title:    "Епизод 1",
					Season:   1,
					Number:   1,
				},
			}
		}

		var seasons []Season
		for sNum, eps := range seasonMap {
			seasons = append(seasons, Season{
				Number:   sNum,
				Name:     fmt.Sprintf("Season %02d", sNum),
				Episodes: eps,
			})
		}
		return &MediaDetail{
			MediaItem: MediaItem{
				ID:    pageURL,
				Title: title,
				Type:  MediaTypeSeries,
			},
			Seasons: seasons,
		}, nil
	}

	// Fallback
	return &MediaDetail{
		MediaItem: MediaItem{
			ID:    pageURL,
			Title: title,
			Type:  MediaTypeMovie,
		},
		StreamID: pageURL,
	}, nil
}

func (p *VsichkiFilmiProvider) GetEpisodes(ctx context.Context, mediaID string, season int) ([]Episode, error) {
	det, err := p.GetDetails(ctx, mediaID)
	if err != nil {
		return nil, err
	}
	for _, s := range det.Seasons {
		if s.Number == season {
			return s.Episodes, nil
		}
	}
	return nil, nil
}

func (p *VsichkiFilmiProvider) ResolveStream(ctx context.Context, streamID string) (*StreamResult, error) {
	streamID = strings.TrimPrefix(streamID, "vsichkifilmi:")

	// If it's already a voe.sx URL, use it directly
	if strings.Contains(streamID, "voe.sx") {
		extracted := ExtractVoeSX(ctx, streamID, p.baseURL()+"/")
		for i := range extracted {
			if extracted[i].AudioType == AudioTypeUnknown {
				extracted[i].AudioType = AudioTypeSub
			}
			extracted[i].Title = fmt.Sprintf("VsichkiFilmi • [BG Sub] • %s", extracted[i].Quality)
		}
		return SelectBestStream(extracted)
	}

	// Otherwise fetch the page and find voe.sx embed
	epURL := streamID
	if !strings.HasPrefix(epURL, "http") {
		epURL = ResolveRelativeURL(epURL, p.baseURL())
	}
	htmlStr, _, err := FetchStringHTTP11(ctx, epURL, DefaultHeaders(p.baseURL()+"/"))
	if err != nil {
		return nil, err
	}

	var sources []StreamSource

	// Look for voe.sx embeds
	for _, m := range vsichkiVoEEmbedRe.FindAllStringSubmatch(htmlStr, -1) {
		embedURL := "https://voe.sx/e/" + m[1]
		extracted := ExtractVoeSX(ctx, embedURL, epURL)
		for i := range extracted {
			if extracted[i].AudioType == AudioTypeUnknown {
				extracted[i].AudioType = AudioTypeSub
			}
			extracted[i].Title = fmt.Sprintf("VsichkiFilmi • [BG Sub] • %s", extracted[i].Quality)
			sources = append(sources, extracted[i])
		}
	}

	// Fallback: generic iframe extraction
	if len(sources) == 0 {
		for _, im := range regexp.MustCompile(`(?i)<iframe[^>]+src="([^"]+)"`).FindAllStringSubmatch(htmlStr, 5) {
			sources = append(sources, ExtractAnyIframe(ctx, im[1], epURL)...)
		}
	}

	return SelectBestStream(sources)
}