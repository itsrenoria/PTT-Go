package ptt

import (
	"testing"
)

func TestHdrDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedHdr []string
	}{
		{
			releaseName: "The.Mandalorian.S01E06.4K.HDR.2160p 4.42GB",
			expectedHdr: []string{"HDR"},
		},
		{
			releaseName: "Spider-Man - Complete Movie Collection (2002-2022) 1080p.HEVC.HDR10.1920x800.x265. DTS-HD",
			expectedHdr: []string{"HDR"},
		},
		{
			releaseName: "Bullet.Train.2022.2160p.AMZN.WEB-DL.x265.10bit.HDR10Plus.DDP5.1-SMURF",
			expectedHdr: []string{"HDR10+"},
		},
		{
			releaseName: "Belle (2021) 2160p 10bit 4KLight DOLBY VISION BluRay DDP 7.1 x265-QTZ",
			expectedHdr: []string{"DV"},
		},
		{
			releaseName: "Андор / Andor [01x01-03 из 12] (2022) WEB-DL-HEVC 2160p | 4K | Dolby Vision TV | NewComers, HDRezka Studio",
			expectedHdr: []string{"DV"},
		},
		{
			releaseName: "АBullet.Train.2022.2160p.WEB-DL.DDP5.1.DV.MKV.x265-NOGRP",
			expectedHdr: []string{"DV"},
		},
		{
			releaseName: "Bullet.Train.2022.2160p.WEB-DL.DoVi.DD5.1.HEVC-EVO[TGx]",
			expectedHdr: []string{"DV"},
		},
		{
			releaseName: "Спайдерхед / Spiderhead (2022) WEB-DL-HEVC 2160p | 4K | HDR | Dolby Vision Profile 8 | P | NewComers, Jaskier",
			expectedHdr: []string{"DV", "HDR"},
		},
		{
			releaseName: "House.of.the.Dragon.S01E07.2160p.10bit.HDR.DV.WEBRip.6CH.x265.HEVC-PSA",
			expectedHdr: []string{"DV", "HDR"},
		},
		{
			releaseName: "Флешбэк / Memory (2022) WEB-DL-HEVC 2160p | 4K | HDR | HDR10+ | Dolby Vision Profile 8 | Pazl Voice",
			expectedHdr: []string{"DV", "HDR10+", "HDR"},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.HDR, tt.expectedHdr) {
			t.Fatalf("%s: HDR = %v, want %v", tt.releaseName, result.HDR, tt.expectedHdr)
		}
	}
}
