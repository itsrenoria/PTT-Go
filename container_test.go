package ptt

import (
	"testing"
)

func TestContainerDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedContainer string
	}{
		{
			releaseName: "Kevin Hart What Now (2016) 1080p BluRay x265 6ch -Dtech mkv",
			expectedContainer: "mkv",
		},
		{
			releaseName: "The Gorburger Show S01E05 AAC MP4-Mobile",
			expectedContainer: "mp4",
		},
		{
			releaseName: "[req]Night of the Lepus (1972) DVDRip XviD avi",
			expectedContainer: "avi",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Container != tt.expectedContainer {
			t.Fatalf("%s: Container = %q, want %q", tt.releaseName, result.Container, tt.expectedContainer)
		}
	}
}
