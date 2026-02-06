package ptt

import (
	"testing"
)

func TestResolutionDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedResolution string
	}{
		{
			releaseName: "Annabelle.2014.1080p.PROPER.HC.WEBRip.x264.AAC.2.0-RARBG",
			expectedResolution: "1080p",
		},
		{
			releaseName: "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			expectedResolution: "720p",
		},
		{
			releaseName: "UFC 187 PPV 720P HDTV X264-KYR",
			expectedResolution: "720p",
		},
		{
			releaseName: "The Smurfs 2 2013 COMPLETE FULL BLURAY UHD (4K) - IPT EXCLUSIVE",
			expectedResolution: "2160p",
		},
		{
			releaseName: "Joker.2019.2160p.4K.BluRay.x265.10bit.HDR.AAC5.1",
			expectedResolution: "2160p",
		},
		{
			releaseName: "[Beatrice-Raws] Evangelion 3.333 You Can (Not) Redo [BDRip 3840x1632 HEVC TrueHD]",
			expectedResolution: "2160p",
		},
		{
			releaseName: "[Erai-raws] Evangelion 3.0 You Can (Not) Redo - Movie [1920x960][Multiple Subtitle].mkv",
			expectedResolution: "1080p",
		},
		{
			releaseName: "[JacobSwaggedUp] Kizumonogatari I: Tekketsu-hen (BD 1280x544) [MP4 Movie]",
			expectedResolution: "720p",
		},
		{
			releaseName: "UFC 187 PPV 720i HDTV X264-KYR",
			expectedResolution: "720i",
		},
		{
			releaseName: "IT Chapter Two.2019.7200p.AMZN WEB-DL.H264.[Eng Hin Tam Tel]DDP 5.1.MSubs.D0T.Telly",
			expectedResolution: "720p",
		},
		{
			releaseName: "Dumbo (1941) BRRip XvidHD 10800p-NPW",
			expectedResolution: "1080p",
		},
		{
			releaseName: "The Boys S04E01 E02 E03 4k to 1080p AMZN WEBrip x265 DDP5 1 D0c",
			expectedResolution: "1080p",
		},
		{
			releaseName: "Batman Returns 1992 4K Remastered BluRay 1080p DTS AC3 x264-MgB",
			expectedResolution: "1080p",
		},
		{
			releaseName: "Life After People (2008) [1080P.BLURAY] [720p] [BluRay] [YTS.MX]",
			expectedResolution: "720p",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Resolution != tt.expectedResolution {
			t.Fatalf("%s: Resolution = %q, want %q", tt.releaseName, result.Resolution, tt.expectedResolution)
		}
	}
}
