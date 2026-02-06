package ptt

import (
	"testing"
)

func TestDateDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedDate *string
	}{
		{
			releaseName: "Stephen Colbert 2019 10 25 Eddie Murphy 480p x264-mSD [eztv]",
			expectedDate: strPtr("2019-10-25"),
		},
		{
			releaseName: "Jimmy.Fallon.2020.02.14.Steve.Buscemi.WEB.x264-XLF[TGx]",
			expectedDate: strPtr("2020-02-14"),
		},
		{
			releaseName: "The Young And The Restless - S43 E10986 - 2016-08-12",
			expectedDate: strPtr("2016-08-12"),
		},
		{
			releaseName: "Indias Best Dramebaaz 2 Ep 19 (13 Feb 2016) HDTV x264-AquoTube",
			expectedDate: strPtr("2016-02-13"),
		},
		{
			releaseName: "07 2015 YR/YR 07-06-15.mp4",
			expectedDate: strPtr("2015-07-06"),
		},
		{
			releaseName: "SIX.S01E05.400p.229mb.hdtv.x264-][ Collateral ][ 16-Feb-2017 mp4",
			expectedDate: strPtr("2017-02-16"),
		},
		{
			releaseName: "WWE Smackdown - 11/21/17 - 21st November 2017 - Full Show",
			expectedDate: strPtr("2017-11-21"),
		},
		{
			releaseName: "WWE RAW 9th Dec 2019 WEBRip h264-TJ [TJET]",
			expectedDate: strPtr("2019-12-09"),
		},
		{
			releaseName: "EastEnders_20200116_19302000.mp4",
			expectedDate: strPtr("2020-01-16"),
		},
		{
			releaseName: "AEW DARK 4th December 2020 WEBRip h264-TJ",
			expectedDate: strPtr("2020-12-04"),
		},
		{
			releaseName: "WWE NXT 30th Sept 2020 WEBRip h264-TJ",
			expectedDate: strPtr("2020-09-30"),
		},
		{
			releaseName: "WWE Main Event 6th August 2020 WEBRip h264-TJ",
			expectedDate: strPtr("2020-08-06"),
		},
		{
			releaseName: "wwf.raw.is.war.18.09.00.avi",
			expectedDate: strPtr("2000-09-18"),
		},
		{
			releaseName: "Dorcel.25.09.03.Joe.Blogs.XXX.2160p.MP4-P2P",
			expectedDate: strPtr("2025-09-03"),
		},
		{
			releaseName: "11 22 63 - Temporada 1 [HDTV][Cap.103][Español Castellano]",
			expectedDate: nil,
		},
		{
			releaseName: "September 30 1955 1977 1080p BluRay",
			expectedDate: nil,
		},
		{
			releaseName: "11-11-11.2011.1080p.BluRay.x264.DTS-FGT",
			expectedDate: nil,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedDate != nil {
			if result.Date != *tt.expectedDate {
				t.Fatalf("%s: Date = %q, want %q", tt.releaseName, result.Date, *tt.expectedDate)
			}
		} else {
			if result.Date != "" {
				t.Fatalf("%s: expected Date to be empty, got %q", tt.releaseName, result.Date)
			}
		}
	}
}
