package ptt

import (
	"testing"
)

func TestProperProperDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedProper bool
	}{
		{
			releaseName: "Into the Badlands S02E07 PROPER 720p HDTV x264-W4F",
			expectedProper: true,
		},
		{
			releaseName: "Bossi-Reality-REAL PROPER-CDM-FLAC-1999-MAHOU",
			expectedProper: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedProper: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Proper != tt.expectedProper {
			t.Fatalf("%s: Proper = %v, want %v", tt.releaseName, result.Proper, tt.expectedProper)
		}
	}
}
