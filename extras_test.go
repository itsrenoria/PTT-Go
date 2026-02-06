package ptt

import (
	"testing"
)

func TestProperDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedExtras *[]string
	}{
		{
			releaseName: "Madame Web 2024 1080p WEBRip 1400MB DD 5.1 x264 Sample-GalaxyRG[TGx]",
			expectedExtras: strSlicePtr([]string{"Sample"}),
		},
		{
			releaseName: "Madame Web Sample 2024 1080p WEBRip 1400MB DD 5.1 x264-GalaxyRG[TGx]",
			expectedExtras: nil,
		},
		{
			releaseName: "Madame Web Sample 1080p WEBRip 1400MB DD 5.1 x264-GalaxyRG[TGx]",
			expectedExtras: strSlicePtr([]string{"Sample"}),
		},
		{
			releaseName: "AVATAR.Featurette.Creating.the.World.of.Pandora.1080p.H264.ITA.AC3.ENGAAC.PappaMux.mkv",
			expectedExtras: strSlicePtr([]string{"Featurette"}),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedExtras != nil {
			if !equalStringSlices(result.Extras, *tt.expectedExtras) {
				t.Fatalf("%s: Extras = %v, want %v", tt.releaseName, result.Extras, *tt.expectedExtras)
			}
		} else {
			if len(result.Extras) != 0 {
				t.Fatalf("%s: expected Extras to be empty, got %v", tt.releaseName, result.Extras)
			}
		}
	}
}
