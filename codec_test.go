package ptt

import (
	"testing"
)

func TestCodecDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedCodec *string
		expectedBitDepth *string
	}{
		{
			releaseName: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			expectedCodec: strPtr("hevc"),
			expectedBitDepth: nil,
		},
		{
			releaseName: "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			expectedCodec: strPtr("avc"),
			expectedBitDepth: nil,
		},
		{
			releaseName: "The Vet Life S02E01 Dunk-A-Doctor 1080p ANPL WEB-DL AAC2 0 H 264-RTN",
			expectedCodec: strPtr("avc"),
			expectedBitDepth: nil,
		},
		{
			releaseName: "Gotham S03E17 XviD-AFG",
			expectedCodec: strPtr("xvid"),
			expectedBitDepth: nil,
		},
		{
			releaseName: "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			expectedCodec: strPtr("mpeg"),
			expectedBitDepth: nil,
		},
		{
			releaseName: "[Anime Time] Re Zero kara Hajimeru Isekai Seikatsu (Season 2 Part 1) [1080p][HEVC10bit x265][Multi Sub]",
			expectedCodec: strPtr("hevc"),
			expectedBitDepth: strPtr("10bit"),
		},
		{
			releaseName: "[naiyas] Fate Stay Night - Unlimited Blade Works Movie [BD 1080P HEVC10 QAACx2 Dual Audio]",
			expectedCodec: strPtr("hevc"),
			expectedBitDepth: strPtr("10bit"),
		},
		{
			releaseName: "[DB]_Bleach_264_[012073FE].avi",
			expectedCodec: nil,
			expectedBitDepth: nil,
		},
		{
			releaseName: "[DB]_Bleach_265_[B4A04EC9].avi",
			expectedCodec: nil,
			expectedBitDepth: nil,
		},
		{
			releaseName: "Mad.Max.Fury.Road.2015.1080p.BluRay.DDP5.1.x265.10bit-GalaxyRG265[TGx]",
			expectedCodec: strPtr("hevc"),
			expectedBitDepth: strPtr("10bit"),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedCodec != nil {
			if result.Codec != *tt.expectedCodec {
				t.Fatalf("%s: Codec = %q, want %q", tt.releaseName, result.Codec, *tt.expectedCodec)
			}
		} else {
			if result.Codec != "" {
				t.Fatalf("%s: expected Codec to be empty, got %q", tt.releaseName, result.Codec)
			}
		}
		if tt.expectedBitDepth != nil {
			if result.BitDepth != *tt.expectedBitDepth {
				t.Fatalf("%s: BitDepth = %q, want %q", tt.releaseName, result.BitDepth, *tt.expectedBitDepth)
			}
		} else {
			// skip nil check
		}
	}
}
