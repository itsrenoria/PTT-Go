package ptt

import (
	"testing"
)

func TestUnratedDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedUnrated bool
	}{
		{
			releaseName: "Identity.Thief.2013.Vostfr.UNRATED.BluRay.720p.DTS.x264-Nenuko",
			expectedUnrated: true,
		},
		{
			releaseName: "Charlie.les.filles.lui.disent.merci.2007.UNCENSORED.TRUEFRENCH.DVDRiP.AC3.Libe",
			expectedUnrated: false,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedUnrated: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Unrated != tt.expectedUnrated {
			t.Fatalf("%s: Unrated = %v, want %v", tt.releaseName, result.Unrated, tt.expectedUnrated)
		}
	}
}

func TestUncensoredDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedUncensored bool
	}{
		{
			releaseName: "Identity.Thief.2013.Vostfr.UNRATED.BluRay.720p.DTS.x264-Nenuko",
			expectedUncensored: false,
		},
		{
			releaseName: "Charlie.les.filles.lui.disent.merci.2007.UNCENSORED.TRUEFRENCH.DVDRiP.AC3.Libe",
			expectedUncensored: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedUncensored: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Uncensored != tt.expectedUncensored {
			t.Fatalf("%s: Uncensored = %v, want %v", tt.releaseName, result.Uncensored, tt.expectedUncensored)
		}
	}
}
