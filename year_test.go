package ptt

import (
	"testing"
)

func TestYearDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedYear *int
		expectYearPresence bool
	}{
		{
			releaseName: "Dawn.of.the.Planet.of.the.Apes.2014.HDRip.XViD-EVO",
			expectedYear: intPtr(2014),
			expectYearPresence: true,
		},
		{
			releaseName: "Hercules (2014) 1080p BrRip H264 - YIFY",
			expectedYear: intPtr(2014),
			expectYearPresence: true,
		},
		{
			releaseName: "One Shot [2014] DVDRip XViD-ViCKY",
			expectedYear: intPtr(2014),
			expectYearPresence: true,
		},
		{
			releaseName: "2012 2009 1080p BluRay x264 REPACK-METiS",
			expectedYear: intPtr(2009),
			expectYearPresence: true,
		},
		{
			releaseName: "2008 The Incredible Hulk Feature Film.mp4",
			expectedYear: intPtr(2008),
			expectYearPresence: true,
		},
		{
			releaseName: "Harry Potter All Movies Collection 2001-2011 720p Dual KartiKing",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "Empty Nest Season 1 (1988 - 89) fiveofseven",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "04. Practice Two (1324mb 1916x1080 50fps 1970kbps x265 deef).mkv",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "Anatomia De Grey - Temporada 19 [HDTV][Cap.1905][Castellano][www.AtomoHD.nu].avi",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "Wonder Woman 1984 (2020) [UHDRemux 2160p DoVi P8 Es-DTSHD AC3 En-AC3].mkv",
			expectedYear: intPtr(2020),
			expectYearPresence: true,
		},
		{
			releaseName: "1923 S02E01 The Killing Season 1080p AMZN WEB-DL DDP5 1 H 264-FLUX[TGx]",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "1883 - Season 1 (S01) (A Yellowstone Origin Story) [2160p NVEnc 10Bit HVEC][DDP 5.1Ch][WEBRip][English Subs]",
			expectedYear: nil,
			expectYearPresence: false,
		},
		{
			releaseName: "1883.S01E01.1883.2160p.WEB-DL.DDP5.1.H.265-NTb.mkv",
			expectedYear: nil,
			expectYearPresence: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectYearPresence {
			if tt.expectedYear == nil {
				t.Fatalf("%s: expected year is nil", tt.releaseName)
			}
			if result.Year != *tt.expectedYear {
				t.Fatalf("%s: year = %d, want %d", tt.releaseName, result.Year, *tt.expectedYear)
			}
		} else {
			if result.Year != 0 {
				t.Fatalf("%s: expected no year, got %d", tt.releaseName, result.Year)
			}
		}
	}
}
