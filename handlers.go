package ptt

import (
	"regexp"
)

// AddDefaults adds all default handlers to the parser.
func AddDefaults(p *Parser) {
	addResolutionHandlers(p)
	addYearHandlers(p)
	addContainerHandlers(p)
	addEpisodeCodeHandlers(p)
	addQualityHandlers(p)
	addCodecHandlers(p)
	addAudioHandlers(p)
	addHDRHandlers(p)
	addBitDepthHandlers(p)
	addEditionHandlers(p)
	addSeasonHandlers(p)
	addEpisodeHandlers(p)
	addLanguageHandlers(p)
	addNetworkHandlers(p)
	addGroupHandlers(p)
	addExtensionHandlers(p)
	addBooleanFlagHandlers(p)
	AddAnimeHandlers(p)
	AddAdultHandler(p)
}

// Helper to compile regex with case insensitive flag
func re(pattern string) *regexp.Regexp {
	return regexp.MustCompile("(?i)" + pattern)
}

// Helper to compile regex without case insensitive flag
func reExact(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

func addResolutionHandlers(p *Parser) {
	// Explicit resolutions with dimensions
	p.AddRegexHandler("resolution", re(`\[?\]?3840x\d{4}[\])?]?`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\[?\]?1920x\d{3,4}[\])?]?`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\[?\]?1280x\d{3}[\])?]?`), TransformValue("720p"), HandlerOptions{Remove: true})

	// Standard resolutions
	p.AddRegexHandler("resolution", re(`(?:QHD|QuadHD|WQHD)`), TransformValue("1440p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:Full HD|FHD)`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)(2160p?|4k)`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)1080p?`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)720p?`), TransformValue("720p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)480p?`), TransformValue("480p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\b4k|2160p?\b`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(\d{3,4}[pi])`), TransformLowercase, HandlerOptions{Remove: true})
}

func addYearHandlers(p *Parser) {
	// Year range pre-check
	p.AddRegexHandler("year", re(`\b19\d{2}\s?-\s?20\d{2}\b`), TransformFirstInteger, HandlerOptions{Remove: false})
	// Standard years
	p.AddRegexHandler("year", re(`\b(20[0-9]{2}|2100)\b`), TransformInteger, HandlerOptions{Remove: true})
	p.AddRegexHandler("year", re(`[([]?(?:19\d|20[012])\d[)\]]?`), TransformInteger, HandlerOptions{Remove: true})
}

func addContainerHandlers(p *Parser) {
	p.AddRegexHandler("container", re(`\.?[\[(]?\b(MKV|AVI|MP4|WMV|MPG|MPEG)\b[\])]?`), TransformLowercase, HandlerOptions{Remove: false})
}

func addEpisodeCodeHandlers(p *Parser) {
	p.AddRegexHandler("episode_code", re(`[\[\(]([A-Fa-f0-9]{8})[\]\)]`), TransformUppercase, HandlerOptions{Remove: true})
}

func addQualityHandlers(p *Parser) {
	// REMUX
	p.AddRegexHandler("quality", re(`\bBlu[ .-]*Ray\b.*remux`), TransformValue("BluRay REMUX"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`(?:BD|BR|UHD)[- ]?remux`), TransformValue("BluRay REMUX"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bremux\b`), TransformValue("REMUX"), HandlerOptions{Remove: true})

	// BluRay
	p.AddRegexHandler("quality", re(`\bBlu[ .-]*Ray\b`), TransformValue("BluRay"), HandlerOptions{Remove: true})

	// Web sources
	p.AddRegexHandler("quality", re(`\bWEB[ .-]*Rip\b`), TransformValue("WEBRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bWEB[ .-]*(DL|.BDrip|.DLRIP)\b`), TransformValue("WEB-DL"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bWEB\b`), TransformValue("WEB"), HandlerOptions{Remove: true, SkipFromTitle: true})

	// Rips
	p.AddRegexHandler("quality", re(`\bUHD[ .-]*Rip\b`), TransformValue("UHDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD[ .-]*Rip\b`), TransformValue("HDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:BR|Blu[ .-]*Ray)[ .-]*Rip\b`), TransformValue("BRRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bBD[ .-]*Rip\b|\bBDR\b`), TransformValue("BDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:HD[ .-]*)?DVD[ .-]*Rip\b`), TransformValue("DVDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD.?TV.?Rip\b`), TransformValue("HDTVRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bTVRips?\b`), TransformValue("TVRip"), HandlerOptions{Remove: true})

	// Other sources
	p.AddRegexHandler("quality", re(`\bDVD(?:R\d?|.*Mux)?\b`), TransformValue("DVD"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD(.?TV)?\b`), TransformValue("HDTV"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bPDTV\b`), TransformValue("PDTV"), HandlerOptions{Remove: true})

	// Cam/TS
	p.AddRegexHandler("quality", re(`\b(?:H[DQ][ .-]*)?CAM(?:H[DQ])?(?:[ .-]*Rip)?\b`), TransformValue("CAM"), HandlerOptions{Remove: true, SkipFromTitle: true})
	p.AddRegexHandler("quality", re(`\b(?:HD[ .-]*)?T(?:ELE)?S(?:YNC)?(?:Rip)?\b`), TransformValue("TeleSync"), HandlerOptions{Remove: true})
}

func addCodecHandlers(p *Parser) {
	p.AddRegexHandler("codec", re(`\b[hx][\. \-]?264\b`), TransformValue("avc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\b[hx][\. \-]?265\b`), TransformValue("hevc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\bHEVC10(bit)?\b|\b[xh][\. \-]?265\b`), TransformValue("hevc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\bhevc(?:\s?10)?\b`), TransformValue("hevc"), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bdivx|xvid\b`), TransformValue("xvid"), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bavc\b`), TransformValue("avc"), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bav1\b`), TransformValue("av1"), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\b(?:mpe?g\d*)\b`), TransformValue("mpeg"), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
}

func addAudioHandlers(p *Parser) {
	p.AddRegexHandler("audio", re(`\bDTS.?HD.?Ma(ster)?|DTS.?X\b`), TransformUniqConcat(TransformValue("DTS Lossless")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bDTS(?:.?HD.?HR|HD)?\b`), TransformUniqConcat(TransformValue("DTS Lossy")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\b(Dolby.?)?Atmos\b`), TransformUniqConcat(TransformValue("Atmos")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\b(True[ .-]?HD|\.True\.)\b`), TransformUniqConcat(TransformValue("TrueHD")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bFLAC(?:\d\.\d)?(?:x\d+)?\b`), TransformUniqConcat(TransformValue("FLAC")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`DD[2p\+]|DD Plus|Dolby Digital Plus|DDP(5[ \._]1)?|E-?AC-?3`), TransformUniqConcat(TransformValue("Dolby Digital Plus")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\b(DD|Dolby.?Digital|AC-?3(x2)?)\b`), TransformUniqConcat(TransformValue("Dolby Digital")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bQ?Q?AAC(x?2)?\b`), TransformUniqConcat(TransformValue("AAC")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bL?PCM\b`), TransformUniqConcat(TransformValue("PCM")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bOPUS\b`), TransformUniqConcat(TransformValue("OPUS")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bMP3\b`), TransformUniqConcat(TransformValue("MP3")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
}

func addHDRHandlers(p *Parser) {
	p.AddRegexHandler("hdr", re(`\bDV\b|dolby.?vision|\bDoVi\b`), TransformUniqConcat(TransformValue("DV")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`HDR10(?:\+|[-\.\s]?plus)`), TransformUniqConcat(TransformValue("HDR10+")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`\bHDR(?:10)?\b`), TransformUniqConcat(TransformValue("HDR")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`\bSDR\b`), TransformUniqConcat(TransformValue("SDR")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
}

func addBitDepthHandlers(p *Parser) {
	p.AddRegexHandler("bit_depth", re(`\bhevc\s?10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})
	p.AddRegexHandler("bit_depth", re(`(?:8|10|12)[-\.]?bit\b`), TransformNone, HandlerOptions{Remove: true})
	p.AddRegexHandler("bit_depth", re(`\bhdr10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})
	p.AddRegexHandler("bit_depth", re(`\bhi10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})
}

func addEditionHandlers(p *Parser) {
	p.AddRegexHandler("edition", re(`\bUltimate[\.\s\-\+_\/(),]Edition\b`), TransformValue("Ultimate Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bExtended[\.\s\-\+_\/(),]Director(')?s\b`), TransformValue("Directors Cut"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\b(custom.?)?Extended\b`), TransformValue("Extended Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bDirector(')?s.?Cut\b`), TransformValue("Directors Cut"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bCollector(')?s\b`), TransformValue("Collectors Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bTheatrical\b`), TransformValue("Theatrical"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\buncut\b`), TransformValue("Uncut"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bIMAX\b`), TransformValue("IMAX"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bRemaster(?:ed)?\b`), TransformValue("Remastered"), HandlerOptions{Remove: true, SkipIfAlreadyFound: true})
}

func addSeasonHandlers(p *Parser) {
	// Multi-season ranges like S01-S03
	p.AddRegexHandler("seasons", re(`(?:complete\W|seasons?\W|\W|^)[([]?(s\d{2,}-\d{2,}\b)[)\]]?`), TransformRange, HandlerOptions{Remove: true})
	// Season with number
	p.AddRegexHandler("seasons", re(`(?:saison|seizoen|season|series|temp(?:orada)?):?[ .]?(\d{1,2})\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	// S01, S1
	p.AddRegexHandler("seasons", re(`\bs(\d{1,3})(?:[\Wex]|\d{2}\b|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false, SkipIfAlreadyFound: false})
	// 1x01 format
	p.AddRegexHandler("seasons", re(`(?:\D|^)(\d{1,2})[xх]\d{1,3}(?:\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
}

func addEpisodeHandlers(p *Parser) {
	// Episode ranges like E01-E05
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)e[ .]?[([]?(\d{1,3}(?:[ .-]*(?:[&+]|e){1,2}[ .]?\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	// S01E01, S01.E01
	p.AddRegexHandler("episodes", re(`[st]\d{1,2}[. ]?[xх-]?[. ]?(?:e|x|х|ep|-|\.)[ .]?(\d{1,4})(?:[abc]|v0?[1-4]|\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	// Episode with label
	p.AddRegexHandler("episodes", re(`\b[ée]p?(?:isode)?[. ]?[-:#№]?[ .]?(\d{1,4})(?:[abc]|v0?[1-4]|\W|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	// 1x01 format
	p.AddRegexHandler("episodes", re(`(?:\D|^)\d{1,2}[. ]?[xх][. ]?(\d{1,3})(?:[abc]|v0?[1-4]|\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	// E01 at end
	p.AddRegexHandler("episodes", re(`E(\d+)\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false, SkipIfAlreadyFound: true})
}

func addLanguageHandlers(p *Parser) {
	// English
	p.AddRegexHandler("languages", re(`\bengl?(?:sub[A-Z]*)?\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\benglish\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Japanese
	p.AddRegexHandler("languages", re(`\b(?:JP|JAP|JPN)\b`), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(japanese|japon[eê]s)\b`), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Korean
	p.AddRegexHandler("languages", re(`\b(?:KOR|kor[ .-]?sub)\b`), TransformUniqConcat(TransformValue("ko")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(korean|coreano)\b`), TransformUniqConcat(TransformValue("ko")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Chinese
	p.AddRegexHandler("languages", re(`\b(?:mand[ae]rin|ch[sn])\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(chinese|chin[eê]s)\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// French
	p.AddRegexHandler("languages", re(`\bFR(?:a|e|anc[eê]s|VF[FQIB2]?)?\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bFRENCH\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})

	// Spanish
	p.AddRegexHandler("languages", re(`\b(?:audio.)?(?:ESP?|spa|espa[nñ]ola?|castellano)\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(spanish|espanhol)\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Portuguese
	p.AddRegexHandler("languages", re(`\b(?:p[rt]|en|port)[. (\\/-]*BR\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFound: false, Remove: true})
	p.AddRegexHandler("languages", re(`\bportugu[eèê]s[ea]?\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFound: false})

	// Italian
	p.AddRegexHandler("languages", re(`\b-?ITA\b`), TransformUniqConcat(TransformValue("it")), HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bitaliano?\b`), TransformUniqConcat(TransformValue("it")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// German
	p.AddRegexHandler("languages", re(`\b(?:GER|DEU)\b`), TransformUniqConcat(TransformValue("de")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(german|alem[aã]o)\b`), TransformUniqConcat(TransformValue("de")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Russian
	p.AddRegexHandler("languages", re(`\bRUS?\b`), TransformUniqConcat(TransformValue("ru")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(russian|russo)\b`), TransformUniqConcat(TransformValue("ru")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Hindi
	p.AddRegexHandler("languages", re(`\bhin(?:di)?\b`), TransformUniqConcat(TransformValue("hi")), HandlerOptions{SkipIfAlreadyFound: false})

	// Arabic
	p.AddRegexHandler("languages", re(`\b(?:arabic|[aá]rabe|ara)\b`), TransformUniqConcat(TransformValue("ar")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Dutch
	p.AddRegexHandler("languages", re(`\b(?:NL|dut|holand[eê]s)\b`), TransformUniqConcat(TransformValue("nl")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bdutch\b`), TransformUniqConcat(TransformValue("nl")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})

	// Polish
	p.AddRegexHandler("languages", re(`\b(?:PL|pol)\b`), TransformUniqConcat(TransformValue("pl")), HandlerOptions{SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(polish|polon[eê]s|polaco)\b`), TransformUniqConcat(TransformValue("pl")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Turkish
	p.AddRegexHandler("languages", re(`\b(?:turkish|tur(?:co)?)\b`), TransformUniqConcat(TransformValue("tr")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})

	// Thai
	p.AddRegexHandler("languages", re(`\b(thai|tailand[eê]s)\b`), TransformUniqConcat(TransformValue("th")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFound: false})

	// Vietnamese
	p.AddRegexHandler("languages", re(`\bvietnamese\b`), TransformUniqConcat(TransformValue("vi")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})

	// Indonesian
	p.AddRegexHandler("languages", re(`\bind(?:onesian)?\b`), TransformUniqConcat(TransformValue("id")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: false})
}

func addNetworkHandlers(p *Parser) {
	p.AddRegexHandler("network", re(`\bATVP?\b`), TransformValue("Apple TV"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bAMZN\b`), TransformValue("Amazon"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bNF|Netflix\b`), TransformValue("Netflix"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bDSNY?P?\b`), TransformValue("Disney"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bH(MAX|BO)\b`), TransformValue("HBO"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bHULU\b`), TransformValue("Hulu"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\b(Crunchyroll|[. -]CR[. -])\b`), TransformValue("Crunchyroll"), HandlerOptions{Remove: true})
}

func addGroupHandlers(p *Parser) {
	// Group in brackets at start - e.g. [GROUP]
	p.AddRegexHandler("group", re(`^\[([^\[\]]+)\]`), TransformNone, HandlerOptions{Remove: false})
	// Group at end after dash - e.g. -GROUP or -GROUP.mkv
	p.AddRegexHandler("group", re(`-([A-Za-z0-9_]+)(?:\.[A-Za-z]{2,4})?$`), TransformNone, HandlerOptions{Remove: false})
	// Group in parentheses at end - e.g. (GROUP)
	p.AddRegexHandler("group", re(`\(([A-Za-z0-9_]+)\)(?:\.[A-Za-z]{2,4})?$`), TransformNone, HandlerOptions{Remove: false})
}

func addExtensionHandlers(p *Parser) {
	p.AddRegexHandler("extension", re(`\.(3g2|3gp|avi|flv|mkv|mk3d|mov|mp2|mp4|m4v|mpe|mpeg|mpg|mpv|webm|wmv|ogm|divx|ts|m2ts|iso|vob|sub|idx|ttxt|txt|smi|srt|ssa|ass|vtt|nfo|html)$`), TransformLowercase, HandlerOptions{Remove: true})
}

func addBooleanFlagHandlers(p *Parser) {
	// Trash detection (CAM, TS, etc.) - simplified without negative lookahead
	p.AddRegexHandler("trash", re(`\b(?:H[DQ][ .-]*)?CAM(?:H[DQ])?(?:[ .-]*Rip|Rp)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\b(?:HD[ .-]*)?T(?:ELE)?(C|S)(?:INE|YNC)?(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bPre.?DVD(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})

	// Adult
	p.AddRegexHandler("adult", re(`\b(XXX|xxx|Xxx)\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Scene
	p.AddRegexHandler("scene", re(`\b(-CAKES|-GGEZ|-GGWP|-GLHF|-GOSSIP|-NAISU|-KOGI|-PECULATE|-SLOT)\b`), TransformBoolean, HandlerOptions{Remove: false})

	// Torrent extension
	p.AddRegexHandler("torrent", re(`\.torrent$`), TransformBoolean, HandlerOptions{Remove: true})

	// Proper
	p.AddRegexHandler("proper", re(`\b(?:REAL.)?PROPER\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Repack
	p.AddRegexHandler("repack", re(`\bREPACK|RERIP\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Retail
	p.AddRegexHandler("retail", re(`\bRetail\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Remastered
	p.AddRegexHandler("remastered", re(`\bRemaster(?:ed)?\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Documentary
	p.AddRegexHandler("documentary", re(`\bDOCU(?:menta?ry)?\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true})

	// Unrated
	p.AddRegexHandler("unrated", re(`\bunrated\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Uncensored
	p.AddRegexHandler("uncensored", re(`\buncensored\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Hardcoded
	p.AddRegexHandler("hardcoded", re(`\b(HC|HARDCODED)\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Convert
	p.AddRegexHandler("convert", re(`\bCONVERT\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Upscaled
	p.AddRegexHandler("upscaled", re(`\b(?:AI.?)?(Upscal(ed?|ing)|Enhanced?)\b`), TransformBoolean, HandlerOptions{Remove: false})

	// Dubbed
	p.AddRegexHandler("dubbed", re(`\b(Fan.*)?(?:DUBBED|dublado|dubbing|DUBS?)\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("dubbed", re(`\bMULTi\b`), TransformBoolean, HandlerOptions{Remove: true})

	// Subbed
	p.AddRegexHandler("subbed", re(`\bmulti(?:ple)?[ .-]*(?:su?$|sub\w*|dub\w*)\b|msub`), TransformBoolean, HandlerOptions{Remove: true})

	// 3D
	p.AddRegexHandler("3d", re(`\b((Half.)?SBS|HSBS)\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\bBluRay3D\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\b3D\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})

	// Complete
	p.AddRegexHandler("complete", re(`\b(?:INTEGRALE?|INTÉGRALE?)\b`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`(Movie|Complete).Collection`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`(?:\bthe\W)?(?:\bcomplete\b|\bfull\b|\ball\b)\b.*\b(?:series|seasons|collection|episodes|set|pack|movies)\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("complete", re(`duology|trilogy|quadr[oi]logy|tetralogy|pentalogy|hexalogy|heptalogy|anthology`), TransformBoolean, HandlerOptions{SkipIfAlreadyFound: false})

	// Commentary
	p.AddRegexHandler("commentary", re(`\bcommentary\b`), TransformBoolean, HandlerOptions{Remove: true})

	// PPV
	p.AddRegexHandler("ppv", re(`\bPPV\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true, Remove: true})
}
