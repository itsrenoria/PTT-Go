package ptt

import (
	"testing"
)

func TestLanguagesDetection(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedLanguages []string
	}{
		{
			releaseName: "Deadpool 2016 1080p BluRay DTS Rus Ukr 3xEng HDCL",
			expectedLanguages: []string{"ru", "uk"},
		},
		{
			releaseName: "VAIANA: MOANA (2017) NL-Retail [2D] EAGLE",
			expectedLanguages: []string{"nl"},
		},
		{
			releaseName: "De Noodcentrale S02E05 FLEMISH 540p WEBRip AAC H 264",
			expectedLanguages: []string{"nl"},
		},
		{
			releaseName: "The Intern 2015 TRUEFRENCH 720p BluRay x264-PiNKPANTERS",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "After Earth 2013 VFF BDrip x264 YJ",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "127.Heures.FRENCH.DVDRip.AC3.XViD-DVDFR",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "Color.Of.Night.Unrated.DC.VostFR.BRrip.x264",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "Le Labyrinthe 2014 Multi-VF2 1080p BluRay x264-PopHD",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "Maman, j'ai raté l'avion 1990 VFI 1080p BluRay DTS x265-HTG",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "South.Park.S21E10.iTALiAN.FiNAL.AHDTV.x264-NTROPiC",
			expectedLanguages: []string{"it"},
		},
		{
			releaseName: "2- English- {SDH}.srt",
			expectedLanguages: []string{"en"},
		},
		{
			releaseName: "1_ English-Subs.srt",
			expectedLanguages: []string{"en"},
		},
		{
			releaseName: "House S 1 CD 1-6 svensk, danska, norsk, finsk sub",
			expectedLanguages: []string{"da", "fi", "sv", "no"},
		},
		{
			releaseName: "Svein.Og.Rotta.NORSK.Nordic.Subs.2006",
			expectedLanguages: []string{"da", "fi", "sv", "no"},
		},
		{
			releaseName: "Borat med Norsk Undertekst",
			expectedLanguages: []string{"no"},
		},
		{
			releaseName: "Subs/21_Bokmal.srt",
			expectedLanguages: []string{"no"},
		},
		{
			releaseName: "Subs/nob.srt",
			expectedLanguages: []string{"no"},
		},
		{
			releaseName: "Subs/5_nor.srt",
			expectedLanguages: []string{"no"},
		},
		{
			releaseName: "Curious.George.2.Follow.That.Monkey.2009.DK.SWE.UK.PAL.DVDR-CATC",
			expectedLanguages: []string{"da", "sv"},
		},
		{
			releaseName: "Yes.Man.Dk-Subs.2009.dingel",
			expectedLanguages: []string{"da"},
		},
		{
			releaseName: "Dan-SDH.srt",
			expectedLanguages: []string{"da"},
		},
		{
			releaseName: "dan.srt",
			expectedLanguages: []string{"da"},
		},
		{
			releaseName: "Red Riding 1974 [2009 PAL DVD][En Subs[Sv.No.Fi]",
			expectedLanguages: []string{"en", "fi", "sv"},
		},
		{
			releaseName: "Comme une Image (Look at Me) [2004 PAL DVD][Fr Subs[Sv.Da.No]",
			expectedLanguages: []string{"fr", "sv"},
		},
		{
			releaseName: "A.Good.Day.To.Die.Hard.2013.SWESUB.DANSUB.FiNSUB.720p.WEB-DL.-Ro",
			expectedLanguages: []string{"da", "fi", "sv"},
		},
		{
			releaseName: "The.Prisoner.1967-1968.Complete.Series.Subs.English+Nordic",
			expectedLanguages: []string{"en", "da", "fi", "sv", "no"},
		},
		{
			releaseName: "Royal.Pains.S05E02.HDTV.subtitulado.esp.sc.avi",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Desmembrados (2006) [HDrip-XviD-AC3][Castellano]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "10_Spanish-Subs.srt",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Patriot Games [1992] Eng, Ger, Cze, Hun, Pol + multisub  DVDrip",
			expectedLanguages: []string{"en", "de", "pl", "cs", "hu"},
		},
		{
			releaseName: "Elvis Presley - La via del Male (King creole) - IT EN FR DE ES",
			expectedLanguages: []string{"en", "fr", "es", "it", "de"},
		},
		{
			releaseName: "FernGully [H264 - Ita Dut Fre Ger Eng Spa Aac - MultiSub]",
			expectedLanguages: []string{"en", "fr", "es", "it", "de", "nl"},
		},
		{
			releaseName: "Jesus de Montreal / Jesus of Montreal - subtitulos espanol",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Los.Vengadores.DVDR español ingles clon",
			expectedLanguages: []string{"en", "es"},
		},
		{
			releaseName: "EMPIRE STATE 2013 DVDRip TRNC English and Española Latin",
			expectedLanguages: []string{"en", "la", "es"},
		},
		{
			releaseName: "Mary Poppins Returns 2019 DVDRip LATINO-1XBET",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "Los Simpsons S18 E01 Latino",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "Spider-Man (2002) Blu-Ray [720p] Dual Ingles-Español",
			expectedLanguages: []string{"en", "es"},
		},
		{
			releaseName: "Abuela (2015) 1080p BluRay x264 AC3 Dual Latino-Inglés",
			expectedLanguages: []string{"en", "la"},
		},
		{
			releaseName: "Dumbo.2019.1080p.Dual.Lat",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "A.Score.to.Settle.2019.lati.mp4",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "[S0.E04] Gambit królowej - Gra środkowa.Spanish Latin America.srt",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "Latin American.spa.srt",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "Men in Black International 2019 (inglês português)",
			expectedLanguages: []string{"en", "pt"},
		},
		{
			releaseName: "Assassins (1995) Sylvester Stallone.DVDrip.XviD - Italian Englis",
			expectedLanguages: []string{"en", "it"},
		},
		{
			releaseName: "El Club de la Lucha[dvdrip][spanish]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "The Curse Of The Weeping Woman 2019 BluRay 1080p Tel+Tam+hin+eng",
			expectedLanguages: []string{"en", "hi", "te", "ta"},
		},
		{
			releaseName: "Inception 2010 1080p BRRIP[dual-audio][eng-hindi]",
			expectedLanguages: []string{"en", "hi"},
		},
		{
			releaseName: "Inception (2010) 720p BDRip Tamil+Telugu+Hindi+Eng",
			expectedLanguages: []string{"en", "hi", "te", "ta"},
		},
		{
			releaseName: "Subs/Dear.S01E02.WEBRip.x265-ION265/34_tam.srt",
			expectedLanguages: []string{"ta"},
		},
		{
			releaseName: "Subs/Dear.S01E02.WEBRip.x265-ION265/35_tel.srt",
			expectedLanguages: []string{"te"},
		},
		{
			releaseName: "Dabangg 3 2019 AMZN WebRip Hindi 720p x264",
			expectedLanguages: []string{"hi"},
		},
		{
			releaseName: "Quarantine [2008] [DVDRiP.XviD-M14CH0] [Lektor PL] [Arx]",
			expectedLanguages: []string{"pl"},
		},
		{
			releaseName: "The Mandalorian S01E06 POLISH WEBRip x264-FLAME",
			expectedLanguages: []string{"pl"},
		},
		{
			releaseName: "Carros 2 Dublado - Portugues BR (2011)",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "A.Simple.Plan.1998.720p.BDRIP.X264.dublado.portugues.BR.gmenezes",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "American.Horror.Story.S01E01.720p. PORTUGUÊS BR",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Angel.S05E19.legendado.br.rmvb",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Grimm S01E11 Dublado BR [ kickUploader ]",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "InuYasha.EP161.ptBR.subtitles.[inuplace.com.br].avi",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Ghost.Rider.DivX_Gamonet(Ingles-Port.BR)-AC3.avi",
			expectedLanguages: []string{"en", "pt"},
		},
		{
			releaseName: "I Am David  legendado pt/br",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Lone Wolf and Cub 6 movies - legendas BR",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Wonder Woman Season 3 (H.264 1080p; English/Portuguese-BR)",
			expectedLanguages: []string{"en", "pt"},
		},
		{
			releaseName: "MIB 3 - Homens de Preto 2012 ( Audio EN-BR - Leg BR  Mkv 1280x69",
			expectedLanguages: []string{"en", "pt"},
		},
		{
			releaseName: "my wife is a gangster 3 legendado em PT(BR)",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "A.Clockwork.Orange.1971.BRDRIP.1080p.DUAL.PORT-BR.ENG.gmenezes.m",
			expectedLanguages: []string{"en", "pt"},
		},
		{
			releaseName: "Superman I - O Filme 1978 Leg. BR - Mkv 1280x528",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Subs/Brazilian.por.srt",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Brazilian Portuguese.por.srt",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "[S0.E07] Gambit królowej - Gra końcowa.Portuguese Brazil.srt",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "The Hit List (2011) DVD NTSC WS (eng-fre-pt-spa) [Sk]",
			expectedLanguages: []string{"en", "fr", "es", "pt"},
		},
		{
			releaseName: "[POPAS] Neon Genesis Evangelion: The End of Evangelion [jp_PT-pt",
			expectedLanguages: []string{"ja", "pt"},
		},
		{
			releaseName: "Zola Maseko - Drum (2004) PT subs",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Idrissa Ouedraogo - Yaaba (1989) EN ES FR PT",
			expectedLanguages: []string{"en", "fr", "es", "pt"},
		},
		{
			releaseName: "Metallica.Through.The.Never.2013 O Filme(leg.pt-pt)",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Dinossauro (2000) --[ Ing / Pt / Esp ]",
			expectedLanguages: []string{"en", "es", "pt"},
		},
		{
			releaseName: "The Guard 2011.DK.EN.ES.HR.NL.PT.RO.Subtitles",
			expectedLanguages: []string{"en", "es", "pt", "ro", "hr", "nl", "da"},
		},
		{
			releaseName: "Titan.A.E.2000 720p  HDTV DTS Eng Fra Hun Rom Rus multisub",
			expectedLanguages: []string{"en", "fr", "ru", "hu", "ro"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.Latin American es.ass",
			expectedLanguages: []string{"la"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.Brazilian pt.ass",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.pt.ass",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.es.ass",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.de.ass",
			expectedLanguages: []string{"de"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.it.ass",
			expectedLanguages: []string{"it"},
		},
		{
			releaseName: "Frieren - Beyond Journey's End - S01E01 - TBA WEBDL-1080p.ar.ass",
			expectedLanguages: []string{"ar"},
		},
		{
			releaseName: "Subs(ara,fre,ger).srt",
			expectedLanguages: []string{"fr", "de", "ar"},
		},
		{
			releaseName: "Subs(chi,eng,ind,kor,may,tha,vie).srt",
			expectedLanguages: []string{"en", "ko", "zh", "vi", "id", "th", "ms"},
		},
		{
			releaseName: "Miami.Bici.2020.1080p.NETFLIX.WEB-DL.DDP5.1.H.264.EN-ROSub-ExtremlymTorrents",
			expectedLanguages: []string{"en", "ro"},
		},
		{
			releaseName: "26_Romanian.srt",
			expectedLanguages: []string{"ro"},
		},
		{
			releaseName: "4_Bulgarian.srt",
			expectedLanguages: []string{"bg"},
		},
		{
			releaseName: "18_srp.srt",
			expectedLanguages: []string{"sr"},
		},
		{
			releaseName: "Aranyelet.S01.HUNGARIAN.1080p.WEBRip.DDP5.1.x264-SbR[rartv]",
			expectedLanguages: []string{"hu"},
		},
		{
			releaseName: "Ponyo[2008]DvDrip-H264 Quad Audio[Eng Jap Fre Spa]AC3 5.1[DXO]",
			expectedLanguages: []string{"en", "ja", "fr", "es"},
		},
		{
			releaseName: "The Mechanic [1972] Eng,Deu,Fra,Esp,Rus + multisub DVDrip",
			expectedLanguages: []string{"en", "fr", "es", "de", "ru"},
		},
		{
			releaseName: "Mommie Dearest [1981 PAL DVD][En.De.Fr.It.Es Multisubs[18]",
			expectedLanguages: []string{"en", "fr", "es", "de"},
		},
		{
			releaseName: "Pasienio sargyba S01E03 (2016 WEBRip LT)",
			expectedLanguages: []string{"lt"},
		},
		{
			releaseName: "24_Lithuanian.srt",
			expectedLanguages: []string{"lt"},
		},
		{
			releaseName: "25_Latvian.srt",
			expectedLanguages: []string{"lv"},
		},
		{
			releaseName: "13_Estonian.srt",
			expectedLanguages: []string{"et"},
		},
		{
			releaseName: "Ip.Man.4.The.Finale.2019.CHINESE.1080p.BluRay.x264.TrueHD.7.1.Atmos-HDC",
			expectedLanguages: []string{"zh"},
		},
		{
			releaseName: "should parse CHT language",
			expectedLanguages: []string{"zh"},
		},
		{
			releaseName: "Inuyasha_TV+Finale+OVA+Film+CD+Manga+Other; dub jpn,chn,eng sub chs (2019-09-21)",
			expectedLanguages: []string{"en", "ja", "zh"},
		},
		{
			releaseName: "Initial D Live Action 2005 ENG/CHI",
			expectedLanguages: []string{"en", "zh"},
		},
		{
			releaseName: "Wolf.Warrior.2015.720p.BluRay.x264.Mandarin.AAC-ETRG",
			expectedLanguages: []string{"zh"},
		},
		{
			releaseName: "Traditional Chinese.chi.srt",
			expectedLanguages: []string{"zh"},
		},
		{
			releaseName: "Subs/Promare - Chinese (Traditional).ass",
			expectedLanguages: []string{"zh"},
		},
		{
			releaseName: "Berserk 01-25 [dual audio JP,EN] MKV",
			expectedLanguages: []string{"en", "ja"},
		},
		{
			releaseName: "FLCL S05.1080p HMAX WEB-DL DD2.0 H 264-VARYG (FLCL: Shoegaze Dual-Audio Multi-Subs)",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Shinjuku Swan 2015 JAP 1080p BluRay x264 DTS-JYK",
			expectedLanguages: []string{"ja"},
		},
		{
			releaseName: "Wet.Woman.in.the.Wind.2016.JAPANESE.1080p.BluRay.x264-iKiW",
			expectedLanguages: []string{"ja"},
		},
		{
			releaseName: "All.Love.E146.KOR.HDTV.XViD-DeBTV",
			expectedLanguages: []string{"ko"},
		},
		{
			releaseName: "The.Nun.2018.KORSUB.HDRip.XviD.MP3-STUTTERSHIT",
			expectedLanguages: []string{"ko"},
		},
		{
			releaseName: "Burning.2018.KOREAN.720p.BluRay.H264.AAC-VXT",
			expectedLanguages: []string{"ko"},
		},
		{
			releaseName: "Atonement.2017.KOREAN.ENSUBBED.1080p.WEBRip.x264-VXTT",
			expectedLanguages: []string{"en", "ko"},
		},
		{
			releaseName: "A Freira (2018) Dublado HD-TS 720p",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Escobar El Patron Del Mal Capitulo 91 SD (2012-10-10) [SiRaDuDe]",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Bleach - 215 ao 220 - [DB-BR]",
			expectedLanguages: []string{"pt"},
		},
		{
			releaseName: "Joker.2019.MULTi.Bluray.1080p.Atmos.7.1.En.Fr.Sp.Pt-DDR[EtHD]",
			expectedLanguages: []string{"en", "fr", "es", "pt"},
		},
		{
			releaseName: "Dilbert complete series + en subs",
			expectedLanguages: []string{"en"},
		},
		{
			releaseName: "The Next Karate Kid (1994) NTSC WS -Eng/Fre/Spa/Por- [ctang]",
			expectedLanguages: []string{"en", "fr", "es", "pt"},
		},
		{
			releaseName: "arsenico por compasion 1944 Capra spanish castellano",
			expectedLanguages: []string{"es", "pt"},
		},
		{
			releaseName: "Un.Homme.Et.Une.Femme.1966.DVDRip.XviD.AR [PT ENG ESP]",
			expectedLanguages: []string{"en", "es", "pt"},
		},
		{
			releaseName: "Geminis.2005.Argentina.ESP.ENG.PT.SUBS",
			expectedLanguages: []string{"en", "es", "pt"},
		},
		{
			releaseName: "1917 2019 1080p Bluray x264-Sexmeup [Greek Subs] [Braveheart]",
			expectedLanguages: []string{"el"},
		},
		{
			releaseName: "The Lion King 1,2,3 Greek Language",
			expectedLanguages: []string{"el"},
		},
		{
			releaseName: "The Adams Family (1991) (Greek Subs integratet)",
			expectedLanguages: []string{"el"},
		},
		{
			releaseName: "6_Greek.srt",
			expectedLanguages: []string{"el"},
		},
		{
			releaseName: "The Insult (2017) [BluRay] [720p] Arabic",
			expectedLanguages: []string{"ar"},
		},
		{
			releaseName: "The.Mexican.2001 - Arabic Subs Hardcoded",
			expectedLanguages: []string{"ar"},
		},
		{
			releaseName: "Much Loved (2015) - DVDRip x265 HEVC - ARAB-ITA-FRE AUDIO (ENG S",
			expectedLanguages: []string{"en", "fr", "it", "ar"},
		},
		{
			releaseName: "42.2013.720p.BluRay.x264.HD4Ar Arab subtitle",
			expectedLanguages: []string{"ar"},
		},
		{
			releaseName: "Fauda.S01.HEBREW.1080p.NF.WEBRip.DD5.1.x264-TrollHD[rartv]",
			expectedLanguages: []string{"he"},
		},
		{
			releaseName: "madagascar 720p hebrew dubbed.mkv",
			expectedLanguages: []string{"he"},
		},
		{
			releaseName: "Into.the.Night.S01E04.Ayaz.1080p.NF.WEB-DL.DDP5.1.x264-NTG_track17_[heb].srt",
			expectedLanguages: []string{"he"},
		},
		{
			releaseName: "The.Protector.2018.S03.TURKISH.WEBRip.x264-ION10",
			expectedLanguages: []string{"tr"},
		},
		{
			releaseName: "Recep Ivedik 6 (2020) NETFLIX 720p WEBDL (Turkish) - ExtremlymTorrents",
			expectedLanguages: []string{"tr"},
		},
		{
			releaseName: "The Insider*1999*[DVD5][PAL][ENG, POL, sub. ROM, TUR]",
			expectedLanguages: []string{"en", "pl", "ro", "tr"},
		},
		{
			releaseName: "Divorzio allitaliana [XviD - Ita Mp3 - Sub Eng Esp Tur]",
			expectedLanguages: []string{"en", "es", "it", "tr"},
		},
		{
			releaseName: "2007 Saturno Contro [Saturn In Opposition] (ITA-FRA-TUR) [EngSub",
			expectedLanguages: []string{"en", "fr", "it", "tr"},
		},
		{
			releaseName: "Cowboy Bebop - 1080p BDrip Audio+sub MULTI (VF / VOSTFR)",
			expectedLanguages: []string{"fr"},
		},
		{
			releaseName: "Casablanca 1942 BDRip 1080p [multi language,multi subs].mkv",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Avengers.Endgame.2019.4K.UHD.ITUNES.DL.H265.Dolby.ATMOS.MSUBS-Deflate.Telly",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Dawn of the Planet of the Apes (2014) 720p BluRay x264 - MULTI S",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Pirates of the Caribbean On Stranger Tides (2011) DVD5 (Multi Su",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Jumanji The Next Level (2019) 720p HDCAM Ads Blurred x264 Dual A",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Men in Black International (2019) 720p Korsub HDRip x264 ESub [Dual Line Audio] [Hindi English]",
			expectedLanguages: []string{"en", "ko", "hi"},
		},
		{
			releaseName: "Fame (1980) [DVDRip][Dual][Ac3][Eng-Spa]",
			expectedLanguages: []string{"en", "es"},
		},
		{
			releaseName: "O Rei do Show 2018 Dual Áudio 4K UtraHD By.Luan.Harper.",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Cowboy Bebop The Movie (2001) BD 1080p.x265.Tri-Audio.Ita.Eng.Jap [Rady]",
			expectedLanguages: []string{"en", "ja", "it"},
		},
		{
			releaseName: "[IceBlue] Naruto (Season 01) - [Multi-Dub][Multi-Sub][HEVC 10Bits] 800p BD",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Blue Seed - 01 (BDRip 720x480p x265 HEVC FLAC, AC3x2 2.0x3)(Triple Audio)[sxales].mkv",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Ministri S01E02 SLOVAK 480p x264-mSD",
			expectedLanguages: []string{"sk"},
		},
		{
			releaseName: "Subs/35_slo.srt",
			expectedLanguages: []string{"sk"},
		},
		{
			releaseName: "Seinfeld.COMPLETE.SLOSUBS.DVDRip.XviD",
			expectedLanguages: []string{"sk"},
		},
		{
			releaseName: "Subs/36_Slovenian.srt",
			expectedLanguages: []string{"sl"},
		},
		{
			releaseName: "The House Bunny (2008) BDRemux 1080p MediaClub [RUS, UKR, ENG]",
			expectedLanguages: []string{"en", "ru", "uk"},
		},
		{
			releaseName: "L'immortel (2010) DVDRip AVC (Russian,Ukrainian)",
			expectedLanguages: []string{"ru", "uk"},
		},
		{
			releaseName: "Into.the.Night.S01E03.Mathieu.1080p.NF.WEB-DL.DDP5.1.x264-NTG_track33_[vie].srt",
			expectedLanguages: []string{"vi"},
		},
		{
			releaseName: "Subs/vie.srt",
			expectedLanguages: []string{"vi"},
		},
		{
			releaseName: "Subs/Vietnamese.vie.srt",
			expectedLanguages: []string{"vi"},
		},
		{
			releaseName: "Subs/Dear.S01E05.WEBRip.x265-ION265/25_may.srt",
			expectedLanguages: []string{"ms"},
		},
		{
			releaseName: "Midnight.Diner.Tokyo.Stories.S02E10.WEBRip.x264-ION10/14_Indonesian.srt",
			expectedLanguages: []string{"id"},
		},
		{
			releaseName: "Inglês,Português,Italiano,Francês,Polonês,Russo,Norueguês,Dinamarquês,Alemão,Espanhol,Chinês,Japonês,Coreano,Persa,Hebraico,Sueco,Árabe,Holandês,Tâmil,Tailandês",
			expectedLanguages: []string{"en", "ja", "ko", "zh", "fr", "es", "pt", "it", "de", "ru", "ta", "pl", "nl", "da", "sv", "no", "ar", "th", "he", "fa"},
		},
		{
			releaseName: "russian,english,ukrainian",
			expectedLanguages: []string{"en", "ru", "uk"},
		},
		{
			releaseName: "Subs/Thai.srt",
			expectedLanguages: []string{"th"},
		},
		{
			releaseName: "Food Choices (2016) WEB.1080p.H264_tha.srt",
			expectedLanguages: []string{"th"},
		},
		{
			releaseName: "Ekk Deewana Tha (2012) DVDRip 720p x264 AAC TaRa.mkv",
			expectedLanguages: []string{},
		},
		{
			releaseName: "My Big Fat Greek Wedding (2002) 720p BrRip x264 - YIFY",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Get Him to the Greek 2010 720p BluRay",
			expectedLanguages: []string{},
		},
		{
			releaseName: "[Hakata Ramen] Hoshiai No Sora (Stars Align) 01 [1080p][HEVC][x265][10bit][Dual-Subs] HR-DR",
			expectedLanguages: []string{},
		},
		{
			releaseName: "The English Patient (1996) 720p BrRip x264 - YIFY",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Do.Or.Die.1991.1080p.BluRay.x264-[YTS.LT].mp4",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Castlevania 2017 1º temporada completa 1080p",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "City on a Hill - Temporada 1 [HDTV][Cap.110].avi",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "La inocencia [720p][wWw.EliteTorrent.NL].mkv",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Reasonable Doubt - Temporada 1 [HDTV][Cap.101][www.AtomoHD.FI]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "1883 - Temporada 1 [HDTV 720p][Cap.103][AC3 5.1][www.AtomoHD.fi]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Los Winchester - Temporada 1 [HDTV][Cap.103][www.atomoHD.tw]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "El Inmortal- Temporada 1 [HDTV 720p][Cap.104][AC3 5.1][www.AtomoHD.ch]]",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Black Friday (2021) [BluRay Rip][AC3 5.1][www.atomixHQ.TEL]",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Deep Blue Sea 3 [HDR][wWw.EliteTorrent.SE]",
			expectedLanguages: []string{},
		},
		{
			releaseName: "The.Italian.Job.1969.1080p.BluRay.x265-RARBG.mp4",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Chinese Zodiac (2012) 1080p BrRip x264 - YIFY",
			expectedLanguages: []string{},
		},
		{
			releaseName: "The German Doctor 2013 1080p WEBRip",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Johnny English 2003 1080p BluRay",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Polish Wedding (1998) 1080p (moviesbyrizzo upl).mp4",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Russian.Doll.S02E02.2160p.NF.WEB-DL.DDP5.1.HDR.DV.HEVC-PEXA.mkv",
			expectedLanguages: []string{},
		},
		{
			releaseName: "The.Spanish.Prisoner.1997.1080p.BluRay.x265-RARBG",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Japanese.Story.2003.1080p.WEBRip.x264-RARBG",
			expectedLanguages: []string{},
		},
		{
			releaseName: "[ Torrent9.cz ] The.InBetween.S01E10.FiNAL.HDTV.XviD-EXTREME.avi",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Thai Massage (2022) 720p PDVDRip x264 AAC.mkv",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Carson Daly 2017 09 13 Dan Harmon 720p HDTV x264-CROOKS",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Dan Browns The Lost Symbol S01E03 1080p WEB H264-GLHF",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Ben.Ara.2015.1080p.WEBRip.x265-RARBG.mp4",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Ara.(A.Break).2008.DVDRip",
			expectedLanguages: []string{},
		},
		{
			releaseName: "www.1TamilMV.cz - Mirzapur (2020) S02 EP (01-10) - HQ HDRip - [Tam+ Tel] - x264 - AAC - 1GB - ESub",
			expectedLanguages: []string{"en", "te", "ta"},
		},
		{
			releaseName: "www.1TamilMV.cz - The Game of Chathurangam (2023) WEB-DL - 1080p - AVC - (AAC 2.0) [Tamil + Malayalam] - 1.2GB.mkv",
			expectedLanguages: []string{"ta", "ml"},
		},
		{
			releaseName: "www.1TamilMV.yt - Anchakkallakokkan (2024) Malayalam HQ HDRip - 720p - HEVC - (DD+5.1 - 192Kbps & AAC) - 750MB - ESub.mkv",
			expectedLanguages: []string{"en", "ml"},
		},
		{
			releaseName: "Anatomia De Grey - Temporada 19 [HDTV][Cap.1905][Castellano][www.AtomoHD.nu].avi",
			expectedLanguages: []string{"es"},
		},
		{
			releaseName: "Godzilla.x.Kong.The.New.Empire.2024.2160p.BluRay.REMUX.DV.P7.HDR.ENG.LATINO.GER.ITA.FRE.HINDI.CHINESE.TrueHD.Atmos.7.1.H265-BEN.THE.MEN",
			expectedLanguages: []string{"en", "zh", "fr", "la", "it", "de", "hi"},
		},
		{
			releaseName: "Sampurna.2023.Bengali.S02.1080p.AMZN.WEB-DL.DD+2.0.H.265-TheBiscuitMan",
			expectedLanguages: []string{"bn"},
		},
		{
			releaseName: "Kingdom.of.the.Planet.of.the.Apes.2024.HDRIP.1080P.[xDark [SaveHD] Latin + English + Hindi.mp4",
			expectedLanguages: []string{"en", "la", "hi"},
		},
		{
			releaseName: "The Karate Kid Part III 1989 1080p DUAL TİVİBU WEB-DL x264 AAC - HdT",
			expectedLanguages: []string{"tr"},
		},
		{
			releaseName: "The French Connection 1971 Remastered BluRay 1080p REMUX AVC DTS-HD MA 5 1-LEGi0N",
			expectedLanguages: []string{},
		},
		{
			releaseName: "The.Gorge.2025.PLSUB.1080p.ATVP.WEB-DL.DDP5.1.Atmos.H.264-APEX.mkv",
			expectedLanguages: []string{"pl"},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.releaseName)
		if !equalStringSlices(result.Languages, tt.expectedLanguages) {
			t.Fatalf("%s: Languages = %v, want %v", tt.releaseName, result.Languages, tt.expectedLanguages)
		}
	}
}

func TestTranslateLanguages(t *testing.T) {
	cases := []struct {
		releaseName string
		expectedLanguages []string
	}{
		{
			releaseName: "madagascar 720p hebrew dubbed.mkv",
			expectedLanguages: []string{"Hebrew"},
		},
		{
			releaseName: "Into.the.Night.S01E04.Ayaz.1080p.NF.WEB-DL.DDP5.1.x264-NTG_track17_[heb].srt",
			expectedLanguages: []string{"Hebrew"},
		},
		{
			releaseName: "The.Protector.2018.S03.TURKISH.WEBRip.x264-ION10",
			expectedLanguages: []string{"Turkish"},
		},
		{
			releaseName: "Recep Ivedik 6 (2020) NETFLIX 720p WEBDL (Turkish) - ExtremlymTorrents",
			expectedLanguages: []string{"Turkish"},
		},
		{
			releaseName: "The Insider*1999*[DVD5][PAL][ENG, POL, sub. ROM, TUR]",
			expectedLanguages: []string{"English", "Polish", "Romanian", "Turkish"},
		},
		{
			releaseName: "Japanese.Story.2003.1080p.WEBRip.x264-RARBG",
			expectedLanguages: []string{},
		},
		{
			releaseName: "[ Torrent9.cz ] The.InBetween.S01E10.FiNAL.HDTV.XviD-EXTREME.avi",
			expectedLanguages: []string{},
		},
		{
			releaseName: "Thai Massage (2022) 720p PDVDRip x264 AAC.mkv",
			expectedLanguages: []string{},
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.ParseWithOptions(tt.releaseName, ParseOptions{TranslateLanguages: true})
		if !equalStringSlices(result.Languages, tt.expectedLanguages) {
			t.Fatalf("%s: Languages = %v, want %v", tt.releaseName, result.Languages, tt.expectedLanguages)
		}
	}
}
