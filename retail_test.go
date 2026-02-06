package ptt

import (
	"testing"
)

func TestRetailDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedRetail bool
	}{
		{
			releaseName: "MONSTER HIGH: ELECTRIFIED (2017) Retail PAL DVD9 [EAGLE]",
			expectedRetail: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedRetail: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Retail != tt.expectedRetail {
			t.Fatalf("%s: Retail = %v, want %v", tt.releaseName, result.Retail, tt.expectedRetail)
		}
	}
}
