package ptt

import (
	"testing"
)

func TestNetworkCodecDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedNetwork *string
		expectedTitle string
	}{
		{
			releaseName: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			expectedNetwork: nil,
			expectedTitle: "Nocturnal Animals",
		},
		{
			releaseName: "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			expectedNetwork: nil,
			expectedTitle: "doctor who",
		},
		{
			releaseName: "The Vet Life S02E01 Dunk-A-Doctor 1080p ANPL WEB-DL AAC2 0 H 264-RTN",
			expectedNetwork: strPtr("Animal Planet"),
			expectedTitle: "The Vet Life",
		},
		{
			releaseName: "Gotham S03E17 XviD-AFG",
			expectedNetwork: nil,
			expectedTitle: "Gotham",
		},
		{
			releaseName: "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			expectedNetwork: nil,
			expectedTitle: "Jimmy Kimmel",
		},
		{
			releaseName: "[Anime Time] Re Zero kara Hajimeru Isekai Seikatsu (Season 2 Part 1) [1080p][HEVC10bit x265][Multi Sub]",
			expectedNetwork: nil,
			expectedTitle: "Re Zero kara Hajimeru Isekai Seikatsu",
		},
		{
			releaseName: "[naiyas] Fate Stay Night - Unlimited Blade Works Movie [BD 1080P HEVC10 QAACx2 Dual Audio]",
			expectedNetwork: nil,
			expectedTitle: "Fate Stay Night - Unlimited Blade Works Movie",
		},
		{
			releaseName: "Extraction.2020.720p.NF.WEB-DL.Dual.Atmos.5.1.x264-BonsaiHD",
			expectedNetwork: strPtr("Netflix"),
			expectedTitle: "Extraction",
		},
		{
			releaseName: "Guilty (2020) NF Original 720p WEBRip [Hindi + English] AAC DD-5.1 ESub x264 - Shadow.mkv",
			expectedNetwork: strPtr("Netflix"),
			expectedTitle: "Guilty",
		},
		{
			releaseName: "The.Bear.S03.COMPLETE.1080p.HULU.WEB.H264-SuccessfulCrab[TGx]",
			expectedNetwork: strPtr("Hulu"),
			expectedTitle: "The Bear",
		},
		{
			releaseName: "Futurama.S08E03.How.the.West.Was.1010001.1080p.HULU.WEB-DL.DDP5.1.H.264-FLUX.mkv",
			expectedNetwork: strPtr("Hulu"),
			expectedTitle: "Futurama",
		},
		{
			releaseName: "Amazon.Queen.2021.720p.AMZN.WEBRip.800MB.x264-GalaxyRG",
			expectedNetwork: strPtr("Amazon"),
			expectedTitle: "Amazon Queen",
		},
		{
			releaseName: "The.Mummy.2017.1080p.AMZN.WEBRip.DD5.1.H.264-GalaxyRG",
			expectedNetwork: strPtr("Amazon"),
			expectedTitle: "The Mummy",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedNetwork != nil {
			if result.Network != *tt.expectedNetwork {
				t.Fatalf("%s: Network = %q, want %q", tt.releaseName, result.Network, *tt.expectedNetwork)
			}
		} else {
			if result.Network != "" {
				t.Fatalf("%s: expected Network to be empty, got %q", tt.releaseName, result.Network)
			}
		}
		if result.Title != tt.expectedTitle {
			t.Fatalf("%s: Title = %q, want %q", tt.releaseName, result.Title, tt.expectedTitle)
		}
	}
}
