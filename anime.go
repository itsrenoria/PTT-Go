package ptt

import "strings"

type animePattern struct {
	pattern    string
	ignoreCase bool
}

// AddAnimeHandlers adds anime-specific handlers to the parser.
func AddAnimeHandlers(p *Parser) {
	addAnimeGroupHandlers(p)
}

func addAnimeGroupHandlers(p *Parser) {
	// Episode code (8 hex characters in brackets)
	p.AddRegexHandler("anime", re(`\b\[([A-F0-9]{8})\]\b`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFound: true})

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Anime {
			return nil
		}
		if ctx.Result.Group != "" {
			lowerGroup := strings.ToLower(ctx.Result.Group)
			for _, needle := range []string{"subsplease", "erai-raws", "horriblesubs"} {
				if lowerGroup == needle {
					matchIndex := 0
					if info := ctx.Matched["group"]; info != nil {
						matchIndex = info.MatchIndex
					}
					return setAnimeMatch(ctx, ctx.Result.Group, matchIndex)
				}
			}
		}
		lower := strings.ToLower(ctx.Title)
		for _, needle := range []string{"subsplease", "erai-raws", "horriblesubs"} {
			if idx := strings.Index(lower, needle); idx >= 0 {
				return setAnimeMatch(ctx, ctx.Title[idx:idx+len(needle)], idx)
			}
		}
		return nil
	})

	addAnimeSpecialHandlers(p)

	for _, entry := range animeGroupPatterns {
		pattern := entry.pattern
		if entry.ignoreCase {
			p.AddRegexHandler("anime", re(pattern), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
			continue
		}
		p.AddRegexHandler("anime", reExact(pattern), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
	}
}

func addAnimeSpecialHandlers(p *Parser) {
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Anime {
			return nil
		}

		title := ctx.Title
		if title == "" {
			return nil
		}

		if idx := strings.Index(title, "[Tsundere]"); idx >= 0 {
			return setAnimeMatch(ctx, "[Tsundere]", idx)
		}
		if idx := strings.Index(title, "-Tsundere"); idx >= 0 {
			end := idx + len("-Tsundere")
			if end >= len(title) || title[end] != '-' {
				return setAnimeMatch(ctx, "-Tsundere", idx)
			}
		}

		if idx := strings.Index(title, "[Aergia]"); idx >= 0 {
			return setAnimeMatch(ctx, "[Aergia]", idx)
		}
		if idx := strings.Index(title, "-Aergia"); idx >= 0 {
			if !strings.HasPrefix(title[idx:], "-Aergia-raws") {
				return setAnimeMatch(ctx, "-Aergia", idx)
			}
		}

		if idx := strings.Index(title, "[Vodes]"); idx >= 0 {
			return setAnimeMatch(ctx, "[Vodes]", idx)
		}
		if idx := strings.Index(title, "-Vodes"); idx >= 0 {
			if idx < 3 || title[idx-3:idx] != "Not" {
				return setAnimeMatch(ctx, "-Vodes", idx)
			}
		}

		return nil
	})
}

func setAnimeMatch(ctx *ParseContext, rawMatch string, matchIndex int) *MatchResult {
	ctx.Result.Anime = true
	if ctx.Matched["anime"] == nil {
		ctx.Matched["anime"] = &MatchInfo{
			RawMatch:   rawMatch,
			MatchIndex: matchIndex,
		}
	}
	return &MatchResult{
		RawMatch:      rawMatch,
		MatchIndex:    matchIndex,
		Remove:        false,
		SkipFromTitle: false,
	}
}

func isAnimeByGroup(title string) bool {
	lower := strings.ToLower(title)
	for _, needle := range []string{
		"subsplease",
		"erai-raws",
		"horriblesubs",
		"judas",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

var animeGroupPatterns = []animePattern{
	{pattern: "\\[Yameii\\]|-Yameii\\b", ignoreCase: false},
	{pattern: "\\[Legion\\]|-Legion\\b", ignoreCase: false},
	{pattern: "\\[sam\\]|-sam\\b", ignoreCase: false},
	{pattern: "\\b(LostYears)\\b", ignoreCase: false},
	{pattern: "\\[Spark\\]|-Spark\\b", ignoreCase: false},
	{pattern: "\\b(HorribleRips)\\b", ignoreCase: false},
	{pattern: "\\b(HorribleSubs)\\b", ignoreCase: false},
	{pattern: "\\b(SubsPlease)\\b", ignoreCase: true},
	{pattern: "\\[EMBER\\]|-EMBER\\b", ignoreCase: false},
	{pattern: "\\[Judas\\]|-Judas", ignoreCase: false},
	{pattern: "\\b(BlueLobster)\\b", ignoreCase: false},
	{pattern: "\\b(Erai-raws)\\b", ignoreCase: false},
	{pattern: "\\[GHOST\\]|-GHOST\\b", ignoreCase: false},
	{pattern: "\\b(?:Ani(?:me|s)|[Аа]ниме)\\b", ignoreCase: false},
	{pattern: "\\b(Arg0)\\b", ignoreCase: false},
	{pattern: "\\b(LYS1TH3A)\\b", ignoreCase: false},
	{pattern: "\\b(OZR)\\b", ignoreCase: false},
	{pattern: "\\b(SCY)\\b", ignoreCase: false},
	{pattern: "\\[smol\\]|-smol\\b", ignoreCase: false},
	{pattern: "\\[Vanilla\\]|-Vanilla\\b", ignoreCase: false},
	{pattern: "\\b(ZeroBuild)\\b", ignoreCase: false},
	{pattern: "\\b(0x539)\\b", ignoreCase: false},
	{pattern: "\\[Alt\\]|-Alt\\b", ignoreCase: false},
	{pattern: "\\[ARC\\]|-ARC\\b", ignoreCase: false},
	{pattern: "\\[Arid\\]|-Arid\\b", ignoreCase: false},
	{pattern: "\\b(aro)\\b", ignoreCase: false},
	{pattern: "\\b(Baws)\\b", ignoreCase: false},
	{pattern: "\\b(BKC)\\b", ignoreCase: false},
	{pattern: "\\b(Brrrrrrr)\\b", ignoreCase: false},
	{pattern: "\\b(Chotab)\\b", ignoreCase: false},
	{pattern: "\\[Crow\\]|-Crow\\b", ignoreCase: false},
	{pattern: "\\b(CUNNY)\\b", ignoreCase: false},
	{pattern: "\\b(CsS)\\b", ignoreCase: false},
	{pattern: "\\b(D-Z0N3)\\b", ignoreCase: false},
	{pattern: "\\b(Dae)\\b", ignoreCase: false},
	{pattern: "\\b(Datte13)\\b", ignoreCase: false},
	{pattern: "\\[Drag\\]|-Drag\\b", ignoreCase: false},
	{pattern: "\\b(FLFL)\\b", ignoreCase: false},
	{pattern: "\\b(hydes)\\b", ignoreCase: false},
	{pattern: "\\b(iKaos)\\b", ignoreCase: false},
	{pattern: "\\b(JySzE)\\b", ignoreCase: false},
	{pattern: "\\[Lulu\\]|-Lulu\\b", ignoreCase: false},
	{pattern: "\\b(Matsya)\\b", ignoreCase: false},
	{pattern: "\\b(MC)\\b", ignoreCase: false},
	{pattern: "\\[Metal\\]|-Metal\\b", ignoreCase: false},
	{pattern: "\\b(MTBB)\\b", ignoreCase: false},
	{pattern: "\\[Not-Vodes\\]|-Not-Vodes\\b", ignoreCase: false},
	{pattern: "\\b(Noyr)\\b", ignoreCase: false},
	{pattern: "\\b(NSDAB)\\b", ignoreCase: false},
	{pattern: "\\b(Okay-Subs)\\b", ignoreCase: false},
	{pattern: "\\b(pog42)\\b", ignoreCase: false},
	{pattern: "\\b(pyroneko)\\b", ignoreCase: false},
	{pattern: "\\b(RAI)\\b", ignoreCase: false},
	{pattern: "\\b(Reza)\\b", ignoreCase: false},
	{pattern: "\\b(Shimatta)\\b", ignoreCase: false},
	{pattern: "\\[Smoke\\]|-Smoke\\b", ignoreCase: false},
	{pattern: "\\b(Spirale)\\b", ignoreCase: false},
	{pattern: "\\[Thighs\\]|-Thighs\\b", ignoreCase: false},
	{pattern: "\\b(UDF)\\b", ignoreCase: false},
	{pattern: "\\[Yuki\\]|-Yuki\\b", ignoreCase: false},
	{pattern: "\\b(torenter69)\\b", ignoreCase: false},
	{pattern: "\\b(Golumpa)\\b", ignoreCase: false},
	{pattern: "\\b(KamiFS)\\b", ignoreCase: false},
	{pattern: "\\[AC\\]|-AC$", ignoreCase: false},
	{pattern: "\\b(ASC)\\b", ignoreCase: false},
	{pattern: "\\b(AssMix)\\b", ignoreCase: false},
	{pattern: "\\[Ayashii\\]|-Ayashii\\b", ignoreCase: false},
	{pattern: "\\b(CBT)\\b", ignoreCase: false},
	{pattern: "\\b(CTR)\\b", ignoreCase: false},
	{pattern: "\\b(CyC)\\b", ignoreCase: false},
	{pattern: "\\[Dekinai\\]|-Dekinai\\b", ignoreCase: false},
	{pattern: "\\[EXP\\]|-EXP\\b", ignoreCase: false},
	{pattern: "\\b(Galator)\\b", ignoreCase: false},
	{pattern: "\\b(GSK[._-]kun)\\b", ignoreCase: false},
	{pattern: "\\b(Holomux)\\b", ignoreCase: false},
	{pattern: "\\b(IK)\\b", ignoreCase: false},
	{pattern: "\\b(AnimeKaizoku)\\b|\\[Kaizoku\\]|-Kaizoku\\b", ignoreCase: false},
	{pattern: "\\b(Kametsu)\\b", ignoreCase: false},
	{pattern: "\\b(KH)\\b", ignoreCase: false},
	{pattern: "\\b(kuchikirukia)\\b", ignoreCase: false},
	{pattern: "\\b(LazyRemux)\\b", ignoreCase: false},
	{pattern: "\\b(MK)\\b", ignoreCase: false},
	{pattern: "\\[Mysteria\\]|-Mysteria\\b", ignoreCase: false},
	{pattern: "\\b(Netaro)\\b", ignoreCase: false},
	{pattern: "\\b(Pn8)\\b", ignoreCase: false},
	{pattern: "\\b(Pookie)\\b", ignoreCase: false},
	{pattern: "\\b(Quetzal)\\b", ignoreCase: false},
	{pattern: "\\b(Rasetsu)\\b", ignoreCase: false},
	{pattern: "\\[Senjou\\]|-Senjou\\b", ignoreCase: false},
	{pattern: "\\b(ShowY)\\b", ignoreCase: false},
	{pattern: "\\b(WBDP)\\b", ignoreCase: false},
	{pattern: "\\b(WSE)\\b", ignoreCase: false},
	{pattern: "\\b(Yoghurt)\\b", ignoreCase: false},
	{pattern: "\\[YURI\\]|-YURI\\b", ignoreCase: false},
	{pattern: "\\b(ZOIO)\\b", ignoreCase: false},
	{pattern: "\\b(ANThELIa)\\b", ignoreCase: false},
	{pattern: "\\b(AP)\\b", ignoreCase: false},
	{pattern: "\\b(BluDragon)\\b", ignoreCase: false},
	{pattern: "\\b(D4C)\\b", ignoreCase: false},
	{pattern: "\\b(Dragon-Releases)\\b", ignoreCase: false},
	{pattern: "\\b(E[.-]N[.-]D)\\b", ignoreCase: false},
	{pattern: "\\b(KAWAiREMUX)\\b", ignoreCase: false},
	{pattern: "\\b(MKVULTRA)\\b", ignoreCase: false},
	{pattern: "\\b(Raizel)\\b", ignoreCase: false},
	{pattern: "\\b(REVO)\\b", ignoreCase: false},
	{pattern: "\\b(SRLS)\\b", ignoreCase: false},
	{pattern: "\\b(TTGA)\\b", ignoreCase: false},
	{pattern: "\\b(ZR)\\b", ignoreCase: false},
	{pattern: "\\[Afro\\]|-Afro\\b", ignoreCase: false},
	{pattern: "\\[Akai\\]|-Akai\\b", ignoreCase: false},
	{pattern: "\\[Almighty\\]|-Almighty\\b", ignoreCase: false},
	{pattern: "\\[ANE\\]|-ANE$", ignoreCase: false},
	{pattern: "\\b(Asenshi)\\b", ignoreCase: false},
	{pattern: "\\b(BlurayDesuYo)\\b", ignoreCase: false},
	{pattern: "\\b(Bunny-Apocalypse)\\b", ignoreCase: false},
	{pattern: "\\[CH\\]|-CH\\b", ignoreCase: false},
	{pattern: "\\b(EJF)\\b", ignoreCase: false},
	{pattern: "\\b(Exiled-Destiny|E-D)\\b", ignoreCase: false},
	{pattern: "\\b(FFF)\\b", ignoreCase: false},
	{pattern: "\\b(Final8)\\b", ignoreCase: false},
	{pattern: "\\b(GS)\\b", ignoreCase: false},
	{pattern: "\\[Harunatsu\\]|-Harunatsu\\b", ignoreCase: false},
	{pattern: "\\[Impatience\\]|-Impatience\\b", ignoreCase: false},
	{pattern: "\\b(Inka-Subs)\\b", ignoreCase: false},
	{pattern: "\\[Judgment\\]|-Judgment\\b", ignoreCase: false},
	{pattern: "\\[Kantai\\]|-Kantai\\b", ignoreCase: false},
	{pattern: "\\b(LCE)\\b", ignoreCase: false},
	{pattern: "\\b(Licca)\\b", ignoreCase: false},
	{pattern: "\\[Nii-sama\\]|-Nii-sama\\b", ignoreCase: false},
	{pattern: "\\b(niizk)\\b", ignoreCase: false},
	{pattern: "\\b(Nishi-Taku)\\b", ignoreCase: false},
	{pattern: "\\b(OnDeed)\\b", ignoreCase: false},
	{pattern: "\\b(orz)\\b", ignoreCase: false},
	{pattern: "\\b(PAS)\\b", ignoreCase: false},
	{pattern: "\\b(peachflavored)\\b", ignoreCase: false},
	{pattern: "\\b(Saizen)\\b", ignoreCase: false},
	{pattern: "\\b(SCP-2223)\\b", ignoreCase: false},
	{pattern: "\\b(SHiN-gx)\\b", ignoreCase: false},
	{pattern: "\\b(SmugCat)\\b", ignoreCase: false},
	{pattern: "\\[Soldado\\]|-Soldado\\b", ignoreCase: false},
	{pattern: "\\[Sushi\\]|-Sushi\\b", ignoreCase: false},
	{pattern: "\\[Vivid\\]|-Vivid\\b", ignoreCase: false},
	{pattern: "\\[Watashi\\]|-Watashi\\b", ignoreCase: false},
	{pattern: "\\[Yabai\\]|-Yabai\\b", ignoreCase: false},
	{pattern: "\\b(Zurako)\\b", ignoreCase: false},
	{pattern: "\\b(A-L)\\b", ignoreCase: false},
	{pattern: "\\b(ANiHLS)\\b", ignoreCase: false},
	{pattern: "\\b(CBM)\\b", ignoreCase: false},
	{pattern: "\\b(DHD)\\b", ignoreCase: false},
	{pattern: "\\b(DragsterPS)\\b", ignoreCase: false},
	{pattern: "\\b(HAiKU)\\b", ignoreCase: false},
	{pattern: "\\b(Hark0N)\\b", ignoreCase: false},
	{pattern: "\\b(iAHD)\\b", ignoreCase: false},
	{pattern: "\\b(inid4c)\\b", ignoreCase: false},
	{pattern: "\\b(MCR)\\b", ignoreCase: false},
	{pattern: "\\[NPC\\]|-NPC\\b", ignoreCase: false},
	{pattern: "\\b(RedBlade)\\b", ignoreCase: false},
	{pattern: "\\b(RH)\\b", ignoreCase: false},
	{pattern: "\\b(SEV)\\b", ignoreCase: false},
	{pattern: "\\[STRiFE\\]|-STRiFE\\b", ignoreCase: false},
	{pattern: "\\b(TENEIGHTY)\\b", ignoreCase: false},
	{pattern: "\\b(WaLMaRT)\\b", ignoreCase: false},
	{pattern: "\\b(AkihitoSubs)\\b", ignoreCase: false},
	{pattern: "\\b(Arukoru)\\b", ignoreCase: false},
	{pattern: "\\[EDGE\\]|-EDGE\\b", ignoreCase: false},
	{pattern: "\\[naiyas\\]|-naiyas\\b", ignoreCase: false},
	{pattern: "\\b(Nep[ ._-]Blanc)\\b", ignoreCase: false},
	{pattern: "\\[Prof\\]|-Prof\\b", ignoreCase: false},
	{pattern: "\\b(Shirσ)\\b", ignoreCase: false},
	{pattern: "\\[YURASUKA\\]|-YURASUKA\\b", ignoreCase: false},
	{pattern: "\\b(GST)\\b", ignoreCase: false},
	{pattern: "\\b(KAN3D2M)\\b", ignoreCase: false},
	{pattern: "\\b(KS|KiyoshiStar)\\b", ignoreCase: false},
	{pattern: "\\[Lia\\]|-Lia\\b", ignoreCase: false},
	{pattern: "\\b(NanDesuKa)\\b", ignoreCase: false},
	{pattern: "\\b(URANIME)\\b", ignoreCase: false},
	{pattern: "\\b(VARYG)\\b", ignoreCase: false},
	{pattern: "\\[ZigZag\\]|-ZigZag\\b", ignoreCase: false},
	{pattern: "\\b(9volt)\\b", ignoreCase: false},
	{pattern: "\\b(GJM)\\b", ignoreCase: false},
	{pattern: "\\b(Kaleido)\\b", ignoreCase: false},
	{pattern: "\\b(SobsPlease)\\b", ignoreCase: false},
	{pattern: "\\b(Asenshi)\\b", ignoreCase: false},
	{pattern: "\\[Chihiro\\]|-Chihiro\\b", ignoreCase: false},
	{pattern: "\\b(Commie)\\b", ignoreCase: false},
	{pattern: "\\b(DameDesuYo)\\b", ignoreCase: false},
	{pattern: "\\[Doki\\]|-Doki\\b", ignoreCase: false},
	{pattern: "Asuka[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Beatrice[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Daddy[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Fumi[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Iriza[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Kawaiika[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "\\[km\\]|-km\\b", ignoreCase: false},
	{pattern: "Koi[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Lilith[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "LowPower[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "\\b(Moozzi2)\\b", ignoreCase: false},
	{pattern: "Nanako[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "NC[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "neko[ ._-]?(raws)", ignoreCase: false},
	{pattern: "New[ ._-]?(raws)", ignoreCase: false},
	{pattern: "Ohys[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Pandoratv[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "\\b(Raws-Maji)\\b", ignoreCase: false},
	{pattern: "\\b(ReinForce)\\b", ignoreCase: false},
	{pattern: "Scryous[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Seicher[ ._-]?(Raws)", ignoreCase: false},
	{pattern: "Shiniori[ ._-]?(Raws)", ignoreCase: false},
}
