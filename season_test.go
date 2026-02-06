package ptt

import (
	"testing"
)

func TestSeasonDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedSeasons []int
	}{
		{
			releaseName: "2 сезон 24 серия.avi",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "2-06. Девичья сила.mkv",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "2. Discovery-Kak_ustroena_Vselennaya.(2.sezon_8.serii.iz.8).2012.XviD.HDTVRip.Krasnodarka",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "3 сезон",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "3Âº Temporada Bob esponja Pt-Br",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "4-13 Cursed (HD).m4v",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "13-13-13 2013 DVDrip x264 AAC-MiLLENiUM",
			expectedSeasons: []int{},
		},
		{
			releaseName: "24 Season 1-8 Complete with Subtitles",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			releaseName: "30 M0N3D4S ESP T01XE08.mkv",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Ace of the Diamond: 1st Season",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Ace of the Diamond: 2nd Season",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "Adventure Time 10 th season",
			expectedSeasons: []int{10},
		},
		{
			releaseName: "All of Us Are Dead . 2022 . S01 EP #1.2.mkv",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Beavis and Butt-Head - 1a. Temporada",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Boondocks, The - Seasons 1 + 2",
			expectedSeasons: []int{1, 2},
		},
		{
			releaseName: "breaking.bad.s01e01.720p.bluray.x264-reward",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Breaking Bad Complete Season 1 , 2 , 3, 4 ,5 ,1080p HEVC",
			expectedSeasons: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Bron - S4 - 720P - SweSub.mp4",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "clny.3x11m720p.es[www.planetatorrent.com].mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Coupling Season 1 - 4 Complete DVDRip - x264 - MKV by RiddlerA",
			expectedSeasons: []int{1, 2, 3, 4},
		},
		{
			releaseName: "DARKER THAN BLACK - S00E04 - Darker Than Black Gaiden OVA 3.mkv",
			expectedSeasons: []int{0},
		},
		{
			releaseName: "Desperate Housewives - Episode 1.22 - Goodbye for now.avi",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Discovery. Парни с Юкона / Yokon Men [06х01-08] (2017) HDTVRip от GeneralFilm | P1",
			expectedSeasons: []int{6},
		},
		{
			releaseName: "Doctor.Who.2005.8x11.Dark.Water.720p.HDTV.x264-FoV",
			expectedSeasons: []int{8},
		},
		{
			releaseName: "Doctor Who S01--S07--Complete with holiday episodes",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			releaseName: "Dragon Ball Super S01 E23 French 1080p HDTV H264-Kesni",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Dragon Ball [5.134] Preliminary Peril.mp4",
			expectedSeasons: []int{5},
		},
		{
			releaseName: "Elementar 3º Temporada Dublado",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Empty Nest Season 1 (1988 - 89) fiveofseven",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Eu, a Patroa e as Crianças  4° Temporada Completa - HDTV - Dublado",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "Friends.Complete.Series.S01-S10.720p.BluRay.2CH.x265.HEVC-PSA",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			releaseName: "Friends S04 Season 4 1080p 5.1Ch BluRay ReEnc-DeeJayAhmed",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "Futurama Season 1 2 3 4 5 6 7 + 4 Movies - threesixtyp",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			releaseName: "Game Of Thrones - Season 1 to 6 (Eng Subs)",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "Game Of Thrones Complete Season 1,2,3,4,5,6,7 406p mkv + Subs",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			releaseName: "Game of Thrones / Сезон: 1-8 / Серии: 1-73 из 73 [2011-2019, США, BDRip 1080p] MVO (LostFilm)",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			releaseName: "House MD All Seasons (1-8) 720p Ultra-Compressed",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			releaseName: "How I Met Your Mother Season 1, 2, 3, 4, 5, & 6 + Extras DVDRip",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "Juego de Tronos - Temp.2 [ALTA DEFINICION 720p][Cap.209][Spanish].mkv",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "Kyoukai no Rinne (TV) 3rd Season - 23 [1080p]",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Los Simpsons Temp 7 DVDrip Espanol De Espana",
			expectedSeasons: []int{7},
		},
		{
			releaseName: "Mad Men S02 Season 2 720p 5.1Ch BluRay ReEnc-DeeJayAhmed",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "MARATHON EPISODES/Orphan Black S3 Eps.05-08.mp4",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Mash S10E01b Thats Show Biz Part 2 1080p H.264 (moviesbyrizzo upload).mp4",
			expectedSeasons: []int{10},
		},
		{
			releaseName: "Merl - Temporada 1",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "My Little Pony - A Amizade é Mágica - T02E22.mp4",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "My Little Pony FiM - 6.01 - No Second Prances.mkv",
			expectedSeasons: []int{6},
		},
		{
			releaseName: "Naruto Shippuden Season 1:11",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
		},
		{
			releaseName: "Once Upon a Time [S01-07] (2011-2017) WEB-DLRip by Generalfilm",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			releaseName: "One Punch Man 01 - 12 Season 1 Complete [720p] [Eng Subs] [Xerxe:16",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Orange Is The New Black Season 5 Episodes 1-10 INCOMPLETE (LEAKED)",
			expectedSeasons: []int{5},
		},
		{
			releaseName: "Otchayannie.domochozyaiki.(8.sez.21.ser.iz.23).2012.XviD.HDTVRip.avi",
			expectedSeasons: []int{8},
		},
		{
			releaseName: "Perdidos: Lost: Castellano: Temporadas 1 2 3 4 5 6 (Serie Com",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "Ranma-12-86.mp4",
			expectedSeasons: []int{},
		},
		{
			releaseName: "S011E16.mkv",
			expectedSeasons: []int{11},
		},
		{
			releaseName: "Seinfeld S02 Season 2 720p WebRip ReEnc-DeeJayAhmed",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "Seinfeld Season 2 S02 720p AMZN WEBRip x265 HEVC Complete",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "Seizoen 22 - Zon & Maan Ultra Legendes/afl.18 Je ogen op de bal houden!.mp4",
			expectedSeasons: []int{22},
		},
		{
			releaseName: "Skam.S01-S02-S03.SweSub.720p.WEB-DL.H264",
			expectedSeasons: []int{1, 2, 3},
		},
		{
			releaseName: "Smallville (1x02 Metamorphosis).avi",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Sons of Anarchy Sn4 Ep14 HD-TV - To Be, Act 2, By Cool Release",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "South Park Complete Seasons 1: 11",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
		},
		{
			releaseName: "Stargate Atlantis ALL Seasons - S01 / S02 / S03 / S04 / S05",
			expectedSeasons: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Stargate Atlantis Complete (Season 1 2 3 4 5) 720p HEVC x265",
			expectedSeasons: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Teen Titans Season 1-5",
			expectedSeasons: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Teen Wolf - 04ª Temporada 720p",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "The.Man.In.The.High.Castle1x01.HDTV.XviD[www.DivxTotaL.com].avi",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "The Boondocks Season 1, 2 & 3",
			expectedSeasons: []int{1, 2, 3},
		},
		{
			releaseName: "The Boondocks Seasons 1-4 MKV",
			expectedSeasons: []int{1, 2, 3, 4},
		},
		{
			releaseName: "The Expanse Complete Seasons 01 & 02 1080p",
			expectedSeasons: []int{1, 2},
		},
		{
			releaseName: "The Nile Egypts Great River with Bettany Hughes Series 1 4of4 10",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "The Simpsons S28E21 720p HDTV x264-AVS",
			expectedSeasons: []int{28},
		},
		{
			releaseName: "The Simpsons Season 20 21 22 23 24 25 26 27 - threesixtyp",
			expectedSeasons: []int{20, 21, 22, 23, 24, 25, 26, 27},
		},
		{
			releaseName: "The Twilight Zone 1985 S01E22c The Library.mp4",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "The Twilight Zone 1985 S01E23a Shadow Play.mp4",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "The Walking Dead [Temporadas 1 & 2 Completas Em HDTV E Legena",
			expectedSeasons: []int{1, 2},
		},
		{
			releaseName: "Tokyo Ghoul Root A - 07 [S2-07] [Eng Sub] 480p [email protected]",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "Travelers - Seasons 1 and 2 - Mp4 x264 AC3 1080p",
			expectedSeasons: []int{1, 2},
		},
		{
			releaseName: "True Blood Season 1, 2, 3, 4, 5 & 6 + Extras BDRip TSV",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "Vikings 3 Temporada 720p",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Zvezdnie.Voiny.Voina.Klonov.3.sezon.22.seria.iz.22.XviD.HDRip.avi",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "[5.01] Weight Loss.avi",
			expectedSeasons: []int{5},
		},
		{
			releaseName: "[Erai-raws] Granblue Fantasy The Animation Season 2 - 08 [1080p][Multiple Subtitle].mkv",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "[Erai-raws] Granblue Fantasy The Animation Season 2 - 10 [1080p][Multiple Subtitle].mkv",
			expectedSeasons: []int{2},
		},
		{
			releaseName: "[Erai-raws] Shingeki no Kyojin Season 3 - 11 (BD 1080p Hi10 FLAC) [1FA13150].mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "[F-D] Fairy Tail Season 1 -6 + Extras [480P][Dual-Audio]",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "[FFA] Kiratto Pri☆chan Season 3 - 11 [1080p][HEVC].mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "[HR] Boku no Hero Academia 87 (S4-24) [1080p HEVC Multi-Subs] HR-GZ",
			expectedSeasons: []int{4},
		},
		{
			releaseName: "[SCY] Attack on Titan Season 3 - 11 (BD 1080p Hi10 FLAC) [1FA13150].mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Доктор Хаус 03-20.mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Друзья / Friends / Сезон: 1 / Серии: 1-24 из 24 [1994-1995, США, BDRip 720p] MVO + Original + Sub (Rus, Eng)",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Друзья / Friends / Сезон: 1, 2 / Серии: 1-24 из 24 [1994-1999, США, BDRip 720p] MVO",
			expectedSeasons: []int{1, 2},
		},
		{
			releaseName: "Интерны. Сезон №9. Серия №180.avi",
			expectedSeasons: []int{9},
		},
		{
			releaseName: "Комиссар Рекс 11-13.avi",
			expectedSeasons: []int{11},
		},
		{
			releaseName: "Леди Баг и Супер-Кот – Сезон 3, Эпизод 21 – Кукловод 2 [1080p].mkv",
			expectedSeasons: []int{3},
		},
		{
			releaseName: "Проклятие острова ОУК_ 5-й сезон 09-я серия_ Прорыв Дэна.avi",
			expectedSeasons: []int{5},
		},
		{
			releaseName: "Разрушители легенд. MythBusters. Сезон 15. Эпизод 09. Скрытая угроза (2015).avi",
			expectedSeasons: []int{15},
		},
		{
			releaseName: "Сезон 5/Серия 11.mkv",
			expectedSeasons: []int{5},
		},
		{
			releaseName: "Vikkatakavi 01E06.mkv",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Клинок, рассекающий демонов (ТВ-1) / Kimetsu no Yaiba / Demon Slayer [TV] [26 из 26] [RUS(ext), ENG, JAP+Sub] [2019, BDRip] [1080p]",
			expectedSeasons: []int{1},
		},
		{
			releaseName: "Swamp People 2010 Seasons 1 to 15 Complete 720p WEB x264 [i_c]",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		},
		{
			releaseName: "Swamp People - Season 1 to 6 Plus Specials - 720P - HDTV - X265-HEVC - O69",
			expectedSeasons: []int{1, 2, 3, 4, 5, 6},
		},
		{
			releaseName: "One.Piece.S004E111.Dash.For.a.Miracle!.Alabasta.Animal.Land!.1080p.NF.WEB-DL.DDP2.0.x264-KQRM.mkv",
			expectedSeasons: []int{4},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalIntSlices(result.Seasons, tt.expectedSeasons) {
			t.Fatalf("%s: Seasons = %v, want %v", tt.releaseName, result.Seasons, tt.expectedSeasons)
		}
	}
}
