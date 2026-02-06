package ptt

import "testing"

func TestParsedOutput(t *testing.T) {
	input := "[Golumpa] Fairy Tail - 214 [FuniDub 720p x264 AAC] [5E46AC39]"
	p := newTestParser()
	result := p.Parse(input)
	if result.Title == "" {
		t.Fatalf("%s: expected title to be set", input)
	}
	if result.EpisodeCode == "" {
		t.Fatalf("%s: expected episode_code to be set", input)
	}
	if result.Resolution == "" {
		t.Fatalf("%s: expected resolution to be set", input)
	}
	if result.Codec == "" {
		t.Fatalf("%s: expected codec to be set", input)
	}
	if len(result.Audio) == 0 {
		t.Fatalf("%s: expected audio to be set", input)
	}
}

func TestBasicParsed(t *testing.T) {
	input := "The.Matrix.1999.1080p.BluRay.x264"
	p := newTestParser()
	result := p.Parse(input)
	if result.Title != "The Matrix" {
		t.Fatalf("%s: title = %q, want %q", input, result.Title, "The Matrix")
	}
	if result.Resolution != "1080p" {
		t.Fatalf("%s: resolution = %q, want %q", input, result.Resolution, "1080p")
	}
	if result.Year != 1999 {
		t.Fatalf("%s: year = %d, want %d", input, result.Year, 1999)
	}
	if result.Quality != "BluRay" {
		t.Fatalf("%s: quality = %q, want %q", input, result.Quality, "BluRay")
	}
	if result.Codec != "avc" {
		t.Fatalf("%s: codec = %q, want %q", input, result.Codec, "avc")
	}
}

func TestSeasonParser(t *testing.T) {
	cases := []struct {
		releaseName    string
		expectedSeasons []int
	}{
		{"Archer.S02.1080p.BluRay.DTSMA.AVC.Remux", []int{2}},
		{"The Simpsons S01E01 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole", []int{1}},
		{"[F-D] Fairy Tail Season 1 - 6 + Extras [480P][Dual-Audio]", []int{1, 2, 3, 4, 5, 6}},
		{"House MD All Seasons (1-8) 720p Ultra-Compressed", []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{"Bleach 10º Temporada - 215 ao 220 - [DB-BR]", []int{10}},
		{"Lost.[Perdidos].6x05.HDTV.XviD.[www.DivxTotaL.com]", []int{6}},
		{"4-13 Cursed (HD)", []int{4}},
		{"Dragon Ball Z Movie - 09 - Bojack Unbound - 1080p BluRay x264 DTS 5.1 -DDR", []int{}},
		{"BoJack Horseman [06x01-08 of 16] (2019-2020) WEB-DLRip 720p", []int{6}},
		{"[HR] Boku no Hero Academia 87 (S4-24) [1080p HEVC Multi-Subs] HR-GZ", []int{4}},
		{"The Simpsons S28E21 720p HDTV x264-AVS", []int{28}},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalIntSlices(result.Seasons, tt.expectedSeasons) {
			t.Fatalf("%s: seasons = %v, want %v", tt.releaseName, result.Seasons, tt.expectedSeasons)
		}
	}
}

func TestParserEpisodeCode(t *testing.T) {
	input := "[Golumpa] Fairy Tail - 214 [FuniDub 720p x264 AAC] [5E46AC39]"
	p := newTestParser()
	result := p.Parse(input)
	if result.EpisodeCode != "5E46AC39" {
		t.Fatalf("%s: episode_code = %q, want %q", input, result.EpisodeCode, "5E46AC39")
	}
}
