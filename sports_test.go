package ptt

import (
	"testing"
)

func TestRandomSportsParse(t *testing.T) {
	cases := []struct {
		releaseName string
		expected map[string]any
	}{
		{
			releaseName: "UFC.239.PPV.Jones.Vs.Santos.HDTV.x264-PUNCH[TGx]",
			expected: map[string]any{"title": "UFC 239 Jones Vs Santos", "seasons": []int{}, "episodes": []int{}, "languages": []string{}, "quality": "HDTV", "codec": "avc", "group": "PUNCH", "ppv": true},
		},
		{
			releaseName: "UFC.Fight.Night.158.Cowboy.vs.Gaethje.WEB.x264-PUNCH[TGx]",
			expected: map[string]any{"title": "UFC Fight Night 158 Cowboy vs Gaethje", "seasons": []int{}, "episodes": []int{}, "languages": []string{}, "quality": "WEB", "codec": "avc", "group": "PUNCH", "ppv": true},
		},
		{
			releaseName: "UFC 226 PPV Miocic vs Cormier HDTV x264-Ebi [TJET]",
			expected: map[string]any{"title": "UFC 226 Miocic vs Cormier", "seasons": []int{}, "episodes": []int{}, "languages": []string{}, "quality": "HDTV", "codec": "avc", "ppv": true},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		assertExpectedMap(t, tt.releaseName, result, tt.expected)
	}
}
