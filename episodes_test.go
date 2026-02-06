package ptt

import (
	"testing"
)

func TestEpisodeParser(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedEpisode []int
	}{
		{
			releaseName: "(Hi10)_Re_Zero_Shin_Henshuu-ban_-_02v2_(720p)_(DDY)_(72006E34).mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "004 - Male Unbonding - [DVD].avi",
			expectedEpisode: []int{4},
		},
		{
			releaseName: "02 The Invitation.mp4",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "09 Movie - Dragon Ball Z - Bojack Unbound",
			expectedEpisode: []int{},
		},
		{
			releaseName: "2-06. Девичья сила.mkv",
			expectedEpisode: []int{6},
		},
		{
			releaseName: "3-Nen D-Gumi Glass no Kamen - 13 [480p]",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "4-13 Cursed (HD)",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "4-13 Cursed (HD).m4v",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "22-7 (Season 1) (1080p)(HEVC x265 10bit)(Eng-Subs)-Judas[TGx] ⭐",
			expectedEpisode: []int{},
		},
		{
			releaseName: "24 - S01E04 - x264 - dilpill.mkv",
			expectedEpisode: []int{4},
		},
		{
			releaseName: "24 - S01xE03.mp4",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "24.Legacy.S01E05.720p.HEVC.x265-MeGusta",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "30 M0N3D4S ESP T01XE08.mkv",
			expectedEpisode: []int{8},
		},
		{
			releaseName: "102 - The Invitation.avi",
			expectedEpisode: []int{102},
		},
		{
			releaseName: "321 - Family Guy Viewer Mail #1.avi",
			expectedEpisode: []int{321},
		},
		{
			releaseName: "512 - Airport '07.avi",
			expectedEpisode: []int{512},
		},
		{
			releaseName: "523 23.mp4",
			expectedEpisode: []int{523},
		},
		{
			releaseName: "611-612 - Desperate Measures, Means & Ends.mp4",
			expectedEpisode: []int{611, 612},
		},
		{
			releaseName: "All of Us Are Dead . 2022 . S01 EP #1.2.mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Anubis saison 01 episode 38 tvrip FR",
			expectedEpisode: []int{38},
		},
		{
			releaseName: "Archer.S02.1080p.BluRay.DTSMA.AVC.Remux",
			expectedEpisode: []int{},
		},
		{
			releaseName: "BBC Indian Ocean with Simon Reeve 5of6 Sri Lanka to Bangladesh.avi",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "black-ish.S05E02.1080p..x265.10bit.EAC3.6.0-Qman[UTR].mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Bleach 10º Temporada - 215 ao 220 - [DB-BR]",
			expectedEpisode: []int{215, 216, 217, 218, 219, 220},
		},
		{
			releaseName: "Blue Bloods - Temporada 11 [HDTV 720p][Cap.1103][AC3 5.1 Castellano][www.PCTmix.com].mkv",
			expectedEpisode: []int{1103},
		},
		{
			releaseName: "BoJack Horseman [06x01-08 of 16] (2019-2020) WEB-DLRip 720p",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			releaseName: "breaking.bad.s01e01.720p.bluray.x264-reward",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "Breaking Bad S02 03.mkv",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "Breaking Bad S03e01-13 (1080p Ita Eng Spa h265 SubS) 2ndREPACK byMe7alh",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13},
		},
		{
			releaseName: "Cestovatelé_S02E04_11_27.mkv",
			expectedEpisode: []int{4},
		},
		{
			releaseName: "Chernobyl.S01E01.1.23.45.mkv",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "Chernobyl E02 1 23 45.mp4",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "clny.3x11m720p.es[www.planetatorrent.com].mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "DARKER THAN BLACK - S00E00.mkv",
			expectedEpisode: []int{0},
		},
		{
			releaseName: "Das Boot Miniseries Original Uncut-Reevel Cd2 Of 3.avi",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Desperate Housewives - Episode 1.22 - Goodbye for now.avi",
			expectedEpisode: []int{22},
		},
		{
			releaseName: "Desperate_housewives_S03E02Le malheur aime la compagnie.mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Discovery. Парни с Юкона / Yokon Men [06х01-08] (2017) HDTVRip от GeneralFilm | P1",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			releaseName: "Doctor.Who.2005.8x11.Dark.Water.720p.HDTV.x264-FoV",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "Doctor.Who.2005.8x11.Dark.Water.720p.HDTV.x264-FoV.mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "Dragon Ball Super S01 E23 French 1080p HDTV H264-Kesni",
			expectedEpisode: []int{23},
		},
		{
			releaseName: "Dragon Ball Super S05E53 - Ep.129.mkv",
			expectedEpisode: []int{53},
		},
		{
			releaseName: "Dragon Ball Z Movie - 09 - Bojack Unbound - 1080p BluRay x264 DTS 5.1 -DDR",
			expectedEpisode: []int{},
		},
		{
			releaseName: "Dragon Ball [5.134] Preliminary Peril.mp4",
			expectedEpisode: []int{134},
		},
		{
			releaseName: "DShaun.Micallefs.MAD.AS.HELL.S10E03.576p.x642-YADNUM.mkv",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "E5.mkv",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "El Chema Temporada 1 Capitulo 25",
			expectedEpisode: []int{25},
		},
		{
			releaseName: "Food Wars! Shokugeki No Souma S4 - 11 (1080p)(HEVC x265 10bit)",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "Friends - [7x23-24] - The One with Monica and Chandler's Wedding + Audio Commentary.mkv",
			expectedEpisode: []int{23, 24},
		},
		{
			releaseName: "Friends - [8x18] - The One In Massapequa.mkv",
			expectedEpisode: []int{18},
		},
		{
			releaseName: "Friends.S07E20.The.One.With.Rachel's.Big.Kiss.720p.BluRay.2CH.x265.HEVC-PSA.mkv",
			expectedEpisode: []int{20},
		},
		{
			releaseName: "Game.of.Thrones.S01.e01-02.2160p.UHD.BluRay.x265-Morpheus",
			expectedEpisode: []int{1, 2},
		},
		{
			releaseName: "Hogan's Heroes - 516 - Get Fit or Go Flight - 1-09-70.divx",
			expectedEpisode: []int{516},
		},
		{
			releaseName: "House MD All Seasons (1-8) 720p Ultra-Compressed",
			expectedEpisode: []int{},
		},
		{
			releaseName: "Iron-Fist-2017-01_13-F.avi",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "Joker.2019.PROPER.mHD.10Bits.1080p.BluRay.DD5.1.x265-TMd.mkv",
			expectedEpisode: []int{},
		},
		{
			releaseName: "Juego de Tronos - Temp.2 [ALTA DEFINICION 720p][Cap.209][Spanish].mkv",
			expectedEpisode: []int{209},
		},
		{
			releaseName: "Kyoukai no Rinne (TV) 3rd Season - 23 [1080p]",
			expectedEpisode: []int{23},
		},
		{
			releaseName: "Le Monde Incroyable de Gumball - Saison 5 Ep 14 - L'extérieur",
			expectedEpisode: []int{14},
		},
		{
			releaseName: "Lgds.of.Tmrow-02_17.F.avi",
			expectedEpisode: []int{17},
		},
		{
			releaseName: "Lost.[Perdidos].6x05.HDTV.XviD.[www.DivxTotaL.com]",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "MARATHON EPISODES/Orphan Black S3 Eps.05-08.mp4",
			expectedEpisode: []int{5, 6, 7, 8},
		},
		{
			releaseName: "Marvel's.Agents.of.S.H.I.E.L.D.S02E01-03.Shadows.1080p.WEB-DL.DD5.1",
			expectedEpisode: []int{1, 2, 3},
		},
		{
			releaseName: "Mash S10E01b Thats Show Biz Part 2 1080p H.264 (moviesbyrizzo upload).mp4",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "Mazinger-Z-Cap-52.avi",
			expectedEpisode: []int{52},
		},
		{
			releaseName: "Mob.Psycho.100.II.E10.720p.WEB.x264-URANiME.mkv",
			expectedEpisode: []int{10},
		},
		{
			releaseName: "Mob Psycho 100 - 09 [1080p].mkv",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "MosGaz.(08.seriya).2012.WEB-DLRip(AVC).ExKinoRay.mkv",
			expectedEpisode: []int{8},
		},
		{
			releaseName: "My Little Pony - A Amizade é Mágica - T02E22.mp4",
			expectedEpisode: []int{22},
		},
		{
			releaseName: "My Little Pony FiM - 6.01 - No Second Prances.mkv",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "Naruto Shippuden - 107 - Strange Bedfellows",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "Naruto Shippuden - 107 - Strange Bedfellows.mkv",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "Naruto Shippuden Ep 107 - Strange Bedfellows.mkv",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "Naruto Shippuuden - 006-007.mkv",
			expectedEpisode: []int{6, 7},
		},
		{
			releaseName: "NCIS Season 11 01.mp4",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "office_03_19.avi",
			expectedEpisode: []int{19},
		},
		{
			releaseName: "Orange Is The New Black Season 5 Episodes 1-10 INCOMPLETE (LEAKED)",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			releaseName: "Otchayannie.domochozyaiki.(8.sez.21.ser.iz.23).2012.XviD.HDTVRip.avi",
			expectedEpisode: []int{21},
		},
		{
			releaseName: "Ozk.02.09.avi",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "Ozk.02.10.F.avi",
			expectedEpisode: []int{10},
		},
		{
			releaseName: "Pokemon Black & White E10 - E17 [CW] AVI",
			expectedEpisode: []int{10, 11, 12, 13, 14, 15, 16, 17},
		},
		{
			releaseName: "Pokémon.S01E01-E04.SWEDISH.VHSRip.XviD-aka",
			expectedEpisode: []int{1, 2, 3, 4},
		},
		{
			releaseName: "Prehistoric park.3iz6.Supercroc.DVDRip.Xvid.avi",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "Pwer-04_05.avi",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "S01 - E03 - Fifty-Fifty.mkv",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "S03E13_91.avi",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "Smallville (1x02 Metamorphosis).avi",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Spergrl-2016-02_04.avi",
			expectedEpisode: []int{4},
		},
		{
			releaseName: "Stargate Universe S01E01-E02-E03.mp4",
			expectedEpisode: []int{1, 2, 3},
		},
		{
			releaseName: "Stargate Universe S01E01E02E03.mp4",
			expectedEpisode: []int{1, 2, 3},
		},
		{
			releaseName: "Supernatural - S03E01 - 720p BluRay x264-Belex - Dual Audio + Legenda.mkv",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "SupNat-11_06.avi",
			expectedEpisode: []int{6},
		},
		{
			releaseName: "Tajny.sledstvija.(2.sezon.12.serija.iz.12).2002.XviD.DVDRip.avi",
			expectedEpisode: []int{12},
		},
		{
			releaseName: "Tajny.sledstviya-20.01.serya.WEB-DL.(1080p).by.lunkin.mkv",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "The.Man.In.The.High.Castle1x01.HDTV.XviD[www.DivxTotaL.com].avi",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "The.Witcher.S01.07.2019.Dub.AVC.ExKinoRay.mkv",
			expectedEpisode: []int{7},
		},
		{
			releaseName: "The.Witcher.S01.07.mp4",
			expectedEpisode: []int{7},
		},
		{
			releaseName: "The Amazing World of Gumball - 103 - The End - The Dress (720p.x264.ac3-5.1) [449].mkv",
			expectedEpisode: []int{103},
		},
		{
			releaseName: "The Amazing World of Gumball - 103, 104 - The Third - The Debt.mkv",
			expectedEpisode: []int{103, 104},
		},
		{
			releaseName: "The Amazing World of Gumball - 107a - The Mystery (720p.x264.ac3-5.1) [449].mkv",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "The Amazing World of Gumball - 107b - The Mystery (720p.x264.ac3-5.1) [449].mkv",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "The Avengers (EMH) - S01 E15 - 459 (1080p - BluRay)",
			expectedEpisode: []int{15},
		},
		{
			releaseName: "The Avengers (EMH) - S01 E15 - 459 (1080p - BluRay).mp4",
			expectedEpisode: []int{15},
		},
		{
			releaseName: "The Ed Show 10-19-12.mp4",
			expectedEpisode: []int{},
		},
		{
			releaseName: "The Office S07E25+E26 Search Committee.mp4",
			expectedEpisode: []int{25, 26},
		},
		{
			releaseName: "The Simpsons E1-200 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200},
		},
		{
			releaseName: "The Simpsons S01E01 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "The Simpsons S01E01-E02 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1, 2},
		},
		{
			releaseName: "The Simpsons S01E01-E02-E03-E04-E05 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "The Simpsons S01E01E02 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1, 2},
		},
		{
			releaseName: "The Simpsons S01E01E02E03E04E05 1080p BluRay x265 HEVC 10bit AAC 5.1 Tigole",
			expectedEpisode: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "The Simpsons S28E21 720p HDTV x264-AVS",
			expectedEpisode: []int{21},
		},
		{
			releaseName: "The Twilight Zone 1985 S01E22c The Library.mp4",
			expectedEpisode: []int{22},
		},
		{
			releaseName: "The Twilight Zone 1985 S01E23a Shadow Play.mp4",
			expectedEpisode: []int{23},
		},
		{
			releaseName: "Tokyo Ghoul Root A - 07 [S2-07] [Eng Sub] 480p [email protected]",
			expectedEpisode: []int{7},
		},
		{
			releaseName: "Top Gear - 3x05 - 2003.11.23.avi",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "Vikings.s02.09.AVC.tahiy.mkv",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "Vikings.Season.05.Ep(01-10).720p.WebRip.2Ch.x265.PSA",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			releaseName: "Vikings.Season.05.Ep(01-10).720p.WebRip.2Ch.x265.PSA",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			releaseName: "Watch Gary And His Demons Episode 10 - 0.00.07-0.11.02.mp4",
			expectedEpisode: []int{10},
		},
		{
			releaseName: "Witches Of Salem - 2Of4 - Road To Hell - Gr.mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "Witches Of Salem - 2Of4 - Road To Hell - Great Mysteries Of The World",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "wwe.nxt.uk.11.26.mkv",
			expectedEpisode: []int{26},
		},
		{
			releaseName: "wwf.raw.is.war.18.09.00.avi",
			expectedEpisode: []int{},
		},
		{
			releaseName: "Yu-Gi-Oh! ZEXAL Temporada 1 Episodio 009 Dual Latino e Inglés [B3B4970E].mkv",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "Yu-Gi-Oh 3x089 - Awakening of Evil (Part 4).avi",
			expectedEpisode: []int{89},
		},
		{
			releaseName: "Zvezdnie.Voiny.Voina.Klonov.3.sezon.22.seria.iz.22.XviD.HDRip.avi",
			expectedEpisode: []int{22},
		},
		{
			releaseName: "[5.01] Weight Loss.avi",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "[92 Impatient Eilas & Miyafuji] Strike Witches - Road to Berlin - 01 [1080p][BCDFF6A2].mkv",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "[224] Darling in the FranXX - 14 [BDRip.1080p.x265.FLAC].mkv",
			expectedEpisode: []int{14},
		},
		{
			releaseName: "[224] Shingeki no Kyojin - S03 - Part 1 - 13 [BDRip.1080p.x265.FLAC]",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "[224] Shingeki no Kyojin - S03 - Part 1 -  13 [BDRip.1080p.x265.FLAC].mkv",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "[a-s]_fairy_tail_-_003_-_infiltrate_the_everlue_mansion__rs2_[1080p_bd-rip][4CB16872].mkv",
			expectedEpisode: []int{3},
		},
		{
			releaseName: "[ACX]El_Cazador_de_la_Bruja_-_19_-_A_Man_Who_Protects_[SSJ_Saiyan_Elite]_[9E199846].mkv",
			expectedEpisode: []int{19},
		},
		{
			releaseName: "[animeawake] Naruto Shippuden - 072 - The Quietly Approaching Threat_2.mkv",
			expectedEpisode: []int{72},
		},
		{
			releaseName: "[animeawake] Naruto Shippuden - 120 - Kakashi Chronicles. Boys' Life on the Battlefield. Part 2.mkv",
			expectedEpisode: []int{120},
		},
		{
			releaseName: "[animeawake] Naruto Shippuden - 124 - Art_2.mkv",
			expectedEpisode: []int{124},
		},
		{
			releaseName: "[AnimeRG] Naruto Shippuden - 107 [720p] [x265] [pseudo].mkv",
			expectedEpisode: []int{107},
		},
		{
			releaseName: "[BenjiD] Quan Zhi Gao Shou (The King’s Avatar) / Full-Time Master S01 (01 - 12) [1080p x265] [Soft sub] V2",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		},
		{
			releaseName: "[CBM]_Medaka_Box_-_11_-_This_Is_the_End!!_[720p]_[436E0E90]",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "[CBM]_Medaka_Box_-_11_-_This_Is_the_End!!_[720p]_[436E0E90].mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "[Eng Sub] Rebirth Ep #36 [8CF3ADFA].mkv",
			expectedEpisode: []int{36},
		},
		{
			releaseName: "[Erai-raws] 3D Kanojo - Real Girl 2nd Season - 01 ~ 12 [720p]",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		},
		{
			releaseName: "[Erai-raws] 22-7 - 11 .mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "[Erai-raws] Carole and Tuesday - 01 ~ 12 [1080p][Multiple Subtitle]",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		},
		{
			releaseName: "[Erai-raws] Granblue Fantasy The Animation Season 2 - 10 [1080p][Multiple Subtitle].mkv",
			expectedEpisode: []int{10},
		},
		{
			releaseName: "[Erai-raws] Shingeki no Kyojin Season 3 - 11 [1080p][Multiple Subtitle].mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "[Exiled-Destiny]_Tokyo_Underground_Ep02v2_(41858470).mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "[F-D] Fairy.Tail.-.004v2.-. [480P][Dual-Audio].mkv",
			expectedEpisode: []int{4},
		},
		{
			releaseName: "[F-D] Fairy Tail Season 1 - 6 + Extras [480P][Dual-Audio]",
			expectedEpisode: []int{},
		},
		{
			releaseName: "[F-D] Fairy Tail Season 1 -6 + Extras [480P][Dual-Audio]",
			expectedEpisode: []int{},
		},
		{
			releaseName: "[FFA] Koi to Producer: EVOL×LOVE - 01 - 12 [1080p][HEVC][AAC]",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		},
		{
			releaseName: "[Final8]Suisei no Gargantia - 05 (BD 10-bit 1920x1080 x264 FLAC)[E0B15ACF].mkv",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "[GM-Team][国漫][绝代双骄][Legendary Twins][2022][08][HEVC][GB][4K].mp4",
			expectedEpisode: []int{8},
		},
		{
			releaseName: "[Golumpa] Star Blazers 2202 - 22 (Uchuu Senkan Yamato 2022) [FuniDub 1080p x264 AAC] [A24B89C8].mkv",
			expectedEpisode: []int{22},
		},
		{
			releaseName: "[HorribleSubs] White Album 2 - 06 [1080p].mkv",
			expectedEpisode: []int{6},
		},
		{
			releaseName: "[HR] Boku no Hero Academia 87 (S4-24) [1080p HEVC Multi-Subs] HR-GZ",
			expectedEpisode: []int{24},
		},
		{
			releaseName: "[KH] Sword Art Online II - 14.5 - Debriefing.mkv",
			expectedEpisode: []int{14},
		},
		{
			releaseName: "[OMDA] Bleach - 002 (480p x264 AAC) [rich_jc].mkv",
			expectedEpisode: []int{2},
		},
		{
			releaseName: "[SSA] Detective Conan - 1001 [720p].mkv",
			expectedEpisode: []int{1001},
		},
		{
			releaseName: "[SubsPlease] Digimon Adventure (2020) - 35 (720p) [4E7BA28A].mkv",
			expectedEpisode: []int{35},
		},
		{
			releaseName: "[TBox] Dragon Ball Z Full 1-291(Subbed Jap Vers)",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 283, 284, 285, 286, 287, 288, 289, 290, 291},
		},
		{
			releaseName: "Викинги / Vikings / Сезон: 5 / Серия: 1 [2017, WEB-DL 1080p] MVO",
			expectedEpisode: []int{1},
		},
		{
			releaseName: "Викинги / Vikings / Сезон: 5 / Серии: 5 из 20 [2017, WEB-DL 1080p] MVO",
			expectedEpisode: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Доктор Хаус 03-20.mkv",
			expectedEpisode: []int{20},
		},
		{
			releaseName: "Интерны. Сезон №9. Серия №180.avi",
			expectedEpisode: []int{180},
		},
		{
			releaseName: "Комиссар Рекс 11-13.avi",
			expectedEpisode: []int{13},
		},
		{
			releaseName: "Леди Баг и Супер-Кот – Сезон 3, Эпизод 21 – Кукловод 2 [1080p].mkv",
			expectedEpisode: []int{21},
		},
		{
			releaseName: "Меч (05 сер.) - webrip1080p.mkv",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "Мистер Робот / Mr. Robot / Сезон: 2 / Серии: 1-5 (12) [2016, США, WEBRip 1080p] MVO",
			expectedEpisode: []int{1, 2, 3, 4, 5},
		},
		{
			releaseName: "Проклятие острова ОУК_ 5-й сезон 09-я серия_ Прорыв Дэна.avi",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "Разрушители легенд. MythBusters. Сезон 15. Эпизод 09. Скрытая угроза (2015).avi",
			expectedEpisode: []int{9},
		},
		{
			releaseName: "Серия 11.mkv",
			expectedEpisode: []int{11},
		},
		{
			releaseName: "Anatomia De Grey - Temporada 19 [HDTV][Cap.1905][Castellano][www.AtomoHD.nu].avi",
			expectedEpisode: []int{1905},
		},
		{
			releaseName: "[SubsPlease] Fairy Tail - 100 Years Quest - 05 (1080p) [1107F3A9].mkv",
			expectedEpisode: []int{5},
		},
		{
			releaseName: "Mad.Max.Fury.Road.2015.1080p.BluRay.DDP5.1.x265.10bit-GalaxyRG265[TGx]",
			expectedEpisode: []int{},
		},
		{
			releaseName: "Vikkatakavi 01E06.mkv",
			expectedEpisode: []int{6},
		},
		{
			releaseName: "[Deadfish] Hakkenden_Touhou Hakken Ibun S2 [720][AAC]",
			expectedEpisode: []int{},
		},
		{
			releaseName: "[Anime Time] Naruto - 116 - 360 Degrees of Vision The Byakugan's Blind Spot.mkv",
			expectedEpisode: []int{116},
		},
		{
			releaseName: "Клинок, рассекающий демонов (ТВ-1) / Kimetsu no Yaiba / Demon Slayer [TV] [26 из 26] [RUS(ext), ENG, JAP+Sub] [2019, BDRip] [1080p]",
			expectedEpisode: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26},
		},
		{
			releaseName: "[Erai-raws] Boku no Hero Academia S2 - 00~25 [1080p][Multiple Subtitle]",
			expectedEpisode: []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalIntSlices(result.Episodes, tt.expectedEpisode) {
			t.Fatalf("%s: Episodes = %v, want %v", tt.releaseName, result.Episodes, tt.expectedEpisode)
		}
	}
}
