// Package ptt provides a Go implementation of the Parse Torrent Title library.
// It parses torrent/media filenames and extracts structured information like
// title, year, season, episode, resolution, quality, codec, audio, and more.
//
// This is a Go port of dreulavelle/PTT (Python).
//
// Basic usage:
//
//	info := ptt.Parse("Movie.2024.1080p.BluRay.x264-GROUP")
//	fmt.Println(info.Title)      // "Movie"
//	fmt.Println(info.Year)       // 2024
//	fmt.Println(info.Resolution) // "1080p"
//	fmt.Println(info.Quality)    // "BluRay"
package ptt

// TorrentInfo contains parsed information from a torrent/media filename.
type TorrentInfo struct {
	// Title is the cleaned title of the media.
	Title string `json:"title"`

	// Year is the release year (0 if not found).
	Year int `json:"year,omitempty"`

	// Seasons contains the season numbers (empty for movies).
	Seasons []int `json:"seasons,omitempty"`

	// Episodes contains the episode numbers (empty for movies).
	Episodes []int `json:"episodes,omitempty"`

	// Resolution is the video resolution (e.g., "1080p", "2160p", "720p").
	Resolution string `json:"resolution,omitempty"`

	// Quality is the source quality (e.g., "BluRay", "WEB-DL", "HDRip").
	Quality string `json:"quality,omitempty"`

	// Codec is the video codec (e.g., "avc", "hevc", "av1", "xvid").
	Codec string `json:"codec,omitempty"`

	// Audio contains audio formats (e.g., ["DTS Lossless", "Atmos"]).
	Audio []string `json:"audio,omitempty"`

	// Channels contains audio channel info (e.g., ["5.1", "7.1"]).
	Channels []string `json:"channels,omitempty"`

	// HDR contains HDR formats (e.g., ["DV", "HDR10+", "HDR"]).
	HDR []string `json:"hdr,omitempty"`

	// BitDepth is the video bit depth (e.g., "10bit").
	BitDepth string `json:"bit_depth,omitempty"`

	// Languages contains detected language codes (ISO 639-1).
	Languages []string `json:"languages,omitempty"`

	// Group is the release group name.
	Group string `json:"group,omitempty"`

	// Edition is the special edition (e.g., "Directors Cut", "Extended Edition").
	Edition string `json:"edition,omitempty"`

	// Network is the streaming service (e.g., "Netflix", "Amazon", "HBO").
	Network string `json:"network,omitempty"`

	// Container is the file container (e.g., "mkv", "mp4").
	Container string `json:"container,omitempty"`

	// Extension is the file extension (e.g., "mkv", "mp4", "srt").
	Extension string `json:"extension,omitempty"`

	// Date is the parsed date (YYYY-MM-DD format) if found.
	Date string `json:"date,omitempty"`

	// Site is the source website if detected.
	Site string `json:"site,omitempty"`

	// Size is the file size if mentioned (e.g., "4.5GB").
	Size string `json:"size,omitempty"`

	// Region is the regional code (e.g., "R1", "PAL", "NTSC").
	Region string `json:"region,omitempty"`

	// Volumes contains volume numbers for multi-volume releases.
	Volumes []int `json:"volumes,omitempty"`

	// EpisodeCode is the anime episode hash code (8 hex chars).
	EpisodeCode string `json:"episode_code,omitempty"`

	// Country is the country code if detected.
	Country string `json:"country,omitempty"`

	// Bitrate is the bitrate if mentioned (e.g., "10mbps").
	Bitrate string `json:"bitrate,omitempty"`

	// Extras contains extra content types (e.g., ["Trailer", "Featurette"]).
	Extras []string `json:"extras,omitempty"`

	// Boolean flags
	Anime       bool `json:"anime,omitempty"`
	Adult       bool `json:"adult,omitempty"`
	Complete    bool `json:"complete,omitempty"`
	Dubbed      bool `json:"dubbed,omitempty"`
	Subbed      bool `json:"subbed,omitempty"`
	Hardcoded   bool `json:"hardcoded,omitempty"`
	Proper      bool `json:"proper,omitempty"`
	Repack      bool `json:"repack,omitempty"`
	Retail      bool `json:"retail,omitempty"`
	Remastered  bool `json:"remastered,omitempty"`
	Unrated     bool `json:"unrated,omitempty"`
	Uncensored  bool `json:"uncensored,omitempty"`
	Documentary bool `json:"documentary,omitempty"`
	Convert     bool `json:"convert,omitempty"`
	Upscaled    bool `json:"upscaled,omitempty"`
	Scene       bool `json:"scene,omitempty"`
	PPV         bool `json:"ppv,omitempty"`
	ThreeD      bool `json:"3d,omitempty"`
	Trash       bool `json:"trash,omitempty"`
	Torrent     bool `json:"torrent,omitempty"`
	Commentary  bool `json:"commentary,omitempty"`
}

// defaultParser is the singleton parser with all default handlers registered.
var defaultParser *Parser

func init() {
	defaultParser = NewParser()
	AddDefaults(defaultParser)
}

// Parse parses a torrent/media filename and returns structured information.
// This is the main entry point for the library.
func Parse(title string) *TorrentInfo {
	return defaultParser.Parse(title)
}

// ParseWithOptions parses a title with custom options.
func ParseWithOptions(title string, opts ParseOptions) *TorrentInfo {
	return defaultParser.ParseWithOptions(title, opts)
}

// ParseOptions contains options for parsing.
type ParseOptions struct {
	// TranslateLanguages converts language codes to full names.
	TranslateLanguages bool
}
