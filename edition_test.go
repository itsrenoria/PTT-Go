package ptt

import (
	"testing"
)

func TestExtendedDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedEdition *string
	}{
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedEdition: strPtr("Extended Edition"),
		},
		{
			releaseName: "Mary.Poppins.1964.50th.ANNIVERSARY.EDITION.REMUX.1080p.Bluray.AVC.DTS-HD.MA.5.1-LEGi0N",
			expectedEdition: strPtr("Anniversary Edition"),
		},
		{
			releaseName: "The.Lord.of.the.Rings.The.Fellowship.of.the.Ring.2001.EXTENDED.2160p.UHD.BluRay.x265.10bit.HDR.TrueHD.7.1.Atmos-BOREDOR",
			expectedEdition: strPtr("Extended Edition"),
		},
		{
			releaseName: "The.Lord.of.the.Rings.The.Motion.Picture.Trilogy.Extended.Editions.2001-2003.1080p.BluRay.x264.DTS-WiKi",
			expectedEdition: strPtr("Extended Edition"),
		},
		{
			releaseName: "Better.Call.Saul.S03E04.CONVERT.720p.WEB.h264-TBS",
			expectedEdition: nil,
		},
		{
			releaseName: "The Fifth Element 1997 REMASTERED MULTi 1080p BluRay HDLight AC3 x264 Zone80",
			expectedEdition: strPtr("Remastered"),
		},
		{
			releaseName: "Predator 1987 REMASTER MULTi 1080p BluRay x264 FiDELiO",
			expectedEdition: strPtr("Remastered"),
		},
		{
			releaseName: "Have I Got News For You S53E02 EXTENDED 720p HDTV x264-QPEL",
			expectedEdition: strPtr("Extended Edition"),
		},
		{
			releaseName: "Uncut.Gems.2019.1080p.NF.WEB-DL.DDP5.1.x264-NTG",
			expectedEdition: nil,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedEdition != nil {
			if result.Edition != *tt.expectedEdition {
				t.Fatalf("%s: Edition = %q, want %q", tt.releaseName, result.Edition, *tt.expectedEdition)
			}
		} else {
			if result.Edition != "" {
				t.Fatalf("%s: expected Edition to be empty, got %q", tt.releaseName, result.Edition)
			}
		}
	}
}
