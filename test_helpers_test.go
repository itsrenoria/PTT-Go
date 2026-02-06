package ptt

import (
	"reflect"
	"testing"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func boolPtr(b bool) *bool    { return &b }

func strSlicePtr(v []string) *[]string { return &v }
func intSlicePtr(v []int) *[]int       { return &v }

func newTestParser() *Parser {
	p := NewParser()
	AddDefaults(p)
	return p
}

func equalIntSlices(a, b []int) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

func equalStringSlices(a, b []string) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

func assertExpectedMap(t *testing.T, input string, got *TorrentInfo, expected map[string]any) {
	t.Helper()
	for key, value := range expected {
		switch key {
		case "title":
			if value == nil {
				if got.Title != "" {
					t.Fatalf("%s: expected title to be empty, got %q", input, got.Title)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected title value to be string, got %T", input, value)
			}
			if got.Title != want {
				t.Fatalf("%s: title = %q, want %q", input, got.Title, want)
			}
		case "year":
			if value == nil {
				if got.Year != 0 {
					t.Fatalf("%s: expected year to be 0, got %d", input, got.Year)
				}
				break
			}
			want, ok := value.(int)
			if !ok {
				t.Fatalf("%s: expected year value to be int, got %T", input, value)
			}
			if got.Year != want {
				t.Fatalf("%s: year = %d, want %d", input, got.Year, want)
			}
		case "seasons":
			if value == nil {
				if len(got.Seasons) != 0 {
					t.Fatalf("%s: expected seasons to be empty, got %v", input, got.Seasons)
				}
				break
			}
			want, ok := value.([]int)
			if !ok {
				t.Fatalf("%s: expected seasons value to be []int, got %T", input, value)
			}
			if !equalIntSlices(got.Seasons, want) {
				t.Fatalf("%s: seasons = %v, want %v", input, got.Seasons, want)
			}
		case "episodes":
			if value == nil {
				if len(got.Episodes) != 0 {
					t.Fatalf("%s: expected episodes to be empty, got %v", input, got.Episodes)
				}
				break
			}
			want, ok := value.([]int)
			if !ok {
				t.Fatalf("%s: expected episodes value to be []int, got %T", input, value)
			}
			if !equalIntSlices(got.Episodes, want) {
				t.Fatalf("%s: episodes = %v, want %v", input, got.Episodes, want)
			}
		case "resolution":
			if value == nil {
				if got.Resolution != "" {
					t.Fatalf("%s: expected resolution to be empty, got %q", input, got.Resolution)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected resolution value to be string, got %T", input, value)
			}
			if got.Resolution != want {
				t.Fatalf("%s: resolution = %q, want %q", input, got.Resolution, want)
			}
		case "quality":
			if value == nil {
				if got.Quality != "" {
					t.Fatalf("%s: expected quality to be empty, got %q", input, got.Quality)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected quality value to be string, got %T", input, value)
			}
			if got.Quality != want {
				t.Fatalf("%s: quality = %q, want %q", input, got.Quality, want)
			}
		case "codec":
			if value == nil {
				if got.Codec != "" {
					t.Fatalf("%s: expected codec to be empty, got %q", input, got.Codec)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected codec value to be string, got %T", input, value)
			}
			if got.Codec != want {
				t.Fatalf("%s: codec = %q, want %q", input, got.Codec, want)
			}
		case "audio":
			if value == nil {
				if len(got.Audio) != 0 {
					t.Fatalf("%s: expected audio to be empty, got %v", input, got.Audio)
				}
				break
			}
			want, ok := value.([]string)
			if !ok {
				t.Fatalf("%s: expected audio value to be []string, got %T", input, value)
			}
			if !equalStringSlices(got.Audio, want) {
				t.Fatalf("%s: audio = %v, want %v", input, got.Audio, want)
			}
		case "channels":
			if value == nil {
				if len(got.Channels) != 0 {
					t.Fatalf("%s: expected channels to be empty, got %v", input, got.Channels)
				}
				break
			}
			want, ok := value.([]string)
			if !ok {
				t.Fatalf("%s: expected channels value to be []string, got %T", input, value)
			}
			if !equalStringSlices(got.Channels, want) {
				t.Fatalf("%s: channels = %v, want %v", input, got.Channels, want)
			}
		case "hdr":
			if value == nil {
				if len(got.HDR) != 0 {
					t.Fatalf("%s: expected hdr to be empty, got %v", input, got.HDR)
				}
				break
			}
			want, ok := value.([]string)
			if !ok {
				t.Fatalf("%s: expected hdr value to be []string, got %T", input, value)
			}
			if !equalStringSlices(got.HDR, want) {
				t.Fatalf("%s: hdr = %v, want %v", input, got.HDR, want)
			}
		case "bit_depth":
			if value == nil {
				if got.BitDepth != "" {
					t.Fatalf("%s: expected bit_depth to be empty, got %q", input, got.BitDepth)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected bit_depth value to be string, got %T", input, value)
			}
			if got.BitDepth != want {
				t.Fatalf("%s: bit_depth = %q, want %q", input, got.BitDepth, want)
			}
		case "languages":
			if value == nil {
				if len(got.Languages) != 0 {
					t.Fatalf("%s: expected languages to be empty, got %v", input, got.Languages)
				}
				break
			}
			want, ok := value.([]string)
			if !ok {
				t.Fatalf("%s: expected languages value to be []string, got %T", input, value)
			}
			if !equalStringSlices(got.Languages, want) {
				t.Fatalf("%s: languages = %v, want %v", input, got.Languages, want)
			}
		case "group":
			if value == nil {
				if got.Group != "" {
					t.Fatalf("%s: expected group to be empty, got %q", input, got.Group)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected group value to be string, got %T", input, value)
			}
			if got.Group != want {
				t.Fatalf("%s: group = %q, want %q", input, got.Group, want)
			}
		case "edition":
			if value == nil {
				if got.Edition != "" {
					t.Fatalf("%s: expected edition to be empty, got %q", input, got.Edition)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected edition value to be string, got %T", input, value)
			}
			if got.Edition != want {
				t.Fatalf("%s: edition = %q, want %q", input, got.Edition, want)
			}
		case "network":
			if value == nil {
				if got.Network != "" {
					t.Fatalf("%s: expected network to be empty, got %q", input, got.Network)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected network value to be string, got %T", input, value)
			}
			if got.Network != want {
				t.Fatalf("%s: network = %q, want %q", input, got.Network, want)
			}
		case "container":
			if value == nil {
				if got.Container != "" {
					t.Fatalf("%s: expected container to be empty, got %q", input, got.Container)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected container value to be string, got %T", input, value)
			}
			if got.Container != want {
				t.Fatalf("%s: container = %q, want %q", input, got.Container, want)
			}
		case "extension":
			if value == nil {
				if got.Extension != "" {
					t.Fatalf("%s: expected extension to be empty, got %q", input, got.Extension)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected extension value to be string, got %T", input, value)
			}
			if got.Extension != want {
				t.Fatalf("%s: extension = %q, want %q", input, got.Extension, want)
			}
		case "date":
			if value == nil {
				if got.Date != "" {
					t.Fatalf("%s: expected date to be empty, got %q", input, got.Date)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected date value to be string, got %T", input, value)
			}
			if got.Date != want {
				t.Fatalf("%s: date = %q, want %q", input, got.Date, want)
			}
		case "site":
			if value == nil {
				if got.Site != "" {
					t.Fatalf("%s: expected site to be empty, got %q", input, got.Site)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected site value to be string, got %T", input, value)
			}
			if got.Site != want {
				t.Fatalf("%s: site = %q, want %q", input, got.Site, want)
			}
		case "size":
			if value == nil {
				if got.Size != "" {
					t.Fatalf("%s: expected size to be empty, got %q", input, got.Size)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected size value to be string, got %T", input, value)
			}
			if got.Size != want {
				t.Fatalf("%s: size = %q, want %q", input, got.Size, want)
			}
		case "region":
			if value == nil {
				if got.Region != "" {
					t.Fatalf("%s: expected region to be empty, got %q", input, got.Region)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected region value to be string, got %T", input, value)
			}
			if got.Region != want {
				t.Fatalf("%s: region = %q, want %q", input, got.Region, want)
			}
		case "volumes":
			if value == nil {
				if len(got.Volumes) != 0 {
					t.Fatalf("%s: expected volumes to be empty, got %v", input, got.Volumes)
				}
				break
			}
			want, ok := value.([]int)
			if !ok {
				t.Fatalf("%s: expected volumes value to be []int, got %T", input, value)
			}
			if !equalIntSlices(got.Volumes, want) {
				t.Fatalf("%s: volumes = %v, want %v", input, got.Volumes, want)
			}
		case "episode_code":
			if value == nil {
				if got.EpisodeCode != "" {
					t.Fatalf("%s: expected episode_code to be empty, got %q", input, got.EpisodeCode)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected episode_code value to be string, got %T", input, value)
			}
			if got.EpisodeCode != want {
				t.Fatalf("%s: episode_code = %q, want %q", input, got.EpisodeCode, want)
			}
		case "country":
			if value == nil {
				if got.Country != "" {
					t.Fatalf("%s: expected country to be empty, got %q", input, got.Country)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected country value to be string, got %T", input, value)
			}
			if got.Country != want {
				t.Fatalf("%s: country = %q, want %q", input, got.Country, want)
			}
		case "bitrate":
			if value == nil {
				if got.Bitrate != "" {
					t.Fatalf("%s: expected bitrate to be empty, got %q", input, got.Bitrate)
				}
				break
			}
			want, ok := value.(string)
			if !ok {
				t.Fatalf("%s: expected bitrate value to be string, got %T", input, value)
			}
			if got.Bitrate != want {
				t.Fatalf("%s: bitrate = %q, want %q", input, got.Bitrate, want)
			}
		case "extras":
			if value == nil {
				if len(got.Extras) != 0 {
					t.Fatalf("%s: expected extras to be empty, got %v", input, got.Extras)
				}
				break
			}
			want, ok := value.([]string)
			if !ok {
				t.Fatalf("%s: expected extras value to be []string, got %T", input, value)
			}
			if !equalStringSlices(got.Extras, want) {
				t.Fatalf("%s: extras = %v, want %v", input, got.Extras, want)
			}
		case "anime":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected anime value to be bool, got %T", input, value)
			}
			if got.Anime != want {
				t.Fatalf("%s: anime = %v, want %v", input, got.Anime, want)
			}
		case "adult":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected adult value to be bool, got %T", input, value)
			}
			if got.Adult != want {
				t.Fatalf("%s: adult = %v, want %v", input, got.Adult, want)
			}
		case "complete":
			if value == nil {
				if got.Complete {
					t.Fatalf("%s: expected complete to be false", input)
				}
				break
			}
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected complete value to be bool, got %T", input, value)
			}
			if got.Complete != want {
				t.Fatalf("%s: complete = %v, want %v", input, got.Complete, want)
			}
		case "dubbed":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected dubbed value to be bool, got %T", input, value)
			}
			if got.Dubbed != want {
				t.Fatalf("%s: dubbed = %v, want %v", input, got.Dubbed, want)
			}
		case "subbed":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected subbed value to be bool, got %T", input, value)
			}
			if got.Subbed != want {
				t.Fatalf("%s: subbed = %v, want %v", input, got.Subbed, want)
			}
		case "hardcoded":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected hardcoded value to be bool, got %T", input, value)
			}
			if got.Hardcoded != want {
				t.Fatalf("%s: hardcoded = %v, want %v", input, got.Hardcoded, want)
			}
		case "proper":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected proper value to be bool, got %T", input, value)
			}
			if got.Proper != want {
				t.Fatalf("%s: proper = %v, want %v", input, got.Proper, want)
			}
		case "repack":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected repack value to be bool, got %T", input, value)
			}
			if got.Repack != want {
				t.Fatalf("%s: repack = %v, want %v", input, got.Repack, want)
			}
		case "retail":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected retail value to be bool, got %T", input, value)
			}
			if got.Retail != want {
				t.Fatalf("%s: retail = %v, want %v", input, got.Retail, want)
			}
		case "remastered":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected remastered value to be bool, got %T", input, value)
			}
			if got.Remastered != want {
				t.Fatalf("%s: remastered = %v, want %v", input, got.Remastered, want)
			}
		case "unrated":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected unrated value to be bool, got %T", input, value)
			}
			if got.Unrated != want {
				t.Fatalf("%s: unrated = %v, want %v", input, got.Unrated, want)
			}
		case "uncensored":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected uncensored value to be bool, got %T", input, value)
			}
			if got.Uncensored != want {
				t.Fatalf("%s: uncensored = %v, want %v", input, got.Uncensored, want)
			}
		case "documentary":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected documentary value to be bool, got %T", input, value)
			}
			if got.Documentary != want {
				t.Fatalf("%s: documentary = %v, want %v", input, got.Documentary, want)
			}
		case "convert":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected convert value to be bool, got %T", input, value)
			}
			if got.Convert != want {
				t.Fatalf("%s: convert = %v, want %v", input, got.Convert, want)
			}
		case "upscaled":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected upscaled value to be bool, got %T", input, value)
			}
			if got.Upscaled != want {
				t.Fatalf("%s: upscaled = %v, want %v", input, got.Upscaled, want)
			}
		case "scene":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected scene value to be bool, got %T", input, value)
			}
			if got.Scene != want {
				t.Fatalf("%s: scene = %v, want %v", input, got.Scene, want)
			}
		case "ppv":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected ppv value to be bool, got %T", input, value)
			}
			if got.PPV != want {
				t.Fatalf("%s: ppv = %v, want %v", input, got.PPV, want)
			}
		case "3d":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected 3d value to be bool, got %T", input, value)
			}
			if got.ThreeD != want {
				t.Fatalf("%s: 3d = %v, want %v", input, got.ThreeD, want)
			}
		case "trash":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected trash value to be bool, got %T", input, value)
			}
			if got.Trash != want {
				t.Fatalf("%s: trash = %v, want %v", input, got.Trash, want)
			}
		case "torrent":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected torrent value to be bool, got %T", input, value)
			}
			if got.Torrent != want {
				t.Fatalf("%s: torrent = %v, want %v", input, got.Torrent, want)
			}
		case "commentary":
			want, ok := value.(bool)
			if !ok {
				t.Fatalf("%s: expected commentary value to be bool, got %T", input, value)
			}
			if got.Commentary != want {
				t.Fatalf("%s: commentary = %v, want %v", input, got.Commentary, want)
			}
		default:
			t.Fatalf("%s: unknown expected key %q", input, key)
		}
	}
}
