package ptt

import (
	"testing"
)

func TestAudioDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedAudio *[]string
	}{
		{
			releaseName: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			expectedAudio: strSlicePtr([]string{"DTS Lossy"}),
		},
		{
			releaseName: "Gold 2016 1080p BluRay DTS-HD MA 5 1 x264-HDH",
			expectedAudio: strSlicePtr([]string{"DTS Lossless"}),
		},
		{
			releaseName: "Rain Man 1988 REMASTERED 1080p BRRip x264 AAC-m2g",
			expectedAudio: strSlicePtr([]string{"AAC"}),
		},
		{
			releaseName: "The Vet Life S02E01 Dunk-A-Doctor 1080p ANPL WEB-DL AAC2 0 H 264-RTN",
			expectedAudio: strSlicePtr([]string{"AAC"}),
		},
		{
			releaseName: "Jimmy Kimmel 2017 05 03 720p HDTV DD5 1 MPEG2-CTL",
			expectedAudio: strSlicePtr([]string{"Dolby Digital"}),
		},
		{
			releaseName: "A Dog's Purpose 2016 BDRip 720p X265 Ac3-GANJAMAN",
			expectedAudio: strSlicePtr([]string{"Dolby Digital"}),
		},
		{
			releaseName: "Retroactive 1997 BluRay 1080p AC-3 HEVC-d3g",
			expectedAudio: strSlicePtr([]string{"Dolby Digital"}),
		},
		{
			releaseName: "Tempete 2016-TrueFRENCH-TVrip-H264-mp3",
			expectedAudio: strSlicePtr([]string{"MP3"}),
		},
		{
			releaseName: "Detroit.2017.BDRip.MD.GERMAN.x264-SPECTRE",
			expectedAudio: nil,
		},
		{
			releaseName: "The Blacklist S07E04 (1080p AMZN WEB-DL x265 HEVC 10bit EAC-3 5.1)[Bandi]",
			expectedAudio: strSlicePtr([]string{"Dolby Digital Plus"}),
		},
		{
			releaseName: "Condor.S01E03.1080p.WEB-DL.x265.10bit.EAC3.6.0-Qman[UTR].mkv",
			expectedAudio: strSlicePtr([]string{"Dolby Digital Plus"}),
		},
		{
			releaseName: "The 13 Ghosts of Scooby-Doo (1985) S01 (1080p AMZN Webrip x265 10bit EAC-3 2.0 - Frys) [TAoE]",
			expectedAudio: strSlicePtr([]string{"Dolby Digital Plus"}),
		},
		{
			releaseName: "[Thund3r3mp3ror] Attack on Titan - 23.mp4",
			expectedAudio: nil,
		},
		{
			releaseName: "Buttobi!! CPU - 02 (DVDRip 720x480p x265 HEVC AC3x2 2.0x2)(Dual Audio)[sxales].mkv",
			expectedAudio: strSlicePtr([]string{"Dolby Digital"}),
		},
		{
			releaseName: "[naiyas] Fate Stay Night - Unlimited Blade Works Movie [BD 1080P HEVC10 QAACx2 Dual Audio]",
			expectedAudio: strSlicePtr([]string{"AAC"}),
		},
		{
			releaseName: "Sakura Wars the Movie (2001) (BDRip 1920x1036p x265 HEVC FLACx2, AC3 2.0+5.1x2)(Dual Audio)[sxales].mkv",
			expectedAudio: strSlicePtr([]string{"FLAC", "Dolby Digital"}),
		},
		{
			releaseName: "Spider-Man.No.Way.Home.2021.2160p.BluRay.REMUX.HEVC.TrueHD.7.1.Atmos-FraMeSToR",
			expectedAudio: strSlicePtr([]string{"Atmos", "TrueHD"}),
		},
		{
			releaseName: "Monk.S01.1080p.AMZN.WEBRip.DDP2.0.x264-AJP69[rartv]",
			expectedAudio: strSlicePtr([]string{"Dolby Digital Plus"}),
		},
		{
			releaseName: "Monk.S01E01E02.1080p.WEB-DL.DD2.0.x264-AJP69.mkv",
			expectedAudio: strSlicePtr([]string{"Dolby Digital"}),
		},
		{
			releaseName: "Outlaw Star - 23 (BDRip 1440x1080p x265 HEVC AC3, FLACx2 2.0x3)(Dual Audio)[sxales].mkv",
			expectedAudio: strSlicePtr([]string{"FLAC", "Dolby Digital"}),
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if tt.expectedAudio != nil {
			if !equalStringSlices(result.Audio, *tt.expectedAudio) {
				t.Fatalf("%s: Audio = %v, want %v", tt.releaseName, result.Audio, *tt.expectedAudio)
			}
		} else {
			if len(result.Audio) != 0 {
				t.Fatalf("%s: expected Audio to be empty, got %v", tt.releaseName, result.Audio)
			}
		}
	}
}

func TestAudioDetectionWithoutEpisode(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedAudio []string
	}{
		{
			releaseName: "Macross ~ Do You Remember Love (1984) (BDRip 1920x1036p x265 HEVC DTS-HD MA, FLAC, AC3x2 5.1+2.0x3)(Dual Audio)[sxales].mkv",
			expectedAudio: []string{"DTS Lossless", "FLAC", "Dolby Digital"},
		},
		{
			releaseName: "Escaflowne (2000) (BDRip 1896x1048p x265 HEVC TrueHD, FLACx3, AC3 5.1x2+2.0x3)(Triple Audio)[sxales].mkv",
			expectedAudio: []string{"TrueHD", "FLAC", "Dolby Digital"},
		},
		{
			releaseName: "[SAD] Inuyasha - The Movie 4 - Fire on the Mystic Island [BD 1920x1036 HEVC10 FLAC2.0x2] [84E9A4A1].mkv",
			expectedAudio: []string{"FLAC"},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.Audio, tt.expectedAudio) {
			t.Fatalf("%s: Audio = %v, want %v", tt.releaseName, result.Audio, tt.expectedAudio)
		}
		if len(result.Episodes) != 0 {
			t.Fatalf("%s: expected episodes to be empty, got %v", tt.releaseName, result.Episodes)
		}
	}
}

func TestAudioDetectionWithEpisode(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedAudio []string
		expectedEpisode []int
	}{
		{
			releaseName: "Outlaw Star - 23 (BDRip 1440x1080p x265 HEVC AC3, FLACx2 2.0x3)(Dual Audio)[sxales].mkv",
			expectedAudio: []string{"FLAC", "Dolby Digital"},
			expectedEpisode: []int{23},
		},
		{
			releaseName: "Buttobi!! CPU - 02 (DVDRip 720x480p x265 HEVC AC3x2 2.0x2)(Dual Audio)[sxales].mkv",
			expectedAudio: []string{"Dolby Digital"},
			expectedEpisode: []int{2},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.Audio, tt.expectedAudio) {
			t.Fatalf("%s: Audio = %v, want %v", tt.releaseName, result.Audio, tt.expectedAudio)
		}
		if !equalIntSlices(result.Episodes, tt.expectedEpisode) {
			t.Fatalf("%s: Episodes = %v, want %v", tt.releaseName, result.Episodes, tt.expectedEpisode)
		}
	}
}

func TestDtsSeparation(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedAudio []string
		expectedTitle string
	}{
		{
			releaseName: "The Shawshank Redemption 1994.MULTi.1080p.Blu-ray.DTS-HDMA.5.1.HEVC-DDR[EtHD]",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "The Shawshank Redemption",
		},
		{
			releaseName: "Oppenheimer.2023.BluRay.1080p.DTS-HD.MA.5.1.AVC.REMUX-FraMeSToR.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Oppenheimer",
		},
		{
			releaseName: "Guardians.of.the.Galaxy.Vol.3.2023.BluRay.1080p.DTS-HD.MA.7.1.x264-MTeam[TGx]",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Guardians of the Galaxy Vol 3",
		},
		{
			releaseName: "Oppenheimer.2023.2160p.MA.WEB-DL.DUAL.DTS.HD.MA.5.1+DD+5.1.DV-HDR.H.265-TheBiscuitMan.mkv",
			expectedAudio: []string{"DTS Lossless", "Dolby Digital Plus"},
			expectedTitle: "Oppenheimer",
		},
		{
			releaseName: "The.Equalizer.3.2023.BluRay.1080p.DTS-HD.MA.5.1.x264-MTeam",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "The Equalizer 3",
		},
		{
			releaseName: "Point.Break.1991.2160p.Blu-ray.Remux.DV.HDR.HEVC.DTS-HD.MA.5.1-CiNEPHiLES.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Point Break",
		},
		{
			releaseName: "The.Mechanic.2011.2160p.UHD.Blu-ray.Remux.DV.HDR.HEVC.DTS-HD.MA.5.1-CiNEPHiLES.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "The Mechanic",
		},
		{
			releaseName: "Face.Off.1997.UHD.BluRay.2160p.DTS-HD.MA.5.1.DV.HEVC.REMUX-FraMeSToR.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Face Off",
		},
		{
			releaseName: "Killers of the Flower Moon 2023 2160p UHD Blu-ray Remux HEVC DV DTS-HD MA 5.1-HDT.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Killers of the Flower Moon",
		},
		{
			releaseName: "Ghostbusters.Frozen.Empire.2024.1080p.BluRay.ENG.LATINO.HINDI.ITA.DTS-HD.Master.5.1.H264-BEN.THE.MEN",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Ghostbusters Frozen Empire",
		},
		{
			releaseName: "How.To.Train.Your.Dragon.2.2014.1080p.BluRay.ENG.LATINO.DTS-HD.Master.H264-BEN.THE.MEN",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "How To Train Your Dragon 2",
		},
		{
			releaseName: "【高清影视之家发布 www.HDBTHD.com】奥本海默[IMAX满屏版][简繁英字幕].Oppenheimer.2023.IMAX.2160p.BluRay.x265.10bit.DTS-HD.MA.5.1-CTRLHD",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "高清影视之家发布",
		},
		{
			releaseName: "Ocean's.Thirteen.2007.UHD.BluRay.2160p.DTS-HD.MA.5.1.DV.HEVC.HYBRID.REMUX-FraMeSToR.mkv",
			expectedAudio: []string{"DTS Lossless"},
			expectedTitle: "Ocean's Thirteen",
		},
		{
			releaseName: "Sleepy.Hollow.1999.BluRay.1080p.2Audio.DTS-HD.HR.5.1.x265.10bit-ALT",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "Sleepy Hollow",
		},
		{
			releaseName: "The Flash 2023 WEBRip 1080p DTS DD+ 5.1 Atmos x264-MgB",
			expectedAudio: []string{"DTS Lossy", "Atmos", "Dolby Digital Plus"},
			expectedTitle: "The Flash",
		},
		{
			releaseName: "Indiana Jones and the Last Crusade 1989 BluRay 1080p DTS AC3 x264-MgB",
			expectedAudio: []string{"DTS Lossy", "Dolby Digital"},
			expectedTitle: "Indiana Jones and the Last Crusade",
		},
		{
			releaseName: "2012.London.Olympics.BBC.Bluray.Set.1080p.DTS-HD",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "London Olympics BBC",
		},
		{
			releaseName: "www.1TamilMV.phd - Oppenheimer (2023) English BluRay - 1080p - x264 - (DTS 5.1) - 7.3GB - ESub.mkv",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "Oppenheimer",
		},
		{
			releaseName: "【高清影视之家发布 www.HDBTHD.com】年会不能停！[60帧率版本][国语音轨+中文字幕].Johnny.Keep.Walking.2023.60FPS.2160p.WEB-DL.H265.10bit.DTS.5.1-GPTHD",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "高清影视之家发布",
		},
		{
			releaseName: "Big.Stan.2007.1080p.BluRay.Remux.DTS-HD.HR.5.1",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "Big Stan",
		},
		{
			releaseName: "Ditched.2022.1080p.Bluray.DTS-HD.HR.5.1.X264-EVO[TGx]",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "Ditched",
		},
		{
			releaseName: "Basic.Instinct.1992.Unrated.Directors.Cut.Bluray.1080p.DTS-HD-HR-6.1.x264-Grym@BTNET",
			expectedAudio: []string{"DTS Lossy"},
			expectedTitle: "Basic Instinct",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.Audio, tt.expectedAudio) {
			t.Fatalf("%s: Audio = %v, want %v", tt.releaseName, result.Audio, tt.expectedAudio)
		}
		if result.Title != tt.expectedTitle {
			t.Fatalf("%s: Title = %q, want %q", tt.releaseName, result.Title, tt.expectedTitle)
		}
	}
}

func TestDdpSeparation(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedAudio []string
	}{
		{
			releaseName: "Madame Web (2024) 1080p HINDI ENGLISH 10bit AMZN WEBRip DDP5 1 x265 HEVC - PSA Shadow",
			expectedAudio: []string{"Dolby Digital Plus"},
		},
		{
			releaseName: "[www.1TamilMV.pics]_The.Great.Indian.Suicide.2023.Tamil.TRUE.WEB-DL.4K.SDR.HEVC.(DD+5.1.384Kbps.&.AAC).3.2GB.ESub.mkv",
			expectedAudio: []string{"TrueHD", "Dolby Digital Plus", "AAC"},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.Audio, tt.expectedAudio) {
			t.Fatalf("%s: Audio = %v, want %v", tt.releaseName, result.Audio, tt.expectedAudio)
		}
	}
}
