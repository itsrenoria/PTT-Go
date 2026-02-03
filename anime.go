package ptt

// AddAnimeHandlers adds anime-specific handlers to the parser.
func AddAnimeHandlers(p *Parser) {
	addAnimeGroupHandlers(p)
}

func addAnimeGroupHandlers(p *Parser) {
	// Episode code (8 hex characters in brackets)
	p.AddRegexHandler("anime", re(`\b\[([A-F0-9]{8})\]\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Common anime release groups
	animeGroups := []string{
		// Major groups
		`\[Yameii\]|-Yameii\b`,
		`\[subsplease\]`,
		`\[erai-raws\]`,
		`\[hs\]`,
		`\[hi10\]`,
		`\[Judas\]|\bJudas$`,
		`\[ember\]`,
		`\[AkihitoSubs\]`,
		`\[Tsundere-Raws\]`,
		`\[SmallSizedAnimations\]`,
		`\[Setsugen\]`,
		`\[asenshi\]`,
		`\[Commie\]`,
		`\[GJM\]`,
		`\[Underwater\]`,
		`\[FFF\]`,
		`\[UTW\]`,
		`\[Mazui\]`,
		`\[gg\]`,
		`\[Coalgirls\]`,
		`\[Kaylith\]`,
		`\[HorribleSubs\]`,
		`\[PuyaSubs!\]`,
		`\[LostYears\]`,
		`\[Reaktor\]`,
		`\[Vivid\]`,
		`\[NB-RAWs\]`,
		`\[HnY-Fansubs\]`,
		`\[Seed-Raws\]`,
		`\[ANK-Raws\]`,
		`\[Moozzi2\]`,
		`\[Beatrice-Raws\]`,
		`\[CBM\]`,
		`\[Cleo\]`,
		`\[DKB\]`,
		`\[D-Z0N3\]`,
		`\[EMBER\]`,
		`\[Exiled-Destiny\]`,
		`\[F-D\]`,
		`\[Final8\]`,
		`\[Golumpa\]`,
		`\[Hamasaki-Fansubs\]`,
		`\[KH\]`,
		`\[MTBB\]`,
		`\[Neo-Raws\]`,
		`\[NoobSubs\]`,
		`\[OMDA\]`,
		`\[SSA\]`,
		`\[TBox\]`,
		`\[UDF\]`,
		`\[animeawake\]`,
		`\[anime-empire\]`,
		`\[ACX\]`,
		`\[a-s\]`,
		`\[(AnimeRG)\]`,
		`\[AnimeRG\]`,
		`\[BenjiD\]`,
		`\[DameDesuYo\]`,
		`\[DDY\]`,
		`\[E-D\]`,
		`\[Eng Sub\]`,
		`\[FFA\]`,
		`\[GM-Team\]`,
		`\[HR\]`,
		`\[SakuraCircle\]`,
		`\[SubsPlease\]`,
		`\[URANiME\]`,
		`A-Destiny`,
		`AoT-RAWS`,
		`BURNING COSMO`,
		`Cleo-\d`,
		`\bDBR\b`,
		`DB-?BR`,
		`Dead Fish`,
		`Deadfish`,
		`ECLIPSE`,
		`-EMBER\b`,
		`ETERNITY`,
		`Exiled-Destiny`,
		`GEASS`,
		`-GZ$`,
		`HANABI`,
		`HR-GZ`,
		`HnY-Fansubs`,
		`KamiFS`,
		`KINO`,
		`LostYears`,
		`LolSubs`,
		`MeGusta`,
		`MiG Fansub`,
		`MKVDV`,
		`MZABI`,
		`Nep Blanc`,
		`NB-RAW`,
		`NanDesuKa`,
		`NoGrp`,
		`-NuXX\b`,
		`Plex-Anime`,
		`POCKET`,
		`QaS`,
		`Raizel`,
		`RAS`,
		`Reaktor`,
		`-S.A.L\b`,
		`Saizen`,
		`SakuraCircle`,
		`Scyrous`,
		`ShadyCrab`,
		`ShY`,
		`-Skalka\b`,
		`Spark`,
		`Tempest`,
		`-TMd\b`,
		`URANiME`,
		`VCB-S`,
		`VCB-Studio`,
		`ViciousCycle`,
		`\bYui\b`,
		`YOMI`,
		`-Z4ST1N\b`,
		`-YADNUM`,
		`-Zetto\b`,
		`zxa`,
		`a4e`,
	}

	for _, pattern := range animeGroups {
		p.AddRegexHandler("anime", re(pattern), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
	}

	// Japanese characters indicate anime
	p.AddRegexHandler("anime", reExact(`[\x{3040}-\x{30FF}\x{4E00}-\x{9FFF}]+`), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})

	// BD/Blu-ray anime patterns
	p.AddRegexHandler("anime", re(`\bBDMV\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
	p.AddRegexHandler("anime", re(`\b(BD|BDRip|BluRay).*(x264|x265|HEVC).*1080p\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
}

// init registers anime handlers with the default parser
func init() {
	// Anime handlers are added after main parser init
	// They will be called in AddDefaults
}
