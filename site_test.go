package ptt

import (
	"testing"
)

func TestSiteGroupDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedSite *string
	}{
		{
			releaseName: "The.Expanse.S05E02.1080p.AMZN.WEB.DDP5.1.x264-NTb[eztv.re].mp4",
			expectedSite: strPtr("eztv.re"),
		},
		{
			releaseName: "www.1TamilBlasters.lat - Thuritham (2023) [Tamil - 2K QHD AVC UNTOUCHED - x264 - AAC - 3.4GB - ESub].mkv",
			expectedSite: strPtr("www.1TamilBlasters.lat"),
		},
		{
			releaseName: "www.1TamilMV.world - Raja Vikramarka (2024) Tamil HQ HDRip - 400MB - x264 - AAC - ESub.mkv",
			expectedSite: strPtr("www.1TamilMV.world"),
		},
		{
			releaseName: "Anatomia De Grey - Temporada 19 [HDTV][Cap.1905][Castellano][www.AtomoHD.nu].avi",
			expectedSite: strPtr("www.AtomoHD.nu"),
		},
		{
			releaseName: "[HD-ELITE.NET] -  The.Art.Of.The.Steal.2014.DVDRip.XviD.Dual.Aud",
			expectedSite: strPtr("HD-ELITE.NET"),
		},
		{
			releaseName: "[ Torrent9.cz ] The.InBetween.S01E10.FiNAL.HDTV.XviD-EXTREME.avi",
			expectedSite: strPtr("Torrent9.cz"),
		},
		{
			releaseName: "Jurassic.World.Dominion.CUSTOM.EXTENDED.2022.2160p.MULTi.VF2.UHD.Blu-ray.REMUX.HDR.DoVi.HEVC.DTS-X.DTS-HDHRA.7.1-MOONLY.mkv",
			expectedSite: nil,
		},
		{
			releaseName: "Last.Call.for.Istanbul.2023.1080p.NF.WEB-DL.DDP5.1.H.264.MKV.torrent",
			expectedSite: nil,
		},
		{
			releaseName: "[Naruto-Kun.Hu] Naruto - 061 [1080p].mkv",
			expectedSite: strPtr("Naruto-Kun.Hu"),
		},
		{
			releaseName: "www 1TamilMV ms - The Electric State (2025) HQ HDRip - x264 - [Tam + Tel + Hin] - AAC - 450MB - ESub mkv",
			expectedSite: strPtr("www 1TamilMV ms"),
		},
		{
			releaseName: "www 1TamilBlasters rodeo - The Electric State (2025) [1080p HQ HD AVC - x264 - [Tam + Tel + Hin + Eng(ATMOS)] - DDP5 1(640Kbps) - 6 6GB - ESub] mkv",
			expectedSite: strPtr("www 1TamilBlasters rodeo"),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedSite != nil {
			if result.Site != *tt.expectedSite {
				t.Fatalf("%s: Site = %q, want %q", tt.releaseName, result.Site, *tt.expectedSite)
			}
		} else {
			if result.Site != "" {
				t.Fatalf("%s: expected Site to be empty, got %q", tt.releaseName, result.Site)
			}
		}
	}
}
