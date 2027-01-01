package live

type ChannelDTO struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Group       string         `json:"group"`
	Logo        string         `json:"logo"`
	TvgID       string         `json:"tvg_id"`
	TvgName     string         `json:"tvg_name"`
	TvgLogo     string         `json:"tvg_logo"`
	TvgShift    string         `json:"tvg_shift"`
	TvgChno     string         `json:"tvg_chno"`
	TvcGuide    string         `json:"tvc_guide"`
	Categories  []string       `json:"categories"`
	Enabled     bool           `json:"enabled"`
	Sources     []ChannelSourceDTO `json:"sources"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

type ChannelSourceDTO struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	URL           string         `json:"url"`
	Quality       string         `json:"quality"`
	Priority      int            `json:"priority"`
	Enabled       bool           `json:"enabled"`
	Headers       map[string]string `json:"headers,omitempty"`
	RequiresAuth  bool           `json:"requires_auth"`
}

type M3USourceDTO struct {
	URL           string   `json:"url"`
	Name          string   `json:"name"`
	Categories    []string `json:"categories"`
	Enabled       bool     `json:"enabled"`
	LastFetched   string   `json:"last_fetched"`
	LastParsed    string   `json:"last_parsed"`
	ChannelCount  int      `json:"channel_count"`
	ErrorCount    int      `json:"error_count"`
	LastError     string   `json:"last_error"`
}

type EPGSourceDTO struct {
	URL           string `json:"url"`
	Name          string `json:"name"`
	Enabled       bool   `json:"enabled"`
	LastFetched   string `json:"last_fetched"`
	ProgramCount  int    `json:"program_count"`
	ErrorCount    int    `json:"error_count"`
	LastError     string `json:"last_error"`
}