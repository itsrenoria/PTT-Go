package ptt

import (
	"testing"
)

func TestEpisodeCodeDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedEpisodeCode *string
	}{
		{
			releaseName: "[CBM]_Medaka_Box_-_11_-_This_Is_the_End!!_[720p]_[436E0E90].mkv",
			expectedEpisodeCode: strPtr("436E0E90"),
		},
		{
			releaseName: "[Final8]Suisei no Gargantia - 05 (BD 10-bit 1920x1080 x264 FLAC)[E0B15ACF].mkv",
			expectedEpisodeCode: strPtr("E0B15ACF"),
		},
		{
			releaseName: "[Golumpa] Fairy Tail - 214 [FuniDub 720p x264 AAC] [5E46AC39].mkv",
			expectedEpisodeCode: strPtr("5E46AC39"),
		},
		{
			releaseName: "[ACX]El_Cazador_de_la_Bruja_-_19_-_A_Man_Who_Protects_[SSJ_Saiyan_Elite]_[9E199846].mkv",
			expectedEpisodeCode: strPtr("9E199846"),
		},
		{
			releaseName: "Gankutsuou.-.The.Count.Of.Monte.Cristo[2005].-.04.-.[720p.BD.HEVC.x265].[FLAC].[Jd].[DHD].[b6e6e648].mkv",
			expectedEpisodeCode: strPtr("B6E6E648"),
		},
		{
			releaseName: "[D0ugyB0y] Nanatsu no Taizai Fundo no Shinpan - 01 (1080p WEB NF x264 AAC[9CC04E06]).mkv",
			expectedEpisodeCode: strPtr("9CC04E06"),
		},
		{
			releaseName: "[ACX]El_Cazador_de_la_Bruja_-_19_-_A_Man_Who_Protects_[SSJ_Saiyan_Elite]_[9E199846].mkv",
			expectedEpisodeCode: strPtr("9E199846"),
		},
		{
			releaseName: "(Hi10)_Re_Zero_Shin_Henshuu-ban_-_02v2_(720p)_(DDY)_(72006E34).mkv",
			expectedEpisodeCode: strPtr("72006E34"),
		},
		{
			releaseName: "[Erai-raws] Evangelion 3.0 You Can (Not) Redo - Movie [1920x960][Multiple Subtitle].mkv",
			expectedEpisodeCode: nil,
		},
		{
			releaseName: "BLACK PANTHER - Wakanda Forever (2022) 10bit.m1080p.BRRip.H265.MKV.AC3-5.1 DUBPL-ENG-NapisyPL [StarLord]",
			expectedEpisodeCode: nil,
		},
		{
			releaseName: "Lost.[Perdidos].6x05.HDTV.XviD.[www.DivxTotaL.com].avi",
			expectedEpisodeCode: nil,
		},
		{
			releaseName: "[Exiled-Destiny]_Tokyo_Underground_Ep02v2_(41858470).mkv",
			expectedEpisodeCode: strPtr("41858470"),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedEpisodeCode != nil {
			if result.EpisodeCode != *tt.expectedEpisodeCode {
				t.Fatalf("%s: EpisodeCode = %q, want %q", tt.releaseName, result.EpisodeCode, *tt.expectedEpisodeCode)
			}
		} else {
			if result.EpisodeCode != "" {
				t.Fatalf("%s: expected EpisodeCode to be empty, got %q", tt.releaseName, result.EpisodeCode)
			}
		}
	}
}
