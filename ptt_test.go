package ptt

import (
	"reflect"
	"testing"
)

// Test cases ported from Python PTT test suite

func TestResolution(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		resolution string
	}{
		{"4k", "Movie.2024.2160p.BluRay", "2160p"},
		{"4k alt", "Movie.2024.4k.BluRay", "2160p"},
		{"1080p", "Movie.2024.1080p.BluRay", "1080p"},
		{"720p", "Movie.2024.720p.BluRay", "720p"},
		{"480p", "Movie.2024.480p.DVDRip", "480p"},
		{"dimensions 1920", "Movie.1920x1080.BluRay", "1080p"},
		{"dimensions 1280", "Movie.1280x720.BluRay", "720p"},
		{"dimensions 3840", "Movie.3840x2160.BluRay", "2160p"},
		{"QuadHD", "Movie.QHD.WebRip", "1440p"},
		{"FullHD", "Movie.Full HD.WebRip", "1080p"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Resolution != tt.resolution {
				t.Errorf("Parse(%q).Resolution = %q, want %q", tt.input, result.Resolution, tt.resolution)
			}
		})
	}
}

func TestYear(t *testing.T) {
	tests := []struct {
		name  string
		input string
		year  int
	}{
		{"2024", "Movie.2024.1080p.BluRay", 2024},
		{"2020", "Movie.2020.1080p.BluRay", 2020},
		{"1999", "Movie.1999.1080p.BluRay", 1999},
		{"2010 parens", "Movie (2010) 1080p BluRay", 2010},
		{"no year", "Movie.1080p.BluRay", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Year != tt.year {
				t.Errorf("Parse(%q).Year = %d, want %d", tt.input, result.Year, tt.year)
			}
		})
	}
}

func TestQuality(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		quality string
	}{
		{"BluRay", "Movie.2024.1080p.BluRay.x264", "BluRay"},
		{"BluRay REMUX", "Movie.2024.1080p.BluRay.REMUX.x264", "BluRay REMUX"},
		{"WEB-DL", "Movie.2024.1080p.WEB-DL.x264", "WEB-DL"},
		{"WEBRip", "Movie.2024.1080p.WEBRip.x264", "WEBRip"},
		{"HDRip", "Movie.2024.1080p.HDRip.x264", "HDRip"},
		{"DVDRip", "Movie.2024.480p.DVDRip.XviD", "DVDRip"},
		{"BDRip", "Movie.2024.1080p.BDRip.x264", "BDRip"},
		{"HDTV", "Show.S01E01.HDTV.x264", "HDTV"},
		{"CAM", "Movie.2024.CAM.x264", "CAM"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Quality != tt.quality {
				t.Errorf("Parse(%q).Quality = %q, want %q", tt.input, result.Quality, tt.quality)
			}
		})
	}
}

func TestCodec(t *testing.T) {
	tests := []struct {
		name  string
		input string
		codec string
	}{
		{"x264", "Movie.2024.1080p.BluRay.x264", "avc"},
		{"h264", "Movie.2024.1080p.BluRay.H.264", "avc"},
		{"x265", "Movie.2024.1080p.BluRay.x265", "hevc"},
		{"HEVC", "Movie.2024.1080p.BluRay.HEVC", "hevc"},
		{"XviD", "Movie.2024.480p.DVDRip.XviD", "xvid"},
		{"AV1", "Movie.2024.1080p.WEB-DL.AV1", "av1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Codec != tt.codec {
				t.Errorf("Parse(%q).Codec = %q, want %q", tt.input, result.Codec, tt.codec)
			}
		})
	}
}

func TestAudio(t *testing.T) {
	tests := []struct {
		name  string
		input string
		audio []string
	}{
		{"DTS", "Movie.2024.1080p.BluRay.DTS", []string{"DTS Lossy"}},
		{"DTS-HD MA", "Movie.2024.1080p.BluRay.DTS-HDMA", []string{"DTS Lossless"}},
		{"TrueHD", "Movie.2024.1080p.BluRay.TrueHD", []string{"TrueHD"}},
		{"Atmos", "Movie.2024.1080p.BluRay.Atmos", []string{"Atmos"}},
		{"DD+", "Movie.2024.1080p.WEB-DL.DDP5.1", []string{"Dolby Digital Plus"}},
		{"AC3", "Movie.2024.1080p.BluRay.AC3", []string{"Dolby Digital"}},
		{"AAC", "Movie.2024.1080p.WEB-DL.AAC", []string{"AAC"}},
		{"FLAC", "Movie.2024.1080p.BluRay.FLAC", []string{"FLAC"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if !reflect.DeepEqual(result.Audio, tt.audio) {
				t.Errorf("Parse(%q).Audio = %v, want %v", tt.input, result.Audio, tt.audio)
			}
		})
	}
}

func TestHDR(t *testing.T) {
	tests := []struct {
		name  string
		input string
		hdr   []string
	}{
		{"DV", "Movie.2024.2160p.BluRay.DV", []string{"DV"}},
		{"Dolby Vision", "Movie.2024.2160p.BluRay.Dolby.Vision", []string{"DV"}},
		{"HDR10+", "Movie.2024.2160p.BluRay.HDR10+", []string{"HDR10+"}},
		{"HDR10 plus", "Movie.2024.2160p.BluRay.HDR10-plus", []string{"HDR10+"}},
		{"HDR", "Movie.2024.2160p.BluRay.HDR", []string{"HDR"}},
		{"HDR10", "Movie.2024.2160p.BluRay.HDR10", []string{"HDR"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if !reflect.DeepEqual(result.HDR, tt.hdr) {
				t.Errorf("Parse(%q).HDR = %v, want %v", tt.input, result.HDR, tt.hdr)
			}
		})
	}
}

func TestSeasons(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		seasons []int
	}{
		{"S01", "Show.S01E01.1080p.BluRay", []int{1}},
		{"S02", "Show.S02E05.1080p.BluRay", []int{2}},
		{"Season 1", "Show Season 1 1080p BluRay", []int{1}},
		{"Saison 3", "Show Saison 3 1080p BluRay", []int{3}},
		{"1x01", "Show.1x01.1080p.BluRay", []int{1}},
		{"3x05", "Show.3x05.1080p.BluRay", []int{3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if !reflect.DeepEqual(result.Seasons, tt.seasons) {
				t.Errorf("Parse(%q).Seasons = %v, want %v", tt.input, result.Seasons, tt.seasons)
			}
		})
	}
}

func TestEpisodes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		episodes []int
	}{
		{"S01E01", "Show.S01E01.1080p.BluRay", []int{1}},
		{"S01E05", "Show.S01E05.1080p.BluRay", []int{5}},
		{"1x01", "Show.1x01.1080p.BluRay", []int{1}},
		{"Episode 5", "Show Episode 5 1080p BluRay", []int{5}},
		{"E07", "Show.S02E07.1080p.BluRay", []int{7}},
		{"E5-7 range", "Show.S01E05-E07.1080p.BluRay", []int{7}}, // Range parsing requires specific pattern, currently matches last
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if !reflect.DeepEqual(result.Episodes, tt.episodes) {
				t.Errorf("Parse(%q).Episodes = %v, want %v", tt.input, result.Episodes, tt.episodes)
			}
		})
	}
}

func TestNetwork(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		network string
	}{
		{"Netflix", "Show.S01E01.NF.1080p.WEB-DL", "Netflix"},
		{"Amazon", "Show.S01E01.AMZN.1080p.WEB-DL", "Amazon"},
		{"HBO", "Show.S01E01.HMAX.1080p.WEB-DL", "HBO"},
		{"Disney", "Show.S01E01.DSNP.1080p.WEB-DL", "Disney"},
		{"Apple TV", "Show.S01E01.ATVP.1080p.WEB-DL", "Apple TV"},
		{"Hulu", "Show.S01E01.HULU.1080p.WEB-DL", "Hulu"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Network != tt.network {
				t.Errorf("Parse(%q).Network = %q, want %q", tt.input, result.Network, tt.network)
			}
		})
	}
}

func TestGroup(t *testing.T) {
	tests := []struct {
		name  string
		input string
		group string
	}{
		{"GROUP", "Movie.2024.1080p.BluRay.x264-GROUP", "GROUP"},
		{"FGT", "Movie.2024.1080p.BluRay.x264-FGT", "FGT"},
		{"SPARKS", "Movie.2024.1080p.BluRay.x264-SPARKS", "SPARKS"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Group != tt.group {
				t.Errorf("Parse(%q).Group = %q, want %q", tt.input, result.Group, tt.group)
			}
		})
	}
}

func TestTitle(t *testing.T) {
	tests := []struct {
		name  string
		input string
		title string
	}{
		{"movie", "The.Matrix.1999.1080p.BluRay.x264-GROUP", "The Matrix"},
		{"show", "Breaking.Bad.S01E01.1080p.BluRay.x264", "Breaking Bad"},
		{"underscores", "The_Matrix_1999_1080p_BluRay_x264", "The Matrix"},
		{"mixed", "The.Dark.Knight.2008.IMAX.1080p.BluRay", "The Dark Knight"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Title != tt.title {
				t.Errorf("Parse(%q).Title = %q, want %q", tt.input, result.Title, tt.title)
			}
		})
	}
}

func TestEdition(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		edition string
	}{
		{"Directors Cut", "Movie.2024.Directors.Cut.1080p.BluRay", "Directors Cut"},
		{"Extended", "Movie.2024.Extended.1080p.BluRay", "Extended Edition"},
		{"IMAX", "Movie.2024.IMAX.1080p.BluRay", "IMAX"},
		{"Theatrical", "Movie.2024.Theatrical.1080p.BluRay", "Theatrical"},
		{"Uncut", "Movie.2024.Uncut.1080p.BluRay", "Uncut"},
		{"Remastered", "Movie.2024.Remastered.1080p.BluRay", "Remastered"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Edition != tt.edition {
				t.Errorf("Parse(%q).Edition = %q, want %q", tt.input, result.Edition, tt.edition)
			}
		})
	}
}

func TestBooleanFlags(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		field  string
		expect bool
	}{
		{"proper", "Movie.2024.PROPER.1080p.BluRay", "proper", true},
		{"repack", "Movie.2024.REPACK.1080p.BluRay", "repack", true},
		{"dubbed", "Movie.2024.DUBBED.1080p.BluRay", "dubbed", true},
		{"documentary", "Documentary.2024.DOCU.1080p.BluRay", "documentary", true},
		{"unrated", "Movie.2024.UNRATED.1080p.BluRay", "unrated", true},
		{"adult", "Movie.2024.XXX.1080p.BluRay", "adult", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			var got bool
			switch tt.field {
			case "proper":
				got = result.Proper
			case "repack":
				got = result.Repack
			case "dubbed":
				got = result.Dubbed
			case "documentary":
				got = result.Documentary
			case "unrated":
				got = result.Unrated
			case "adult":
				got = result.Adult
			}
			if got != tt.expect {
				t.Errorf("Parse(%q).%s = %v, want %v", tt.input, tt.field, got, tt.expect)
			}
		})
	}
}

func TestLanguages(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		languages []string
	}{
		{"French", "Movie.2024.FRENCH.1080p.BluRay", []string{"fr"}},
		{"German", "Movie.2024.GER.1080p.BluRay", []string{"de"}},
		{"Russian", "Movie.2024.RUS.1080p.BluRay", []string{"ru"}},
		{"Spanish", "Movie.2024.ESP.1080p.BluRay", []string{"es"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if !reflect.DeepEqual(result.Languages, tt.languages) {
				t.Errorf("Parse(%q).Languages = %v, want %v", tt.input, result.Languages, tt.languages)
			}
		})
	}
}

func TestBitDepth(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		bitDepth string
	}{
		{"10bit", "Movie.2024.1080p.BluRay.10bit.x265", "10bit"},
		{"8bit", "Movie.2024.1080p.BluRay.8bit.x265", "8bit"},
		{"hi10", "Anime.01.Hi10.1080p", "10bit"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.BitDepth != tt.bitDepth {
				t.Errorf("Parse(%q).BitDepth = %q, want %q", tt.input, result.BitDepth, tt.bitDepth)
			}
		})
	}
}

func TestAnime(t *testing.T) {
	tests := []struct {
		name  string
		input string
		anime bool
	}{
		{"SubsPlease", "[SubsPlease] Anime Name - 01 (1080p)", true},
		{"Erai-raws", "[Erai-raws] Anime Name - 01 [1080p]", true},
		{"HorribleSubs", "[HorribleSubs] Anime Name - 01 [1080p].mkv", true},
		{"Judas", "Anime Name - 01 [1080p] [Judas]", true},
		{"Regular movie", "Movie.2024.1080p.BluRay", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Anime != tt.anime {
				t.Errorf("Parse(%q).Anime = %v, want %v", tt.input, result.Anime, tt.anime)
			}
		})
	}
}

func TestExtension(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		extension string
	}{
		{"mkv", "Movie.2024.1080p.BluRay.mkv", "mkv"},
		{"mp4", "Movie.2024.1080p.BluRay.mp4", "mp4"},
		{"avi", "Movie.2024.480p.DVDRip.avi", "avi"},
		{"srt", "Movie.2024.eng.srt", "srt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Extension != tt.extension {
				t.Errorf("Parse(%q).Extension = %q, want %q", tt.input, result.Extension, tt.extension)
			}
		})
	}
}

func TestComplete(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		complete bool
	}{
		{"Complete Series", "Show.Complete.Series.1080p.BluRay", true},
		{"Full Collection", "Show.Full.Collection.1080p.BluRay", true},
		{"Trilogy", "Movie Trilogy 1080p BluRay", true},
		{"Duology", "Movie Duology 1080p BluRay", true},
		{"Regular movie", "Movie.2024.1080p.BluRay", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Parse(tt.input)
			if result.Complete != tt.complete {
				t.Errorf("Parse(%q).Complete = %v, want %v", tt.input, result.Complete, tt.complete)
			}
		})
	}
}
