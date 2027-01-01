package stream

type StreamSourceDTO struct {
	Name      string         `json:"name"`
	Title     string         `json:"title"`
	URL       string         `json:"url"`
	Quality   string         `json:"quality"`
	Format    string         `json:"format"`
	IsHLS     bool           `json:"is_hls"`
	AudioType string         `json:"audio_type"`
	AudioLang string         `json:"audio_lang"`
	Headers   map[string]string `json:"headers,omitempty"`
	Subtitles []SubtitleDTO  `json:"subtitles,omitempty"`
}

type SubtitleDTO struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Label    string `json:"label"`
	Format   string `json:"format"`
	URL      string `json:"url"`
}

type StreamResultDTO struct {
	Primary    *StreamSourceDTO   `json:"primary"`
	Alternates []*StreamSourceDTO `json:"alternates"`
	Subtitles  []SubtitleDTO      `json:"subtitles"`
}

type DiscoveredSourceDTO struct {
	ProviderID         string   `json:"provider_id"`
	ProviderName       string   `json:"provider_name"`
	Quality            string   `json:"quality"`
	AudioType          string   `json:"audio_type"`
	AudioLabel         string   `json:"audio_label"`
	AvailableQualities []string `json:"available_qualities"`
}