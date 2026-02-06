package ptt

import (
	"testing"
)

func TestCompleteCollectionDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedComplete *bool
		expectedTitle *string
	}{
		{
			releaseName: "[Furi] Avatar - The Last Airbender [720p] (Full 3 Seasons + Extr",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Harry.Potter.Complete.Collection.2001-2011.1080p.BluRay.DTS-ETRG",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Game of Thrones All 7 Seasons 1080p ~∞~ .HakunaMaKoko",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Avatar: The Last Airbender Full Series 720p",
			expectedComplete: boolPtr(true),
			expectedTitle: strPtr("Avatar: The Last Airbender"),
		},
		{
			releaseName: "Dora the Explorer - Ultimate Collection",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Mr Bean Complete Pack (Animated, Tv series, 2 Movies) DVDRIP (WA",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "American Pie - Complete set (8 movies) 720p mkv - YIFY",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Charlie Chaplin - Complete Filmography (87 movies)",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Monster High Movies Complete 2014",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Harry Potter All Movies Collection 2001-2011 720p Dual KartiKing",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "The Clint Eastwood Movie Collection",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Clint Eastwood Collection - 15 HD Movies",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Official  IMDb  Top  250  Movies  Collection  6/17/2011",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "The Texas Chainsaw Massacre Collection (1974-2017) BDRip 1080p",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Snabba.Cash.I-II.Duology.2010-2012.1080p.BluRay.x264.anoXmous",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Star Wars Original Trilogy 1977-1983 Despecialized 720p",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "The.Wong.Kar-Wai.Quadrology.1990-2004.1080p.BluRay.x264.AAC.5.1-",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Lethal.Weapon.Quadrilogy.1987-1992.1080p.BluRay.x264.anoXmous",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "X-Men.Tetralogy.BRRip.XviD.AC3.RoSubbed-playXD",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Mission.Impossible.Pentalogy.1996-2015.1080p.BluRay.x264.AAC.5.1",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Mission.Impossible.Hexalogy.1996-2018.SweSub.1080p.x264-Justiso",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "American.Pie.Heptalogy.SWESUB.DVDRip.XviD-BaZZe",
			expectedComplete: boolPtr(true),
			expectedTitle: strPtr("American Pie"),
		},
		{
			releaseName: "The Exorcist 1, 2, 3, 4, 5 - Complete Horror Anthology 1973-2005",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "Harry.Potter.Complete.Saga. I - VIII .1080p.Bluray.x264.anoXmous",
			expectedComplete: boolPtr(true),
			expectedTitle: nil,
		},
		{
			releaseName: "[Erai-raws] Ninja Collection - 05 [720p][Multiple Subtitle].mkv",
			expectedComplete: nil,
			expectedTitle: strPtr("Ninja Collection"),
		},
		{
			releaseName: "Furiosa - A Mad Max Saga (2024) 2160p H265 HDR10 D V iTA EnG AC3 5 1 Sub iTA EnG NUiTA NUEnG AsPiDe-MIRCrew mkv",
			expectedComplete: boolPtr(true),
			expectedTitle: strPtr("Furiosa - A Mad Max Saga"),
		},
		{
			releaseName: "[Judas] Vinland Saga (Season 2) [1080p][HEVC x265 10bit][Multi-Subs]",
			expectedComplete: boolPtr(true),
			expectedTitle: strPtr("Vinland Saga"),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedComplete != nil {
			if result.Complete != *tt.expectedComplete {
				t.Fatalf("%s: Complete = %v, want %v", tt.releaseName, result.Complete, *tt.expectedComplete)
			}
		} else {
			if result.Complete {
				t.Fatalf("%s: expected Complete to be false", tt.releaseName)
			}
		}
		if tt.expectedTitle != nil {
			if result.Title != *tt.expectedTitle {
				t.Fatalf("%s: Title = %q, want %q", tt.releaseName, result.Title, *tt.expectedTitle)
			}
		} else {
			// skip nil check
		}
	}
}
