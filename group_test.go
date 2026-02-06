package ptt

import (
	"testing"
)

func TestGroupDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedGroup *string
	}{
		{
			releaseName: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			expectedGroup: strPtr("HD2"),
		},
		{
			releaseName: "Gold 2016 1080p BluRay DTS-HD MA 5 1 x264-HDH",
			expectedGroup: strPtr("HDH"),
		},
		{
			releaseName: "Hercules (2014) 1080p BrRip H264 - YIFY",
			expectedGroup: strPtr("YIFY"),
		},
		{
			releaseName: "The.Expanse.S05E02.720p.WEB.x264-Worldmkv.mkv",
			expectedGroup: strPtr("Worldmkv"),
		},
		{
			releaseName: "The.Expanse.S05E02.PROPER.720p.WEB.h264-KOGi[rartv]",
			expectedGroup: strPtr("KOGi"),
		},
		{
			releaseName: "The.Expanse.S05E02.1080p.AMZN.WEB.DDP5.1.x264-NTb[eztv.re].mp4",
			expectedGroup: strPtr("NTb"),
		},
		{
			releaseName: "Western - L'homme qui n'a pas d'étoile-1955.Multi.DVD9",
			expectedGroup: nil,
		},
		{
			releaseName: "Power (2014) - S02E03.mp4",
			expectedGroup: nil,
		},
		{
			releaseName: "Power (2014) - S02E03",
			expectedGroup: nil,
		},
		{
			releaseName: "3-Nen D-Gumi Glass no Kamen - 13",
			expectedGroup: nil,
		},
		{
			releaseName: "3-Nen D-Gumi Glass no Kamen - Ep13",
			expectedGroup: nil,
		},
		{
			releaseName: "[AnimeRG] One Punch Man - 09 [720p].mkv",
			expectedGroup: strPtr("AnimeRG"),
		},
		{
			releaseName: "[Mazui]_Hyouka_-_03_[DF5E813A].mkv",
			expectedGroup: strPtr("Mazui"),
		},
		{
			releaseName: "[H3] Hunter x Hunter - 38 [1280x720] [x264]",
			expectedGroup: strPtr("H3"),
		},
		{
			releaseName: "[KNK E MMS Fansubs] Nisekoi - 20 Final [PT-BR].mkv",
			expectedGroup: strPtr("KNK E MMS Fansubs"),
		},
		{
			releaseName: "[ToonsHub] JUJUTSU KAISEN - S02E01 (Japanese 2160p x264 AAC) [Multi-Subs].mkv",
			expectedGroup: strPtr("ToonsHub"),
		},
		{
			releaseName: "[HD-ELITE.NET] -  The.Art.Of.The.Steal.2014.DVDRip.XviD.Dual.Aud",
			expectedGroup: nil,
		},
		{
			releaseName: "[Russ]Lords.Of.London.2014.XviD.H264.AC3-BladeBDP",
			expectedGroup: strPtr("BladeBDP"),
		},
		{
			releaseName: "Jujutsu Kaisen S02E01 2160p WEB H.265 AAC -Tsundere-Raws (B-Global).mkv",
			expectedGroup: strPtr("B-Global"),
		},
		{
			releaseName: "[DVD-RIP] Kaavalan (2011) Sruthi XVID [700Mb] [TCHellRaiser]",
			expectedGroup: nil,
		},
		{
			releaseName: "the-x-files-502.mkv",
			expectedGroup: nil,
		},
		{
			releaseName: "[ Torrent9.cz ] The.InBetween.S01E10.FiNAL.HDTV.XviD-EXTREME.avi",
			expectedGroup: strPtr("EXTREME"),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedGroup != nil {
			if result.Group != *tt.expectedGroup {
				t.Fatalf("%s: Group = %q, want %q", tt.releaseName, result.Group, *tt.expectedGroup)
			}
		} else {
			if result.Group != "" {
				t.Fatalf("%s: expected Group to be empty, got %q", tt.releaseName, result.Group)
			}
		}
	}
}
