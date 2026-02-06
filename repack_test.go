package ptt

import (
	"testing"
)

func TestRepackDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedRepack bool
	}{
		{
			releaseName: "Silicon Valley S04E03 REPACK HDTV x264-SVA",
			expectedRepack: true,
		},
		{
			releaseName: "Expedition Unknown S03E14 Corsicas Nazi Treasure RERIP 720p HDTV x264-W4F",
			expectedRepack: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedRepack: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Repack != tt.expectedRepack {
			t.Fatalf("%s: Repack = %v, want %v", tt.releaseName, result.Repack, tt.expectedRepack)
		}
	}
}
