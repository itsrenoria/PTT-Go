package ptt

import (
	"testing"
)

func TestVolumeDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expected map[string]any
	}{
		{
			releaseName: "[MTBB] Sword Art Onlineː Alicization - Volume 2 (BD 1080p)",
			expected: map[string]any{"volumes": []int{2}},
		},
		{
			releaseName: "[Neutrinome] Sword Art Online Alicization Vol.2 - VOSTFR [1080p BDRemux] + DDL",
			expected: map[string]any{"volumes": []int{2}},
		},
		{
			releaseName: "[Mr. Kimiko] Oh My Goddess! - Vol. 7 [Kobo][2048px][CBZ]",
			expected: map[string]any{"volumes": []int{7}},
		},
		{
			releaseName: "[MTBB] Cross Game - Volume 1-3 (WEB 720p)",
			expected: map[string]any{"volumes": []int{1, 2, 3}},
		},
		{
			releaseName: "PIXAR SHORT FILMS COLLECTION - VOLS. 1 & 2 + - BDrip 1080p",
			expected: map[string]any{"volumes": []int{1, 2}},
		},
		{
			releaseName: "Altair - A Record of Battles Vol. 01-08 (Digital) (danke-Empire)",
			expected: map[string]any{"volumes": []int{1, 2, 3, 4, 5, 6, 7, 8}},
		},
		{
			releaseName: "Guardians of the Galaxy Vol. 2 (2017) 720p HDTC x264 MKVTV",
			expected: map[string]any{"title": "Guardians of the Galaxy Vol. 2", "volumes": nil},
		},
		{
			releaseName: "Kill Bill: Vol. 1 (2003) BluRay 1080p 5.1CH x264 Ganool",
			expected: map[string]any{"title": "Kill Bill: Vol. 1", "volumes": nil},
		},
		{
			releaseName: "[Valenciano] Aquarion EVOL - 22 [1080p][AV1 10bit][FLAC][Eng sub].mkv",
			expected: map[string]any{"title": "Aquarion EVOL", "volumes": nil},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		assertExpectedMap(t, tt.releaseName, result, tt.expected)
	}
}
