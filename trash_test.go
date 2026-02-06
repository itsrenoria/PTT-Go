package ptt

import (
	"testing"
)

func TestTrashParser(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedTrash bool
	}{
		{
			releaseName: "(Hi10)_Re_Zero_Shin_Henshuu-ban_-_02v2_(720p)_(DDY)_(72006E34).mkv",
			expectedTrash: false,
		},
		{
			releaseName: "Anatomia De Grey - Temporada 19 [HDTV][Cap.1905][Castellano][www.AtomoHD.nu].avi",
			expectedTrash: false,
		},
		{
			releaseName: "[SubsPlease] Fairy Tail - 100 Years Quest - 05 (1080p) [1107F3A9].mkv",
			expectedTrash: false,
		},
		{
			releaseName: "Body.Cam.S08E07.1080p.WEB.h264-EDITH[EZTVx.to].mkv",
			expectedTrash: false,
		},
		{
			releaseName: "Body Cam (2020) [1080p] [WEBRip] [5.1] [YTS] [YIFY]",
			expectedTrash: false,
		},
		{
			releaseName: "Avengers Infinity War 2018 NEW PROPER 720p HD-CAM X264 HQ-CPG",
			expectedTrash: true,
		},
		{
			releaseName: "Venom: Let There Be Carnage (2021) English 720p CAMRip [NO LOGO]",
			expectedTrash: true,
		},
		{
			releaseName: "Oppenheimer (2023) NEW ENG 1080p HQ-CAM x264 AAC - HushRips",
			expectedTrash: true,
		},
		{
			releaseName: "Hatyapuri 2022 1080p CAMRp Bengali AAC H264 [2GB] - HDWebMovies",
			expectedTrash: true,
		},
		{
			releaseName: "Avengers: Infinity War (2018) 720p HQ New CAMRip Line Audios [Tamil + Telugu + Hindi + Eng] x264 1.2GB [Team TR]",
			expectedTrash: true,
		},
		{
			releaseName: "Brave.2012.R5.DVDRip.XViD.LiNE-UNiQUE",
			expectedTrash: true,
		},
		{
			releaseName: "Guardians of the Galaxy (CamRip / 2014)",
			expectedTrash: true,
		},
		{
			releaseName: "Guardians of the Galaxy (2014) 1080p BluRay 5.1 DTS-HD MA 7.1 [YTS] [YIFY]",
			expectedTrash: false,
		},
		{
			releaseName: "抓娃娃 Successor.2024.TC1080P.国语中字",
			expectedTrash: true,
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Trash != tt.expectedTrash {
			t.Fatalf("%s: Trash = %v, want %v", tt.releaseName, result.Trash, tt.expectedTrash)
		}
	}
}
