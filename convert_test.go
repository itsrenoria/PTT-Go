package ptt

import (
	"testing"
)

func TestConvertDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedConvert bool
	}{
		{
			releaseName: "Better.Call.Saul.S03E04.CONVERT.720p.WEB.h264-TBS",
			expectedConvert: true,
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedConvert: false,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Convert != tt.expectedConvert {
			t.Fatalf("%s: Convert = %v, want %v", tt.releaseName, result.Convert, tt.expectedConvert)
		}
	}
}
