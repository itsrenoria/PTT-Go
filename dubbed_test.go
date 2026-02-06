package ptt

import (
	"testing"
)

func TestDubbedDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedDubbed bool
	}{
		{
			releaseName: "Yo-Kai Watch S01E71 DUBBED 720p HDTV x264-W4F",
			expectedDubbed: true,
		},
		{
			releaseName: "[Golumpa] Kochoki - 11 (Kochoki - Wakaki Nobunaga) [English Dub] [FuniDub 720p x264 AAC] [MKV] [4FA0D898]",
			expectedDubbed: true,
		},
		{
			releaseName: "[Aomori-Raws] Juushinki Pandora (01-13) [Dubs & Subs]",
			expectedDubbed: true,
		},
		{
			releaseName: "[LostYears] Tsuredure Children (WEB 720p Hi10 AAC) [Dual-Audio]",
			expectedDubbed: true,
		},
		{
			releaseName: "[DB] Gamers! [Dual Audio 10bit 720p][HEVC-x265]",
			expectedDubbed: true,
		},
		{
			releaseName: "[DragsterPS] Yu-Gi-Oh! S02 [480p] [Multi-Audio] [Multi-Subs]",
			expectedDubbed: true,
		},
		{
			releaseName: "A Freira (2018) Dublado HD-TS 720p",
			expectedDubbed: true,
		},
		{
			releaseName: "Toy.Story.1080p.BluRay.x264-HD[Dubbing PL].mkv",
			expectedDubbed: true,
		},
		{
			releaseName: "Fame (1980) [DVDRip][Dual][Ac3][Eng-Spa]",
			expectedDubbed: true,
		},
		{
			releaseName: "[Hakata Ramen] Hoshiai No Sora (Stars Align) 01 [1080p][HEVC][x265][10bit][Dual-Subs] HR-DR",
			expectedDubbed: false,
		},
		{
			releaseName: "[IceBlue] Naruto (Season 01) - [Multi-Dub][Multi-Sub][HEVC 10Bits] 800p BD",
			expectedDubbed: true,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Dubbed != tt.expectedDubbed {
			t.Fatalf("%s: Dubbed = %v, want %v", tt.releaseName, result.Dubbed, tt.expectedDubbed)
		}
	}
}
