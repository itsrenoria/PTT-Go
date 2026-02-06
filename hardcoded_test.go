package ptt

import (
	"testing"
)

func TestHardcodedDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedHardcoded bool
	}{
		{
			releaseName: "Ghost In The Shell 2017 1080p HC HDRip X264 AC3-EVO",
			expectedHardcoded: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedHardcoded: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Hardcoded != tt.expectedHardcoded {
			t.Fatalf("%s: Hardcoded = %v, want %v", tt.releaseName, result.Hardcoded, tt.expectedHardcoded)
		}
	}
}
