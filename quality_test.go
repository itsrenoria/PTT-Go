package ptt

import (
	"testing"
)

func TestSourceDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedQuality string
	}{
		{
			releaseName: "Nocturnal Animals 2016 VFF 1080p BluRay DTS HEVC-HD2",
			expectedQuality: "BluRay",
		},
		{
			releaseName: "doctor_who_2005.8x12.death_in_heaven.720p_hdtv_x264-fov",
			expectedQuality: "HDTV",
		},
		{
			releaseName: "Rebecca.1940.720p.HDTVRip.HDCLUB",
			expectedQuality: "HDTVRip",
		},
		{
			releaseName: "Gossip Girl - 1ª Temporada. (SAT-Rip)",
			expectedQuality: "SATRip",
		},
		{
			releaseName: "A Stable Life S01E01 DVDRip x264-Ltu",
			expectedQuality: "DVDRip",
		},
		{
			releaseName: "The Vet Life S02E01 Dunk-A-Doctor 1080p ANPL WEB-DL AAC2 0 H 264-RTN",
			expectedQuality: "WEB-DL",
		},
		{
			releaseName: "Brown Nation S01E05 1080p WEBRip x264-JAWN",
			expectedQuality: "WEBRip",
		},
		{
			releaseName: "Star Wars The Last Jedi 2017 TeleSync AAC x264-MiniMe",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "The.Shape.of.Water.2017.DVDScr.XVID.AC3.HQ.Hive-CM8",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Cloudy With A Chance Of Meatballs 2 2013 720p PPVRip x264 AAC-FooKaS",
			expectedQuality: "PPVRip",
		},
		{
			releaseName: "The.OA.1x08.L.Io.Invisibile.ITA.WEBMux.x264-UBi.mkv",
			expectedQuality: "WEBMux",
		},
		{
			releaseName: "[UsifRenegade] Cardcaptor Sakura [BD][Remastered][1080p][HEVC_10Bit][Dual] + Movies",
			expectedQuality: "BDRip",
		},
		{
			releaseName: "[UsifRenegade] Cardcaptor Sakura - 54 [BD-RM][1080p][x265_10Bit][Dual_AAC].mkv",
			expectedQuality: "BDRip",
		},
		{
			releaseName: "Elvis & Nixon (MicroHD-1080p)",
			expectedQuality: "HDRip",
		},
		{
			releaseName: "Bohemian Rhapsody 2018.2160p.UHDrip.x265.HDR.DD+.5.1-DTOne",
			expectedQuality: "UHDRip",
		},
		{
			releaseName: "Blade.Runner.2049.2017.4K.UltraHD.BluRay.2160p.x264.TrueHD.Atmos",
			expectedQuality: "BluRay",
		},
		{
			releaseName: "Terminator.Dark.Fate.2019.2160p.UHD.BluRay.X265.10bit.HDR.TrueHD",
			expectedQuality: "BluRay",
		},
		{
			releaseName: "When We Were Boys 2013 BD Rip x264 titohmr",
			expectedQuality: "BDRip",
		},
		{
			releaseName: "Key.and.Peele.s03e09.720p.web.dl.mrlss.sujaidr (pimprg)",
			expectedQuality: "WEB-DL",
		},
		{
			releaseName: "Godzilla 2014 HDTS HC XVID AC3 ACAB",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "Harry Potter And The Half Blood Prince 2009 telesync aac -- king",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "Capitao.America.2.TS.BrunoG",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "Star Trek TS-Screener Spanish Alta-Calidad 2da Version 2009 - Me",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "Solo: A Star Wars Story (2018) English 720p TC x264 900MBTEAM TR",
			expectedQuality: "TeleCine",
		},
		{
			releaseName: "Alita Battle Angel 2019 720p HDTC-1XBET",
			expectedQuality: "TeleCine",
		},
		{
			releaseName: "My.Super.Ex.Girlfriend.FRENCH.TELECINE.XViD-VCDFRV",
			expectedQuality: "TeleCine",
		},
		{
			releaseName: "You're Next (2013) cam XVID",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Shes the one_2013(camrip)__TOPSIDER [email protected]",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Blair Witch 2016 HDCAM UnKnOwN",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Thor : Love and Thunder (2022) Hindi HQCAM x264 AAC - QRips.mkv",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Avatar The Way of Water (2022) 1080p HQ S-Print Dual Audio [Hindi   English] x264 AAC HC-Esub - CineVood.mkv",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Avatar The Way of Water (2022) 1080p S Print Dual Audio [Hindi   English] x264 AAC HC-Esub - CineVood.mkv",
			expectedQuality: "CAM",
		},
		{
			releaseName: "Good Deeds 2012 SCR XViD-KiNGDOM",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Genova DVD-Screener Spanish 2008",
			expectedQuality: "SCR",
		},
		{
			releaseName: "El Albergue Rojo BR-Screener Spanish 2007",
			expectedQuality: "SCR",
		},
		{
			releaseName: "The.Mysteries.of.Pittsburgh.LIMITED.SCREENER.XviD-COALiTiON [NOR",
			expectedQuality: "SCR",
		},
		{
			releaseName: "El.curioso.caso.de.benjamin.button-BRScreener-[EspaDivx.com].rar",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Thor- Love and Thunder (2022) Original Hindi Dubbed 1080p HQ PreDVD Rip x264 AAC [1.7 GB]- CineVood.mkv",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Black Panther Wakanda Forever 2022 Hindi 1080p PDVDRip x264 AAC CineVood.mkv",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Vampire in Vegas (2009) NL Subs DVDR DivXNL-Team",
			expectedQuality: "DVD",
		},
		{
			releaseName: "Звонок из прошлого / Kol / The Call (2020) WEB-DLRip | ViruseProject",
			expectedQuality: "WEB-DLRip",
		},
		{
			releaseName: "La nube (2020) [BluRay Rip][AC3 5.1 Castellano][www.maxitorrent.com]",
			expectedQuality: "BRRip",
		},
		{
			releaseName: "Joker.2019.2160p.BluRay.REMUX.HEVC.DTS-HD.MA.TrueHD.7.1.Atmos-FGT",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Warcraft 2016 1080p Blu-ray Remux AVC TrueHD Atmos-KRaLiMaRKo",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Joker.2019.UHD.BluRay.2160p.TrueHD.Atmos.7.1.HEVC.REMUX-JAT",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Spider-Man No Way Home.2022.REMUX.1080p.Bluray.DTS-HD.MA.5.1.AVC-EVO[TGx]",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Son of God 2014 HDR BDRemux 1080p.mkv",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Peter Rabbit 2 [4K UHDremux][2160p][HDR10][DTS-HD 5.1 Castellano-TrueHD 7.1-Ingles+Subs][ES-EN]",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Snatch cerdos y diamantes [4KUHDremux 2160p][Castellano AC3 5.1-Ingles TrueHD 7.1+Subs]",
			expectedQuality: "BluRay REMUX",
		},
		{
			releaseName: "Троя / Troy [2004 HDDVDRip-AVC] Dub + Original + Sub]",
			expectedQuality: "DVDRip",
		},
		{
			releaseName: "Структура момента (Расим Исмайлов) [1980, Драма, VHSRip]",
			expectedQuality: "VHSRip",
		},
		{
			releaseName: "Мужчины без женщин (Альгимантас Видугирис) [1981, Драма, VHS]",
			expectedQuality: "VHS",
		},
		{
			releaseName: "Преферанс по пятницам (Игорь Шешуков) [1984, Детектив, DVB]",
			expectedQuality: "HDTV",
		},
		{
			releaseName: "Соперницы (Алексей Дмитриев) [1929, драма, WEB-DLRip]",
			expectedQuality: "WEB-DLRip",
		},
		{
			releaseName: "Dragon Blade (2015) HDTSRip Exclusive",
			expectedQuality: "TeleSync",
		},
		{
			releaseName: "Criminal (2016) Hindi Dubbed HDTCRip",
			expectedQuality: "TeleCine",
		},
		{
			releaseName: "Avatar La Voie de l'eau.FRENCH.CAMHD.H264.AAC",
			expectedQuality: "CAM",
		},
		{
			releaseName: "www.1TamilBlasters.link - Indian 2 (2024) [Tamil - 1080p Proper HQ PRE-HDRip - x264 - AAC - 6.3GB - HQ Real Audio].mkv",
			expectedQuality: "SCR",
		},
		{
			releaseName: "Companion.2025.1080p.HDSCR.x264-Nuxl.mkv",
			expectedQuality: "SCR",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if result.Quality != tt.expectedQuality {
			t.Fatalf("%s: Quality = %q, want %q", tt.releaseName, result.Quality, tt.expectedQuality)
		}
	}
}
