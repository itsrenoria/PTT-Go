package ptt

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AddDefaults adds all default handlers to the parser.
func AddDefaults(p *Parser) {
	addYearPrecheckHandlers(p)
	addPreCleanupHandlers(p)
	addContainerHandlers(p)
	addTorrentHandlers(p)
	addAdultHandlers(p)
	addSceneHandlers(p)
	addExtrasHandlers(p)
	addPPVHandlers(p)
	addSiteHandlersEarly(p)
	addResolutionHandlers(p)
	addEpisodeCodeHandlers(p)
	addTrashHandlers(p)
	addDateHandlers(p)
	addCompletePreHandlers(p)
	addBitrateHandlers(p)
	addYearHandlers(p)
	addEditionHandlers(p)
	addUpscaledHandlers(p)
	addConvertHandlers(p)
	addHardcodedHandlers(p)
	addProperHandlers(p)
	addRepackHandlers(p)
	addRetailHandlers(p)
	addRemasteredHandlers(p)
	addDocumentaryHandlers(p)
	addUnratedHandlers(p)
	addUncensoredHandlers(p)
	addCommentaryHandlers(p)
	addRegionHandlers(p)
	addQualityHandlers(p)
	addBitDepthHandlers(p)
	addHDRHandlers(p)
	addCodecHandlers(p)
	addChannelHandlers(p)
	addAudioHandlers(p)
	addGroupHandlers(p)
	addVolumeHandlers(p)
	addPreLanguageHandlers(p)
	addCompleteHandlers(p)
	addSeasonHandlers(p)
	addEpisodeHandlers(p)
	addCountryHandlers(p)
	addLanguageHandlers(p)
	addInferLanguageHandlers(p)
	addSubbedHandlers(p)
	addDubbedHandlers(p)
	addGroupPostHandlers(p)
	addThreeDHandlers(p)
	addSizeHandlers(p)
	addSiteHandlersLate(p)
	addNetworkHandlers(p)
	addExtensionHandlers(p)
	addAudioMP3Handler(p)
	addGroupAdditionalHandlers(p)
	addTrashAdditionalHandlers(p)
	addTitleCleanupHandlers(p)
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

func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func startsWithFourWordChars(s string) bool {
	if len(s) < 4 {
		return false
	}
	for i := 0; i < 4; i++ {
		if !isWordChar(s[i]) {
			return false
		}
	}
	return true
}

func looksLikeDomain(s string) bool {
	dot := strings.LastIndex(s, ".")
	if dot == -1 || dot == len(s)-1 {
		return false
	}
	tld := s[dot+1:]
	if len(tld) < 2 || len(tld) > 4 {
		return false
	}
	for i := 0; i < len(tld); i++ {
		c := tld[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}

func isAfterWWWDomain(title string, start int) bool {
	if start <= 0 || title[start-1] != '.' {
		return false
	}
	lower := strings.ToLower(title[:start-1])
	idx := strings.LastIndex(lower, "www.")
	if idx == -1 {
		return false
	}
	segment := lower[idx+4:]
	if segment == "" {
		return false
	}
	for _, c := range segment {
		if c == ' ' || c == '/' || c == '\\' || c == '[' || c == ']' {
			return false
		}
	}
	return true
}

func hasSuffixIgnoreCase(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return strings.EqualFold(s[len(s)-len(suffix):], suffix)
}

func addYearPrecheckHandlers(p *Parser) {
	p.AddRegexHandler("year", re(`\b19\d{2}\s?-\s?20\d{2}\b`), TransformFirstInteger, HandlerOptions{Remove: false})
}

func addPreCleanupHandlers(p *Parser) {
	p.AddRegexHandler("title", reExact(`360.Degrees.of.Vision.The.Byakugan'?s.Blind.Spot`), TransformNone, HandlerOptions{Remove: true})
	p.AddRegexHandler("title", re(`\b100[ .-]*years?[ .-]*quest\b`), TransformNone, HandlerOptions{Remove: true})
	p.AddRegexHandler("title", re(`\[?(\+.)?Extras\]?`), TransformNone, HandlerOptions{Remove: true})
	p.AddRegexHandler("title", re(`(\+Movies)?\+Specials`), TransformNone, HandlerOptions{Remove: true})
	p.AddRegexHandler("group", reExact(`-?EDGE2020`), TransformValue("EDGE2020"), HandlerOptions{Remove: true})
	p.AddRegexHandler("title", reExact(`TV Money`), TransformNone, HandlerOptions{Remove: true})
}

func addTorrentHandlers(p *Parser) {
	p.AddRegexHandler("torrent", re(`\.torrent$`), TransformBoolean, HandlerOptions{Remove: true})
}

func addAdultHandlers(p *Parser) {
	p.AddRegexHandler("adult", reExact(`\b(XXX|xxx|Xxx)\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addSceneHandlers(p *Parser) {
	webResRe := reExact(`\b\d{3,4}p\b`)
	webTokenRe := reExact(`(?i)[_. ]WEB[_. ]`)
	webDlRe := reExact(`(?i)[_. ]WEB[_. ]DL\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Scene {
			return nil
		}
		if webResRe.MatchString(ctx.Title) && webTokenRe.MatchString(ctx.Title) && !webDlRe.MatchString(ctx.Title) {
			if ctx.Matched["scene"] == nil {
				ctx.Matched["scene"] = &MatchInfo{RawMatch: "WEB", MatchIndex: 0}
			}
			ctx.Result.Scene = true
			return &MatchResult{RawMatch: "WEB", MatchIndex: 0, Remove: false}
		}
		return nil
	})
	p.AddRegexHandler("scene", re(`\b(-CAKES|-GGEZ|-GGWP|-GLHF|-GOSSIP|-NAISU|-KOGI|-PECULATE|-SLOT|-EDITH|-ETHEL|-ELEANOR|-B2B|-SPAMnEGGS|-FTP|-DiRT|-SYNCOPY|-BAE|-SuccessfulCrab|-NHTFS|-SURCODE|-B0MBARDIERS)\b`), TransformBoolean, HandlerOptions{Remove: false})
}

func addExtrasHandlers(p *Parser) {
	p.AddRegexHandler("extras", re(`\bNCED\b`), TransformUniqConcat(TransformValue("NCED")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bNCOP\b`), TransformUniqConcat(TransformValue("NCOP")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bNC\b`), TransformUniqConcat(TransformValue("NC")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bOVA\b`), TransformUniqConcat(TransformValue("OVA")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bED(\d?v?\d?)\b`), TransformUniqConcat(TransformValue("ED")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bOPv?(\d+)?\b`), TransformUniqConcat(TransformValue("OP")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("extras", re(`\bDeleted.*Scenes?\b`), TransformUniqConcat(TransformValue("Deleted Scene")), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	// Featurettes/Sample/Trailers with year-sensitive logic (matches Python lookbehinds)
	yearRe := reExact(`(?i)\b(?:19\d{2}|20\d{2})\b`)
	addYearBoundExtra := func(tokenRe *regexp.Regexp, value string, blockAfter func(after string) bool) {
		p.AddHandler(func(ctx *ParseContext) *MatchResult {
			loc := tokenRe.FindStringIndex(ctx.Title)
			if loc == nil {
				return nil
			}
			before := ctx.Title[:loc[0]]
			after := ctx.Title[loc[1]:]
			yearBefore := yearRe.MatchString(before)
			yearAfter := yearRe.MatchString(after)
			if !yearBefore {
				if yearAfter {
					return nil
				}
				if blockAfter != nil && blockAfter(after) {
					return nil
				}
			}
			raw := ctx.Title[loc[0]:loc[1]]
			ctx.Result.Extras = appendUniqString(ctx.Result.Extras, value)
			if ctx.Matched["extras"] == nil {
				ctx.Matched["extras"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
			}
			skipFromTitle := true
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: false, SkipFromTitle: skipFromTitle}
		})
	}
	addYearBoundExtra(reExact(`(?i)\bFeaturettes?\b`), "Featurette", nil)
	addYearBoundExtra(reExact(`(?i)\bSample\b`), "Sample", nil)
	addYearBoundExtra(reExact(`(?i)\bTrailers?\b`), "Trailer", func(after string) bool {
		lower := strings.ToLower(after)
		return strings.Contains(lower, " park") || strings.Contains(lower, ".park") ||
			strings.Contains(lower, " and") || strings.Contains(lower, ".and")
	})
}

func addPPVHandlers(p *Parser) {
	p.AddRegexHandler("ppv", re(`\bPPV\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true, Remove: true})
	p.AddRegexHandler("ppv", re(`\b\W?Fight.?Nights?\W?\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true, Remove: false})
}

func addSiteHandlersEarly(p *Parser) {
	p.AddRegexHandler("site", re(`^(www?[., ][\w-]+[. ][\w-]+(?:[. ][\w-]+)?)\s+-\s*`), TransformNone, HandlerOptions{SkipFromTitle: true, Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("site", re(`^((?:www?[\.,])?[\w-]+\.[\w-]+(?:\.[\w-]+)*?)\s+-\s*`), TransformNone, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("site", re(`\bwww.+rodeo\b`), TransformLowercase, HandlerOptions{Remove: true})
}

func addResolutionHandlers(p *Parser) {
	// Explicit resolutions with dimensions
	p.AddRegexHandler("resolution", re(`\[?\]?3840x\d{4}[\])?]?`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\[?\]?1920x\d{3,4}[\])?]?`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\[?\]?1280x\d{3}[\])?]?`), TransformValue("720p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`\[?\]?(\d{3,4}x\d{3,4})[\])?]?p?`), TransformValue("$1p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(480|720|1080)0[pi]`), TransformValue("$1p"), HandlerOptions{Remove: true})

	// Standard resolutions
	p.AddRegexHandler("resolution", re(`(?:QHD|QuadHD|WQHD|2560(\d+)?x(\d+)?1440p?)`), TransformValue("1440p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:Full HD|FHD|1920(\d+)?x(\d+)?1080p?)`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)(2160p?|4k)`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)1080p?`), TransformValue("1080p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)720p?`), TransformValue("720p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(?:BD|HD|M)480p?`), TransformValue("480p"), HandlerOptions{Remove: true})
	resTokenRe := reExact(`(?i)\b(?:4k|2160p|1080p|720p|480p)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "resolution") {
			return nil
		}
		matches := resTokenRe.FindAllStringIndex(ctx.Title, -1)
		if len(matches) == 0 {
			return nil
		}
		last := matches[len(matches)-1]
		raw := ctx.Title[last[0]:last[1]]
		val := TransformResolution(raw, ctx.Result, "resolution")
		if val == nil {
			return nil
		}
		setField(ctx.Result, "resolution", val)
		if ctx.Matched["resolution"] == nil {
			ctx.Matched["resolution"] = &MatchInfo{RawMatch: raw, MatchIndex: last[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: last[0], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("resolution", re(`\b4k|21600?[pi]\b`), TransformValue("2160p"), HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(\d{3,4}[pi])`), TransformLowercase, HandlerOptions{Remove: true})
	p.AddRegexHandler("resolution", re(`(240|360|480|576|720|1080|2160|3840)[pi]`), TransformLowercase, HandlerOptions{Remove: true})
}

func addYearHandlers(p *Parser) {
	year20Re := reExact(`\b(20[0-9]{2}|2100)\b`)
	yearAnyRe := reExact(`\d{4}\b`)
	startYearRe := reExact(`^[([]?((?:19\d|20[012])\d)`)

	// 20xx year only if no later year exists
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "year") {
			return nil
		}
		loc := year20Re.FindStringSubmatchIndex(ctx.Title)
		if loc == nil || len(loc) < 4 {
			return nil
		}
		if loc[1] < len(ctx.Title) {
			if yearAnyRe.FindStringIndex(ctx.Title[loc[1]:]) != nil {
				return nil
			}
		}
		raw := ctx.Title[loc[2]:loc[3]]
		val := TransformInteger(raw, ctx.Result, "year")
		if val == nil {
			return nil
		}
		ctx.Result.Year = val.(int)
		if ctx.Matched["year"] == nil {
			ctx.Matched["year"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[2]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[2], Remove: true}
	})

	// Mid-string years (avoid S/E prefixes, digits, Cap., kbps)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "year") {
			return nil
		}
		reYear := reExact(`(?:19\d|20[012])\d`)
		title := ctx.Title
		matches := reYear.FindAllStringIndex(title, -1)
		if len(matches) == 0 {
			return nil
		}
		capRe := re(`cap[. ]?$`)
		for _, m := range matches {
			start, end := m[0], m[1]
			if start == 0 {
				continue
			}
			prev := title[start-1]
			if prev == 'S' || prev == 's' || prev == 'E' || prev == 'e' || (prev >= '0' && prev <= '9') {
				continue
			}
			if start >= 3 {
				if capRe.MatchString(title[:start]) {
					continue
				}
			}
			if end < len(title) {
				next := title[end:]
				if len(next) > 0 && next[0] >= '0' && next[0] <= '9' {
					continue
				}
				if strings.HasPrefix(strings.ToLower(next), "kbps") {
					continue
				}
			}

			raw := title[start:end]
			val := TransformInteger(raw, ctx.Result, "year")
			if val == nil {
				return nil
			}
			ctx.Result.Year = val.(int)
			if ctx.Matched["year"] == nil {
				ctx.Matched["year"] = &MatchInfo{RawMatch: raw, MatchIndex: start}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: start, Remove: true}
		}
		return nil
	})

	// Start-of-string years unless title starts with 4 word chars
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "year") {
			return nil
		}
		title := ctx.Title
		if title == "" || startsWithFourWordChars(title) {
			return nil
		}
		match := startYearRe.FindStringSubmatchIndex(title)
		if match == nil || len(match) < 4 {
			return nil
		}
		yearStart, yearEnd := match[2], match[3]
		if yearEnd < len(title) {
			next := title[yearEnd:]
			if len(next) > 0 && next[0] >= '0' && next[0] <= '9' {
				return nil
			}
			if strings.HasPrefix(strings.ToLower(next), "kbps") {
				return nil
			}
		}
		raw := title[match[0]:match[1]]
		yearRaw := title[yearStart:yearEnd]
		val := TransformInteger(yearRaw, ctx.Result, "year")
		if val == nil {
			return nil
		}
		ctx.Result.Year = val.(int)
		if ctx.Matched["year"] == nil {
			ctx.Matched["year"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
}

func addContainerHandlers(p *Parser) {
	p.AddRegexHandler("container", re(`\.?[\[(]?\b(MKV|AVI|MP4|WMV|MPG|MPEG)\b[\])]?`), TransformLowercase, HandlerOptions{Remove: false})
}

func addEpisodeCodeHandlers(p *Parser) {
	p.AddRegexHandler("episode_code", re(`[\[\(]([A-Fa-f0-9]{8})[\]\)]`), TransformUppercase, HandlerOptions{Remove: true})
	p.AddRegexHandler("episode_code", re(`[\[\(]([0-9]{8})[\]\)]`), TransformUppercase, HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
}

func addTrashHandlers(p *Parser) {
	camRe := reExact(`(?i)\b(?:H[DQ][ .-]*)?CAM(?:H[DQ])?(?:[ .-]*Rip|Rp)?\b`)
	camSkipRe := reExact(`^.?[SE(]\d+`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "trash") {
			return nil
		}
		loc := camRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		after := ctx.Title[loc[1]:]
		if camSkipRe.MatchString(after) {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "trash", true)
		if ctx.Matched["trash"] == nil {
			ctx.Matched["trash"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: false}
	})
	p.AddRegexHandler("trash", re(`\b(?:H[DQ][ .-]*)?S[ \.\-]print\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\b(?:HD[ .-]*)?T(?:ELE)?(C|S)(?:INE|YNC)?(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bPre.?DVD(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\b(?:DVD?|BD|BR|HD)?[ .-]*Scr(?:eener)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bDVB[ .-]*(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bSAT[ .-]*Rips?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bLeaked\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("trash", re(`threesixtyp`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bR5|R6\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bDeleted.*Scenes?\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("trash", re(`\bHQ.?(Clean)?.?(Aud(io)?)?\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addDateHandlers(p *Parser) {
	addDateWithSep := func(pattern *regexp.Regexp, layouts ...string) {
		p.AddHandler(func(ctx *ParseContext) *MatchResult {
			if hasField(ctx.Result, "date") {
				return nil
			}
			match := pattern.FindStringSubmatchIndex(ctx.Title)
			if match == nil || len(match) < 8 {
				return nil
			}
			sep1 := ctx.Title[match[4]:match[5]]
			sep2 := ctx.Title[match[6]:match[7]]
			if sep1 != sep2 {
				return nil
			}

			fullMatch := ctx.Title[match[0]:match[1]]
			cleanMatch := ctx.Title[match[2]:match[3]]
			val := TransformDate(layouts...)(cleanMatch, ctx.Result, "date")
			if val == nil {
				return nil
			}
			setField(ctx.Result, "date", val)
			if ctx.Matched["date"] == nil {
				ctx.Matched["date"] = &MatchInfo{RawMatch: fullMatch, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], fullMatch) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: fullMatch, MatchIndex: match[0], Remove: true, SkipFromTitle: skipFromTitle}
		})
	}

	addDateWithSep(reExact(`(?:\W|^)([[(]?(?:19[6-9]|20[012])[0-9]([. \-/\\])(?:0[1-9]|1[012])([. \-/\\])(?:0[1-9]|[12][0-9]|3[01])[])]?)(?:\W|$)`), "2006 01 02")
	addDateWithSep(reExact(`(?:\W|^)(\[?\]?(?:0[1-9]|[12][0-9]|3[01])([. \-/\\])(?:0[1-9]|1[012])([. \-/\\])(?:19[6-9]|20[01])[0-9][\])]?)(?:\W|$)`), "02 01 2006")
	addDateWithSep(reExact(`(?:\W)(\[?\]?(?:0[1-9]|1[012])([. \-/\\])(?:0[1-9]|[12][0-9]|3[01])([. \-/\\])(?:[0][1-9]|[0126789][0-9])[\])]?)(?:\W|$)`), "01 02 06")
	addDateWithSep(reExact(`(?:\W)(\[?\]?(?:[0][1-9]|[12][0-9]|3[0-9])([. \-/\\])(?:0[1-9]|1[012])([. \-/\\])(?:0[1-9]|[12][0-9])[\])]?)(?:\W|$)`), "06 01 02")
	addDateWithSep(reExact(`(?:\W)(\[?\]?(?:0[1-9]|[12][0-9]|3[01])([. \-/\\])(?:0[1-9]|1[012])([. \-/\\])(?:[0][1-9]|[0126789][0-9])[\])]?)(?:\W|$)`), "02 01 06")
	addDateWithSep(re(`(?:\W|^)([([]?(?:0?[1-9]|[12][0-9]|3[01])[. ]?(?:st|nd|rd|th)?([. \-/\\])(?:feb(?:ruary)?|jan(?:uary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)([. \-/\\])(?:19[7-9]|20[012])[0-9][)\]]?)(?:\W|$)`), "02 Jan 2006", "02 January 2006", "2 Jan 2006", "2 January 2006")
	addDateWithSep(re(`(?:\W|^)(\[?\]?(?:0?[1-9]|[12][0-9]|3[01])[. ]?(?:st|nd|rd|th)?([. \-\/\\])(?:feb(?:ruary)?|jan(?:uary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sept?(?:ember)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)([. \-\/\\])(?:0[1-9]|[0126789][0-9])[\])]?)(?:\W|$)`), "02 Jan 06", "2 Jan 06")
	p.AddRegexHandler("date", re(`(?:\W|^)(\[?\]?20[012][0-9](?:0[1-9]|1[012])(?:0[1-9]|[12][0-9]|3[01])[\])]?)(?:\W|$)`), TransformDate("20060102"), HandlerOptions{Remove: true})
}

func addCompletePreHandlers(p *Parser) {
	p.AddRegexHandler("complete", re(`\b((?:19\d|20[012])\d[ .]?-[ .]?(?:19\d|20[012])\d)\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`[([][ .]?((?:19\d|20[012])\d[ .]?-[ .]?\d{2})[ .]?[)\]]`), TransformBoolean, HandlerOptions{Remove: true})
}

func addBitrateHandlers(p *Parser) {
	p.AddRegexHandler("bitrate", re(`\b\d+[kmg]bps\b`), TransformLowercase, HandlerOptions{Remove: true})
}

func addQualityHandlers(p *Parser) {
	p.AddRegexHandler("quality", re(`\b(?:HD[ .-]*)?T(?:ELE)?S(?:YNC)?(?:Rip)?\b`), TransformValue("TeleSync"), HandlerOptions{Remove: true})
p.AddRegexHandler("quality", reExact(`\b(?:HD[ .-]*)?T(?:ELE)?C(?:INE)?(?:Rip)?\b`), TransformValue("TeleCine"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:DVD?|BD|BR|HD)?[ .-]*Scr(?:eener)?\b`), TransformValue("SCR"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bP(?:RE)?-?(HD|DVD)(?:Rip)?\b`), TransformValue("SCR"), HandlerOptions{Remove: true})
	blurayRe := reExact(`(?i)\bBlu[ .-]*Ray\b`)
	remuxRe := reExact(`(?i)\bremux\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "quality") {
			return nil
		}
		if !blurayRe.MatchString(ctx.Title) || !remuxRe.MatchString(ctx.Title) {
			return nil
		}
		loc := blurayRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "quality", "BluRay REMUX")
		if ctx.Matched["quality"] == nil {
			ctx.Matched["quality"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("quality", re(`(?:BD|BR|UHD)[- ]?remux`), TransformValue("BluRay REMUX"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bremux\b`), TransformValue("REMUX"), HandlerOptions{Remove: true})
	blurayRipRe := reExact(`(?i)\bBlu[ .-]*Ray\b[ .-]*Rip\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "quality") {
			return nil
		}
		loc := blurayRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		if blurayRipRe.MatchString(ctx.Title) {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "quality", "BluRay")
		if ctx.Matched["quality"] == nil {
			ctx.Matched["quality"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("quality", re(`\bUHD[ .-]*Rip\b`), TransformValue("UHDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD[ .-]*Rip\b`), TransformValue("HDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bMicro[ .-]*HD\b`), TransformValue("HDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:BR|Blu[ .-]*Ray)[ .-]*Rip\b`), TransformValue("BRRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bBD[ .-]*Rip\b|\bBDR\b|\bBD-RM\b|[[(]BD[\]) .,-]`), TransformValue("BDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:HD[ .-]*)?DVD[ .-]*Rip\b`), TransformValue("DVDRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bVHS[ .-]*Rip?\b`), TransformValue("VHSRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bDVD(?:R\d?|.*Mux)?\b`), TransformValue("DVD"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bVHS\b`), TransformValue("VHS"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bPPVRip\b`), TransformValue("PPVRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD.?TV.?Rip\b`), TransformValue("HDTVRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bDVB[ .-]*(?:Rip)?\b`), TransformValue("HDTV"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bSAT[ .-]*Rips?\b`), TransformValue("SATRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bTVRips?\b`), TransformValue("TVRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bR5\b`), TransformValue("R5"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\b(?:DL|WEB|BD|BR)MUX\b`), TransformValue("WEBMux"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bWEB[ .-]*Rip\b`), TransformValue("WEBRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bWEB[ .-]?DL[ .-]?Rip\b`), TransformValue("WEB-DLRip"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bWEB[ .-]*(DL|.BDrip|.DLRIP)\b`), TransformValue("WEB-DL"), HandlerOptions{Remove: true})
	webTokenRe := reExact(`(?i)\bWEB\b`)
	webDigitSuffixRe := reExact(`^[ \.\-\(\],]+\d`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "quality") {
			return nil
		}
		loc := webTokenRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		suffix := ctx.Title[loc[1]:]
		hasWordTwoBack := loc[0] >= 2 && isWordChar(ctx.Title[loc[0]-2])
		if webDigitSuffixRe.MatchString(suffix) && hasWordTwoBack {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "quality", "WEB")
		if ctx.Matched["quality"] == nil {
			ctx.Matched["quality"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: true, SkipFromTitle: true}
	})
	camRe := reExact(`(?i)\b(?:H[DQ][ .-]*)?CAM(?:H[DQ])?(?:[ .-]*Rip|Rp)?\b`)
	camSkipRe := reExact(`^.?[SE(]\d+`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "quality") {
			return nil
		}
		loc := camRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		after := ctx.Title[loc[1]:]
		if camSkipRe.MatchString(after) {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "quality", "CAM")
		if ctx.Matched["quality"] == nil {
			ctx.Matched["quality"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: true, SkipFromTitle: true}
	})
	p.AddRegexHandler("quality", re(`\b(?:H[DQ][ .-]*)?S[ \.\-]print`), TransformValue("CAM"), HandlerOptions{Remove: true, SkipFromTitle: true})
	p.AddRegexHandler("quality", re(`\bPDTV\b`), TransformValue("PDTV"), HandlerOptions{Remove: true})
	p.AddRegexHandler("quality", re(`\bHD(.?TV)?\b`), TransformValue("HDTV"), HandlerOptions{Remove: true})
}

func addCodecHandlers(p *Parser) {
	p.AddRegexHandler("codec", re(`\b[hx][\. \-]?264\b`), TransformValue("avc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\b[hx][\. \-]?265\b`), TransformValue("hevc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\b\W264\W\b`), TransformValue("avc"), HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true, SkipFromTitle: true})
	p.AddRegexHandler("codec", re(`\b\W265\W\b`), TransformValue("hevc"), HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true, SkipFromTitle: true})
	p.AddRegexHandler("codec", re(`\bHEVC10(bit)?\b|\b[xh][\. \-]?265\b`), TransformValue("hevc"), HandlerOptions{Remove: true})
	p.AddRegexHandler("codec", re(`\bhevc(?:\s?10)?\b`), TransformValue("hevc"), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bdivx|xvid\b`), TransformValue("xvid"), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bavc\b`), TransformValue("avc"), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\bav1\b`), TransformValue("av1"), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("codec", re(`\b(?:mpe?g\d*)\b`), TransformValue("mpeg"), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Codec != "" {
			ctx.Result.Codec = regexp.MustCompile(`[ .-]`).ReplaceAllString(ctx.Result.Codec, "")
		}
		return nil
	})
}

func addChannelHandlers(p *Parser) {
	p.AddRegexHandler("channels", re(`5[\.\s]1(?:ch|-S\d+)?\b`), TransformUniqConcat(TransformValue("5.1")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\b(?:x[2-4]|5[\W]1(?:x[2-4])?)\b`), TransformUniqConcat(TransformValue("5.1")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\b7[\.\- ]1(.?ch(annel)?)?\b`), TransformUniqConcat(TransformValue("7.1")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\+?2[\.\s]0(?:x[2-4])?\b`), TransformUniqConcat(TransformValue("2.0")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\b2\.0\b`), TransformUniqConcat(TransformValue("2.0")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\b(?:24-bit\s)?stereo\b`), TransformUniqConcat(TransformValue("stereo")), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("channels", re(`\bmono\b`), TransformUniqConcat(TransformValue("mono")), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addAudioHandlers(p *Parser) {
	dtsLosslessRe := reExact(`(?i)\b(DTS.?HD.?Ma(ster)?|DTS.?X)\b`)
	dtsLossyRe := reExact(`(?i)\bDTS(?:.?HD.?HR|HD)?\b`)
	dtsHrRe := reExact(`(?i)HR`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := dtsLosslessRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		// Skip if HR appears after the match (mirrors negative lookahead in Python)
		if dtsHrRe.MatchString(ctx.Title[match[0]:]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Audio = appendUniqString(ctx.Result.Audio, "DTS Lossless")
		if ctx.Matched["audio"] == nil {
			ctx.Matched["audio"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := dtsLossyRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		// Avoid classifying DTS-HD MA / DTS-X as lossy
		if dtsLosslessRe.MatchString(ctx.Title[match[0]:match[1]]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Audio = appendUniqString(ctx.Result.Audio, "DTS Lossy")
		if ctx.Matched["audio"] == nil {
			ctx.Matched["audio"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddRegexHandler("audio", re(`\b(Dolby.?)?Atmos\b`), TransformUniqConcat(TransformValue("Atmos")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\b(True[ .-]?HD|\.True\.)\b`), TransformUniqConcat(TransformValue("TrueHD")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, SkipFromTitle: true})
	p.AddRegexHandler("audio", reExact(`\bTRUE\b`), TransformUniqConcat(TransformValue("TrueHD")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, SkipFromTitle: true})
	p.AddRegexHandler("audio", re(`\bFLAC(?:\d\.\d)?(?:x\d+)?\b`), TransformUniqConcat(TransformValue("FLAC")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", reExact(`DD2?[\+p]|DD Plus|Dolby Digital Plus|DDP(5[ \.\_]1)?|E-?AC-?3(?:-S\d+)?`), TransformUniqConcat(TransformValue("Dolby Digital Plus")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bddp(5.1)?`), TransformUniqConcat(TransformValue("Dolby Digital Plus")), HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
	p.AddRegexHandler("audio", re(`\b(DD|Dolby.?Digital|DolbyD|AC-?3(x2)?(?:-S\d+)?)\b`), TransformUniqConcat(TransformValue("Dolby Digital")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bQ?Q?AAC(x?2)?\b`), TransformUniqConcat(TransformValue("AAC")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("audio", re(`\bL?PCM\b`), TransformUniqConcat(TransformValue("PCM")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	opusRe := reExact(`(?i)\bOPUS(\b|\d)`)
	opusResRe := reExact(`(?i)[ ._-]\d{3,4}p`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := opusRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if opusResRe.MatchString(ctx.Title[match[1]:]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Audio = appendUniqString(ctx.Result.Audio, "OPUS")
		if ctx.Matched["audio"] == nil {
			ctx.Matched["audio"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddRegexHandler("audio", re(`\b(H[DQ])?.?(Clean.?Aud(io)?)\b`), TransformUniqConcat(TransformValue("HQ Clean Audio")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addHDRHandlers(p *Parser) {
	p.AddRegexHandler("hdr", re(`\bDV\b|dolby.?vision|\bDoVi\b`), TransformUniqConcat(TransformValue("DV")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`HDR10(?:\+|[-\.\s]?plus)`), TransformUniqConcat(TransformValue("HDR10+")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`\bHDR(?:10)?\b`), TransformUniqConcat(TransformValue("HDR")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("hdr", re(`\bSDR\b`), TransformUniqConcat(TransformValue("SDR")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addBitDepthHandlers(p *Parser) {
	p.AddRegexHandler("bit_depth", re(`\bhevc\s?10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})
	p.AddRegexHandler("bit_depth", re(`(8|10|12)[-\.]?bit\b`), TransformValue("$1bit"), HandlerOptions{Remove: true})
	p.AddRegexHandler("bit_depth", re(`\bhdr10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})
	p.AddRegexHandler("bit_depth", re(`\bhi10\b`), TransformValue("10bit"), HandlerOptions{Remove: false})

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.BitDepth != "" {
			ctx.Result.BitDepth = strings.ReplaceAll(ctx.Result.BitDepth, " ", "")
			ctx.Result.BitDepth = strings.ReplaceAll(ctx.Result.BitDepth, "-", "")
		}
		return nil
	})
}

func addEditionHandlers(p *Parser) {
	p.AddRegexHandler("edition", re(`\b\d{2,3}(th)?[\.\s\-\+_\/(),]Anniversary[\.\s\-\+_\/(),](Edition|Ed)?\b`), TransformValue("Anniversary Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bUltimate[\.\s\-\+_\/(),]Edition\b`), TransformValue("Ultimate Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bExtended[\.\s\-\+_\/(),]Director(')?s\b`), TransformValue("Directors Cut"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\b(custom.?)?Extended\b`), TransformValue("Extended Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bDirector(')?s.?Cut\b`), TransformValue("Directors Cut"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bCollector(')?s\b`), TransformValue("Collectors Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bTheatrical\b`), TransformValue("Theatrical"), HandlerOptions{Remove: true})
	uncutRe := reExact(`(?i)\buncut\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "edition") {
			return nil
		}
		loc := uncutRe.FindStringIndex(ctx.Title)
		if loc == nil {
			return nil
		}
		after := ctx.Title[loc[1]:]
		if len(after) >= 5 && strings.HasPrefix(strings.ToLower(after[1:]), "gems") {
			return nil
		}
		raw := ctx.Title[loc[0]:loc[1]]
		setField(ctx.Result, "edition", "Uncut")
		if ctx.Matched["edition"] == nil {
			ctx.Matched["edition"] = &MatchInfo{RawMatch: raw, MatchIndex: loc[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: loc[0], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("edition", re(`\bIMAX\b`), TransformValue("IMAX"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\b\.Diamond\.\b`), TransformValue("Diamond Edition"), HandlerOptions{Remove: true})
	p.AddRegexHandler("edition", re(`\bRemaster(?:ed)?\b`), TransformValue("Remastered"), HandlerOptions{Remove: true, SkipIfAlreadyFound: true})
}

func addUpscaledHandlers(p *Parser) {
	p.AddRegexHandler("upscaled", re(`\b(?:AI.?)?(Upscal(ed?|ing)|Enhanced?)\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("upscaled", re(`\b(?:iris2|regrade|ups(uhd|fhd|hd|4k))\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("upscaled", re(`\b\.AI\.\b`), TransformBoolean, HandlerOptions{Remove: false})
}

func addConvertHandlers(p *Parser) {
	p.AddRegexHandler("convert", re(`\bCONVERT\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addHardcodedHandlers(p *Parser) {
p.AddRegexHandler("hardcoded", reExact(`\b(HC|HARDCODED)\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addProperHandlers(p *Parser) {
	p.AddRegexHandler("proper", re(`\b(?:REAL.)?PROPER\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addRepackHandlers(p *Parser) {
	p.AddRegexHandler("repack", re(`\bREPACK|RERIP\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addRetailHandlers(p *Parser) {
	p.AddRegexHandler("retail", re(`\bRetail\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addRemasteredHandlers(p *Parser) {
	p.AddRegexHandler("remastered", re(`\bRemaster(?:ed)?\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addDocumentaryHandlers(p *Parser) {
	p.AddRegexHandler("documentary", re(`\bDOCU(?:menta?ry)?\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true})
}

func addUnratedHandlers(p *Parser) {
	p.AddRegexHandler("unrated", re(`\bunrated\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addUncensoredHandlers(p *Parser) {
	p.AddRegexHandler("uncensored", re(`\buncensored\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addCommentaryHandlers(p *Parser) {
	p.AddRegexHandler("commentary", re(`\bcommentary\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addRegionHandlers(p *Parser) {
p.AddRegexHandler("region", reExact(`R\dJ?\b`), TransformUppercase, HandlerOptions{Remove: true})
	p.AddRegexHandler("region", re(`\b(PAL|NTSC|SECAM)\b`), TransformUppercase, HandlerOptions{Remove: true})
}

func addSeasonHandlers(p *Parser) {
	p.AddRegexHandler("seasons", re(`(?:complete\W|seasons?\W|\W|^)((?:s\d{1,2}[., +/\\&-]+)+s\d{1,2}\b)`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:complete\W|seasons?\W|\W|^)[([]?(s\d{2,}-\d{2,}\b)[)\]]?`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:complete\W|seasons?\W|\W|^)[([]?(s[1-9]-[2-9])[)\]]?`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`\d+ª(?:.+)?(?:a.?)?\d+ª(?:(?:.+)?(?:temporadas?))`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:(?:\bthe\W)?\bcomplete\W)?(?:seasons?|[Сс]езони?|temporadas?)[. ]?[-:]?[. ]?[([]?((?:\d{1,2}[., /\\&]+)+\d{1,2}\b)[)\]]?`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:(?:\bthe\W)?\bcomplete\W)?(?:seasons?|[Сс]езони?|temporadas?)[. ]?[-:]?[. ]?[([]?((?:\d{1,2}[.-]+)+[1-9]\d?\b)[)\]]?`), TransformRange, HandlerOptions{Remove: true})
	seasonRangeRe := re(`(?:(?:\bthe\W)?\bcomplete\W)?season[. ]?[([]?((?:\d{1,2}[. -]+)+[1-9]\d?\b)[)\]]?`)
	seasonRangeHandler := createHandlerFromRegexp("seasons", seasonRangeRe, TransformRange, HandlerOptions{Remove: true})
	seasonRangeExtRe := reExact(`\.\w{2,4}$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if seasonRangeExtRe.MatchString(ctx.Title) {
			return nil
		}
		return seasonRangeHandler(ctx)
	})
	p.AddRegexHandler("seasons", re(`(?:(?:\bthe\W)?\bcomplete\W)?\bseasons?\b[. -]?(\d{1,2}[. -]?(?:to|thru|and|\+|:)[. -]?\d{1,2})\b`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:(?:\bthe\W)?\bcomplete\W)?(?:saison|seizoen|season|series|temp(?:orada)?):?[. ]?(\d{1,2})\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`(\d{1,2})(?:-?й)?[. _]?(?:[Сс]езон|sez(?:on)?)(?:\W?\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	seasonRusRe := reExact(`(?i)[Сс]езон:?[. _]?№?(\d{1,2})`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "seasons") {
			return nil
		}
		match := seasonRusRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 4 {
			return nil
		}
		if match[1] < len(ctx.Title) && isDigit(ctx.Title[match[1]]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		valStr := ctx.Title[match[2]:match[3]]
		num, err := strconv.Atoi(valStr)
		if err != nil {
			return nil
		}
		ctx.Result.Seasons = []int{num}
		if ctx.Matched["seasons"] == nil {
			ctx.Matched["seasons"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("seasons", re(`(?:\D|^)(\d{1,2})Â?[°ºªa]?[. ]*temporada`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`t(\d{1,3})(?:[ex]+|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:^|[^a-z])s(\d{1,3})(?:[\Wex]|\d{2}\b|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("seasons", re(`(?:(?:\bthe\W)?\bcomplete\W)?(?:\W|^)(\d{1,2})[. ]?(?:st|nd|rd|th)[. ]*season`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	seasonFromEpisodeRe := reExact(`(?i)S(\d{2})E\d+`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "seasons") {
			return nil
		}
		match := seasonFromEpisodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 4 {
			return nil
		}
		raw := ctx.Title[match[2]:match[3]]
		num, err := strconv.Atoi(raw)
		if err != nil {
			return nil
		}
		ctx.Result.Seasons = []int{num}
		if ctx.Matched["seasons"] == nil {
			ctx.Matched["seasons"] = &MatchInfo{RawMatch: raw, MatchIndex: match[2]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[2], Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("seasons", re(`(?:\D|^)(\d{1,2})[xх]\d{1,3}(?:\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`\bSn([1-9])(?:\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`[[(](\d{1,2})\.\d{1,3}[)\]]`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`-\s?(\d{1,2})\.\d{2,3}\s?-`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	seasonStartRangeRe := reExact(`(?:^|/)(\d{1,2})-\d{2}\b`)
	seasonStartRangeHandler := createHandlerFromRegexp("seasons", seasonStartRangeRe, TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := seasonStartRangeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		end := match[1]
		if end+1 < len(ctx.Title) && ctx.Title[end] == '-' && ctx.Title[end+1] >= '0' && ctx.Title[end+1] <= '9' {
			return nil
		}
		return seasonStartRangeHandler(ctx)
	})
	seasonExtRangeRe := reExact(`[^\w-](\d{1,2})-\d{2}`)
	seasonExtRangeHandler := createHandlerFromRegexp("seasons", seasonExtRangeRe, TransformArray(TransformInteger), HandlerOptions{Remove: false})
	seasonExtSuffixRe := reExact(`\.\w{2,4}$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := seasonExtRangeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if !seasonExtSuffixRe.MatchString(ctx.Title[match[1]:]) {
			return nil
		}
		return seasonExtRangeHandler(ctx)
	})
	seasonFileRe := reExact(`\b(\d{2})[ ._]\d{2}(?:.F)?\.\w{2,4}$`)
	seasonFileHandler := createHandlerFromRegexp("seasons", seasonFileRe, TransformArray(TransformInteger), HandlerOptions{Remove: false})
	seasonFileEpRe := re(`\bEp?(?:isode)? ?\d+\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := seasonFileRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if loc := seasonFileEpRe.FindStringIndex(ctx.Title); loc != nil && loc[0] < match[0] {
			return nil
		}
		return seasonFileHandler(ctx)
	})
	p.AddRegexHandler("seasons", re(`\bEp(?:isode)?\W+(\d{1,2})\.\d{1,3}\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`\bSeasons?\b.*\b(\d{1,2}-\d{1,2})\b`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("seasons", re(`(?:\W|^)(\d{1,2})(?:e|ep)\d{1,3}(?:\W|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("seasons", re(`\bs(\d{1,4})`), TransformArray(TransformInteger), HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
	p.AddRegexHandler("seasons", re(`ТВ-(\d{1,2})`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
}

func addSeasonPostProcessHandler(p *Parser) {
	seasonTokenRe := reExact(`(?i)\b(season|seasons|saison|seizoen|series|temp(?:orada)?|s\d{1,3}e\d{1,3}|s\d{1,3}|sn\d|\d{1,2}[xх]\d{1,3})\b`)
	tripleDateRe := reExact(`\b\d{1,2}-\d{1,2}-\d{1,2}\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if len(ctx.Result.Seasons) == 0 {
			return nil
		}
		if seasonTokenRe.MatchString(ctx.Title) {
			return nil
		}
		if tripleDateRe.MatchString(ctx.Title) || len(ctx.Result.Episodes) > 0 {
			ctx.Result.Seasons = nil
			delete(ctx.Matched, "seasons")
		}
		return nil
	})
}

func addEpisodeHandlers(p *Parser) {
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)e[ .]?[([]?(\d{1,3}(?:[ .-]*(?:[&+]|e){1,2}[ .]?\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)ep[ .]?[([]?(\d{1,3}(?:[ .-]*(?:[&+]|ep){1,2}[ .]?\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)\d+[xх][ .]?[([]?(\d{1,3}(?:[ .]?[xх][ .]?\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`Серии:\s+(\d+)\s+(?:of|из|iz)\s+\d+\b`), TransformRangeXOfY, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)(?:episodes?|[Сс]ерии:?)[ .]?[([]?(\d{1,3}(?:[ .+]*[&+][ .]?\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`[([]?(?:\D|^)(\d{1,3}[ .]?ao[ .]?\d{1,3})[)\]]?(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:[\W\d]|^)(?:e|eps?|episodes?|[Сс]ерии:?|\d+[xх])[ .]*[([]?(\d{1,3}(?:-\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:\W|^)(\d{1,3}(?:[ .]*~[ .]*\d{1,3})+)(?:\W|$)`), TransformRange, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`\bE\d{1,4}\s*à\s*E\d{1,4}\b`), TransformRange, HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
	p.AddRegexHandler("episodes", re(`[st]\d{1,2}[. ]?[xх-]?[. ]?(?:e|x|х|ep|-|\.)[. ]?(\d{1,4})(?:[abc]|v0?[1-4]|\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	p.AddRegexHandler("episodes", re(`\b[st]\d{2}(\d{2})\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	dashRangeRe := reExact(`-\s(\d{1,3}[ .]*-[ .]*\d{1,3})`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := dashRangeRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			end := match[1]
			if end < len(ctx.Title) {
				if ctx.Title[end] == '-' && end+1 < len(ctx.Title) && isDigit(ctx.Title[end+1]) {
					continue
				}
				if isWordChar(ctx.Title[end]) {
					continue
				}
			}
			raw := ctx.Title[match[0]:match[1]]
			clean := ctx.Title[match[2]:match[3]]
			transformed := TransformRange(clean, ctx.Result, "episodes")
			if transformed == nil {
				continue
			}
			setField(ctx.Result, "episodes", transformed)
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	p.AddRegexHandler("episodes", re(`s\d{1,2}\s?\((\d{1,3}[ .]*-[ .]*\d{1,3})\)`), TransformRange, HandlerOptions{Remove: false})
	episodeRangeStartRe := reExact(`(?:^|/)\d{1,2}-(\d{2})\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := episodeRangeStartRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if match[1] < len(ctx.Title) && ctx.Title[match[1]] == '-' && match[1]+1 < len(ctx.Title) && isDigit(ctx.Title[match[1]+1]) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			valStr := ctx.Title[match[2]:match[3]]
			num, err := strconv.Atoi(valStr)
			if err != nil {
				continue
			}
			ctx.Result.Episodes = []int{num}
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	episodeRangeExtRe := reExact(`\b\d{1,2}-(\d{2})\b`)
	episodeRangeExtSuffixRe := reExact(`^\.\w{2,4}$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := episodeRangeExtRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if match[0] >= 2 && ctx.Title[match[0]-1] == '-' && isDigit(ctx.Title[match[0]-2]) {
				continue
			}
			if !episodeRangeExtSuffixRe.MatchString(ctx.Title[match[1]:]) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			valStr := ctx.Title[match[2]:match[3]]
			num, err := strconv.Atoi(valStr)
			if err != nil {
				continue
			}
			ctx.Result.Episodes = []int{num}
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	bracketDashEpisodeRe := reExact(`[. ]+-[. ]+(\d{1,4})[. ]+`)
	bracketPrefixRe := reExact(`^\[[^\]]+\].+`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		if !bracketPrefixRe.MatchString(ctx.Title) {
			return nil
		}
		matches := bracketDashEpisodeRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if match[1] < len(ctx.Title) && isWordChar(ctx.Title[match[1]]) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			valStr := ctx.Title[match[2]:match[3]]
			num, err := strconv.Atoi(valStr)
			if err != nil {
				continue
			}
			ctx.Result.Episodes = []int{num}
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	seasonPrefixRe := reExact(`(?i)(?:seasons?|[Сс]езони?)\W*$`)
	rangeListRe := reExact(`(?:[ .([-]|^)(\d{1,3}(?:[ .]?[,&+~][ .]?\d{1,3})+)(?:[ .)\]-]|$)`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := rangeListRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if seasonPrefixRe.MatchString(ctx.Title[:match[0]]) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			clean := ctx.Title[match[2]:match[3]]
			transformed := TransformRange(clean, ctx.Result, "episodes")
			if transformed == nil {
				continue
			}
			setField(ctx.Result, "episodes", transformed)
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	rangeDashRe := reExact(`(?:[ .([-]|^)(\d{1,3}(?:-\d{1,3})+)(?:[ .)(\]]|-\D|$)`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := rangeDashRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if seasonPrefixRe.MatchString(ctx.Title[:match[0]]) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			clean := ctx.Title[match[2]:match[3]]
			transformed := TransformRange(clean, ctx.Result, "episodes")
			if transformed == nil {
				continue
			}
			setField(ctx.Result, "episodes", transformed)
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	p.AddRegexHandler("episodes", re(`\bEp(?:isode)?\W+\d{1,2}\.(\d{1,3})\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`Ep.\d+.-.\d+`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("episodes", re(`(?:\b[ée]p?(?:isode)?|[Ээ]пизод|[Сс]ер(?:ии|ия|\.)?|cap(?:itulo)?|epis[oó]dio)[. ]?[-:#№]?[. ]?(\d{1,4})(?:[abc]|v0?[1-4]|\W|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`\b(\d{1,3})(?:-?я)?[ ._-]*(?:ser(?:i?[iyj]a|\b)|[Сс]ер(?:ии|ия|\.)?)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:\D|^)\d{1,2}[. ]?[xх][. ]?(\d{1,3})(?:[abc]|v0?[1-4]|\D|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	episodeFromSeasonRe := reExact(`(?i)S\d{2}E(\d+)`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		match := episodeFromSeasonRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 4 {
			return nil
		}
		raw := ctx.Title[match[2]:match[3]]
		num, err := strconv.Atoi(raw)
		if err != nil {
			return nil
		}
		ctx.Result.Episodes = []int{num}
		if ctx.Matched["episodes"] == nil {
			ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[2]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[2], Remove: false, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("episodes", re(`[[(]\d{1,2}\.(\d{1,3})[)\]]`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`\b[Ss]\d{1,2}[ .](\d{1,2})\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`-\s?\d{1,2}\.(\d{2,3})\s?-`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:\[|\()(\d+)\s(?:of|из|iz)\s\d+(?:\]|\))`), TransformRangeXOfY, HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`(?:^|\D)(\d{1,3})[. ]?(?:of|из|iz)[. ]?\d{1,3}`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	p.AddRegexHandler("episodes", re(`\b\d{2}[ ._-](\d{2})(?:.F)?\.\w{2,4}$`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	bracketEpisodeRe := reExact(`\[([\.\-\s\W]\d{2,3}[\.\-\s\W])\]`)
	bracketExtSuffixRe := reExact(`^\.\w{2,4}$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := bracketEpisodeRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			if len(match) < 4 {
				continue
			}
			if match[0] == 0 {
				continue
			}
			if match[0]+1 < len(ctx.Title) {
				afterBracket := ctx.Title[match[0]+1:]
				if strings.HasPrefix(afterBracket, "720") || strings.HasPrefix(afterBracket, "1080") {
					continue
				}
			}
			suffix := ctx.Title[match[1]:]
			if suffix == "" || bracketExtSuffixRe.MatchString(suffix) {
				continue
			}
			raw := ctx.Title[match[0]:match[1]]
			clean := ctx.Title[match[2]:match[3]]
			transformed := TransformArray(TransformInteger)(clean, ctx.Result, "episodes")
			if transformed == nil {
				continue
			}
			setField(ctx.Result, "episodes", transformed)
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	p.AddRegexHandler("episodes", re(`(\d+).?\[([A-Z0-9]{8})]`), TransformArray(TransformInteger), HandlerOptions{Remove: false})
	codecEpisodeRe := reExact(`(?i)\b(?:264|265)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "episodes") {
			return nil
		}
		matches := codecEpisodeRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		for _, match := range matches {
			raw := ctx.Title[match[0]:match[1]]
			if strings.EqualFold(raw, "264") && match[0] > 0 {
				prev := ctx.Title[match[0]-1]
				if prev == 'x' || prev == 'X' || prev == 'h' || prev == 'H' {
					continue
				}
			}
			num, err := strconv.Atoi(raw)
			if err != nil {
				continue
			}
			ctx.Result.Episodes = []int{num}
			if ctx.Matched["episodes"] == nil {
				ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	dashEpisodeRe := reExact(`\s-\s(\d+)`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if len(ctx.Result.Episodes) > 0 {
			return nil
		}
		loc := dashEpisodeRe.FindStringSubmatchIndex(ctx.Title)
		if loc == nil || len(loc) < 4 {
			return nil
		}
		start, end := loc[2], loc[3]
		// Lookbehind: avoid "Movie - "
		prefix := strings.ToLower(ctx.Title[:start])
		if strings.HasSuffix(prefix, "movie - ") {
			return nil
		}
		// Lookahead: require whitespace then (- or ( or whitespace)
		after := ctx.Title[end:]
		if len(after) < 2 {
			return nil
		}
		if after[0] != ' ' && after[0] != '\t' && after[0] != '\n' && after[0] != '\r' {
			return nil
		}
		if after[1] != '-' && after[1] != '(' && after[1] != ' ' && after[1] != '\t' && after[1] != '\n' && after[1] != '\r' {
			return nil
		}
		raw := ctx.Title[start:end]
		num, err := strconv.Atoi(raw)
		if err != nil {
			return nil
		}
		ctx.Result.Episodes = []int{num}
		if ctx.Matched["episodes"] == nil {
			ctx.Matched["episodes"] = &MatchInfo{RawMatch: raw, MatchIndex: start}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], raw) {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: start, Remove: true, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("episodes", re(`(?:\W|^)(?:\d+)?(?:e|ep)(\d{1,3})(?:\W|$)`), TransformArray(TransformInteger), HandlerOptions{Remove: true})
	p.AddRegexHandler("episodes", re(`\d+.-.\d+TV`), TransformRange, HandlerOptions{Remove: true})
	p.AddRegexHandler("episodes", re(`E(\d+)\b`), TransformArray(TransformInteger), HandlerOptions{Remove: false, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
	p.AddRegexHandler("episodes", re(`\b\d{1,4}-\d{1,4}\b`), TransformRange, HandlerOptions{Remove: false, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})

	addEpisodeHeuristicHandler(p)
	addAnimeEpisodeHandler(p)
}

func addEpisodeHeuristicHandler(p *Parser) {
	beginningPattern := re(`(?:[ .]+-[ .]+|[([][ .]*)(\d{1,4})(?:a|b|v\d|\.\d)?(?:\W|$)`)
	middlePattern := re(`^(?:[\[\(-][ .]?)?(\d{1,4})(?:a|b|v\d)?(?:\W|$)`)
	numberPattern := regexp.MustCompile(`\d+`)

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if len(ctx.Result.Episodes) > 0 {
			return nil
		}

		title := ctx.Title
		if title == "" {
			return nil
		}

		startIndex := minMatchedIndex(ctx.Matched, "year", "seasons")
		if startIndex < 0 {
			startIndex = 0
		}
		if startIndex > len(title) {
			startIndex = 0
		}

		endIndex := minMatchedIndex(ctx.Matched, "resolution", "quality", "codec", "audio")
		if endIndex < 0 || endIndex > len(title) {
			endIndex = len(title)
		}
		if endIndex < startIndex {
			endIndex = len(title)
		}

		beginningTitle := title[:endIndex]
		middleTitle := title[startIndex:endIndex]

		var matchIndex int
		var matchText string
		var group string
		fromBeginning := false

		if match := beginningPattern.FindStringSubmatchIndex(beginningTitle); match != nil {
			matchIndex = match[0]
			matchText = beginningTitle[match[0]:match[1]]
			if len(match) >= 4 && match[2] >= 0 {
				group = beginningTitle[match[2]:match[3]]
			}
			fromBeginning = true
		} else if match := middlePattern.FindStringSubmatchIndex(middleTitle); match != nil {
			matchIndex = startIndex + match[0]
			matchText = middleTitle[match[0]:match[1]]
			if len(match) >= 4 && match[2] >= 0 {
				group = middleTitle[match[2]:match[3]]
			}
		} else {
			return nil
		}

		if group == "" {
			return nil
		}

		if group == "480" || group == "720" || group == "1080" {
			return nil
		}

		lowerTitle := strings.ToLower(title)
		prefix := lowerTitle[:matchIndex]
		if len(prefix) > 20 {
			prefix = prefix[len(prefix)-20:]
		}
		if strings.Contains(prefix, "movie") || strings.Contains(prefix, "film") {
			return nil
		}
		if matchIndex+len(matchText) < len(lowerTitle) {
			suffix := strings.TrimSpace(lowerTitle[matchIndex+len(matchText):])
			if strings.HasPrefix(suffix, "movie") || strings.HasPrefix(suffix, "film") {
				return nil
			}
			if fromBeginning && len(suffix) > 0 && suffix[0] >= '0' && suffix[0] <= '9' {
				return nil
			}
			if strings.HasPrefix(suffix, "fps") || strings.HasPrefix(suffix, "kbps") {
				return nil
			}
		}

		nums := numberPattern.FindAllString(group, -1)
		if len(nums) == 0 {
			return nil
		}

		episodes := make([]int, 0, len(nums))
		for _, n := range nums {
			if val, err := strconv.Atoi(n); err == nil {
				episodes = append(episodes, val)
			}
		}
		if len(episodes) == 0 {
			return nil
		}

		ctx.Result.Episodes = episodes
		if ctx.Matched["episodes"] == nil {
			ctx.Matched["episodes"] = &MatchInfo{
				RawMatch:   matchText,
				MatchIndex: matchIndex,
			}
		}

		return &MatchResult{
			RawMatch:      matchText,
			MatchIndex:    matchIndex,
			Remove:        false,
			SkipFromTitle: false,
		}
	})
}

func addAnimeEpisodeHandler(p *Parser) {
	animeSearch := reExact(`(?i)One.*Piece|Bleach|Naruto`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		title := ctx.Title
		if title == "" {
			return nil
		}
		if !animeSearch.MatchString(title) {
			return nil
		}
		if len(ctx.Result.Episodes) > 0 {
			return nil
		}
		re := regexp.MustCompile(`\b\d{1,4}\b`)
		match := re.FindStringIndex(title)
		if match == nil {
			return nil
		}
		val := title[match[0]:match[1]]
		num, err := strconv.Atoi(val)
		if err != nil {
			return nil
		}
		ctx.Result.Episodes = []int{num}
		return &MatchResult{RawMatch: val, MatchIndex: match[0], Remove: false}
	})
}

func addEpisodeRangeOverrideHandler(p *Parser) {
	rangeRe := reExact(`\b(\d{1,3})-(\d{1,3})\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := rangeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 6 {
			return nil
		}
		after := ctx.Title[match[1]:]
		if strings.HasPrefix(after, "-") {
			if len(after) > 1 && after[1] >= '0' && after[1] <= '9' {
				return nil
			}
		}
		startNum, err1 := strconv.Atoi(ctx.Title[match[2]:match[3]])
		endNum, err2 := strconv.Atoi(ctx.Title[match[4]:match[5]])
		if err1 != nil || err2 != nil || startNum >= endNum {
			return nil
		}
		if len(ctx.Result.Episodes) > 1 {
			return nil
		}
		if len(ctx.Result.Episodes) == 1 && ctx.Result.Episodes[0] != endNum {
			return nil
		}
		episodes := make([]int, 0, endNum-startNum+1)
		for i := startNum; i <= endNum; i++ {
			episodes = append(episodes, i)
		}
		ctx.Result.Episodes = episodes
		if ctx.Matched["episodes"] == nil {
			ctx.Matched["episodes"] = &MatchInfo{RawMatch: ctx.Title[match[0]:match[1]], MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: ctx.Title[match[0]:match[1]], MatchIndex: match[0], Remove: false}
	})
}

func minMatchedIndex(matched map[string]*MatchInfo, keys ...string) int {
	min := -1
	for _, key := range keys {
		info := matched[key]
		if info == nil {
			continue
		}
		if min == -1 || info.MatchIndex < min {
			min = info.MatchIndex
		}
	}
	return min
}

func addLanguageHandlers(p *Parser) {
	// English
	p.AddRegexHandler("languages", re(`\bengl?(?:sub[A-Z]*)?\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\beng?sub[A-Z]*\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bing(?:l[eéê]s)?\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\besub\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\benglish\W+(?:subs?|sdh|hi)\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\beng?\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\benglish?\b`), TransformUniqConcat(TransformValue("en")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Japanese
	p.AddRegexHandler("languages", re(`\b(?:JP|JAP|JPN)\b`), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(japanese|japon[eê]s)\b`), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Korean
	p.AddRegexHandler("languages", re(`\b(?:KOR|kor[ .-]?sub)\b`), TransformUniqConcat(TransformValue("ko")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(korean|coreano)\b`), TransformUniqConcat(TransformValue("ko")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Chinese
	p.AddRegexHandler("languages", re(`\b(?:traditional\W*chinese|chinese\W*traditional)(?:\Wchi)?\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, Remove: true})
	p.AddRegexHandler("languages", re(`\bzh-hant\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:mand[ae]rin|ch[sn])\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	chiRe := reExact(`(?i)\bCH(?:I|T)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := chiRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		prefix := strings.ToLower(ctx.Title[:match[0]])
		if strings.HasSuffix(prefix, "shang") || strings.HasSuffix(prefix, "shang-") {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "zh")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: true}
	})
	p.AddRegexHandler("languages", re(`\b(chinese|chin[eê]s)\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bzh-hans\b`), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// French
	p.AddRegexHandler("languages", re(`\bFR(?:a|e|anc[eê]s|VF[FQIB2]?)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b\[?(VF[FQRIB2]?\]?\b|(VOST)?FR2?)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact(`\b(TRUE|SUB).?FRENCH\b|\bFRENCH\b|\bFre?\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(VOST(?:FR?|A)?)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(VF[FQIB2]?|(TRUE|SUB).?FRENCH|(VOST)?FR2?)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})

	// Spanish / Latino
	p.AddRegexHandler("languages", re(`\bspanish\W?latin|american\W*(?:spa|esp?)`), TransformUniqConcat(TransformValue("la")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, Remove: true})
	p.AddRegexHandler("languages", re(`\b(?:\bla\b.+(?:cia\b))`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:audio.)?lat(?:in?|ino)?\b`), TransformUniqConcat(TransformValue("la")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:audio.)?(?:ESP?|spa|(en[ .]+)?espa[nñ]ola?|castellano)\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bes\.(?:ass|ssa|srt|sub|idx)$`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bspanish\W+subs?\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(spanish|espanhol)\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b[\.\s\[]?Sp[\.\s\]]?\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	listRe := reExact(`(?i)\b(?:[A-Z]{2}[ .,/-]+){2,}[A-Z]{2}\b`)
	codeRe := reExact(`(?i)\b[A-Z]{2}\b`)
	addLangFromList := func(code, lang string) {
		p.AddHandler(func(ctx *ParseContext) *MatchResult {
			matches := listRe.FindAllStringIndex(ctx.Title, -1)
			if len(matches) == 0 {
				return nil
			}
			for _, loc := range matches {
				segment := ctx.Title[loc[0]:loc[1]]
				codes := codeRe.FindAllString(segment, -1)
				for _, c := range codes {
					if strings.EqualFold(c, code) {
						ctx.Result.Languages = appendUniqString(ctx.Result.Languages, lang)
						if ctx.Matched["languages"] == nil {
							ctx.Matched["languages"] = &MatchInfo{RawMatch: c, MatchIndex: loc[0]}
						}
						return &MatchResult{RawMatch: c, MatchIndex: loc[0], Remove: false, SkipFromTitle: true}
					}
				}
			}
			return nil
		})
	}
	addLangFromList("ES", "es")

	// Portuguese
	p.AddRegexHandler("languages", re(`\b(?:p[rt]|en|port)[. (\\/-]*BR\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, Remove: true})
	p.AddRegexHandler("languages", re(`\bbr(?:a|azil|azilian)\W+(?:pt|por)\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false, Remove: true})
	p.AddRegexHandler("languages", re(`\b(?:leg(?:endado|endas?)?|dub(?:lado)?|portugu[eèê]se?)[. -]*BR\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bleg(?:endado|endas?)\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bportugu[eèê]s[ea]?\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bPT[. -]*(?:PT|ENG?|sub(?:s|titles?))\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bpt\.(?:ass|ssa|srt|sub|idx)$`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bPT\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bpor\b`), TransformUniqConcat(TransformValue("pt")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Italian
	p.AddRegexHandler("languages", re(`\b-?ITA\b`), TransformUniqConcat(TransformValue("it")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	itListRe := reExact(`\bIT\b`)
	itFollowRe := reExact(`^[ .,/-]+(?:[A-Za-z]{2}[ .,/-]+){2,}`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := itListRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		if !itFollowRe.MatchString(ctx.Title[match[1]:]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "it")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: true}
	})
	p.AddRegexHandler("languages", re(`\bit\.(?:ass|ssa|srt|sub|idx)$`), TransformUniqConcat(TransformValue("it")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bitaliano?\b`), TransformUniqConcat(TransformValue("it")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Greek
	p.AddRegexHandler("languages", re(`\bgreek[ .-]*(?:audio|lang(?:uage)?|subs?(?:titles?)?)?\b`), TransformUniqConcat(TransformValue("el")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// German
	p.AddRegexHandler("languages", re(`\b(?:GER|DEU)\b`), TransformUniqConcat(TransformValue("de")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bde\.(?:ass|ssa|srt|sub|idx)$`), TransformUniqConcat(TransformValue("de")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(german|alem[aã]o)\b`), TransformUniqConcat(TransformValue("de")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	addLangFromList("DE", "de")

	// Russian / Ukrainian
	p.AddRegexHandler("languages", re(`\bRUS?\b`), TransformUniqConcat(TransformValue("ru")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(russian|russo)\b`), TransformUniqConcat(TransformValue("ru")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bUKR\b`), TransformUniqConcat(TransformValue("uk")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bukrainian\b`), TransformUniqConcat(TransformValue("uk")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Hindi / Indian languages
	p.AddRegexHandler("languages", re(`\bhin(?:di)?\b`), TransformUniqConcat(TransformValue("hi")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	telRe := reExact(`(?i)\b(?:tel|telugu)\b`)
	telAvivRe := reExact(`(?i)^\W*aviv`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := telRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		lower := strings.ToLower(raw)
		if lower == "tel" {
			if isAfterWWWDomain(ctx.Title, match[0]) {
				return nil
			}
			if telAvivRe.MatchString(ctx.Title[match[1]:]) {
				return nil
			}
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "te")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddRegexHandler("languages", re(`\bt[aâ]m(?:il)?\b`), TransformUniqConcat(TransformValue("ta")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	shouldSkipIfFirst := func(ctx *ParseContext, matchIndex int) bool {
		earliest := true
		hasOther := false
		for key, info := range ctx.Matched {
			if key == "languages" || info == nil {
				continue
			}
			hasOther = true
			if matchIndex >= info.MatchIndex {
				earliest = false
				break
			}
		}
		return hasOther && earliest
	}
	malayCodeRe := reExact(`(?i)\bMAL(?:ay)?\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := malayCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if shouldSkipIfFirst(ctx, match[0]) {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "ml")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddRegexHandler("languages", re(`\bmalayalam\b`), TransformUniqConcat(TransformValue("ml")), HandlerOptions{Remove: true, SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	kanCodeRe := reExact(`(?i)\bKAN(?:nada)?\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := kanCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "kn")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: true}
	})
	p.AddRegexHandler("languages", re(`\bkannada\b`), TransformUniqConcat(TransformValue("kn")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	marCodeRe := reExact(`(?i)\bMAR(?:a(?:thi)?)?\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := marCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "mr")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bmarathi\b`), TransformUniqConcat(TransformValue("mr")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	gujCodeRe := reExact(`(?i)\bGUJ(?:arati)?\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := gujCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "gu")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bgujarati\b`), TransformUniqConcat(TransformValue("gu")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	punCodeRe := reExact(`(?i)\bPUN(?:jabi)?\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := punCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "pa")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bpunjabi\b`), TransformUniqConcat(TransformValue("pa")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	benRe := reExact(`(?i)\bBEN(?:gali)?\b|\bbengali\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := benRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		// Skip if this is the earliest match among other fields (skipIfFirst behavior).
		earliest := true
		hasOther := false
		for key, info := range ctx.Matched {
			if key == "languages" || info == nil {
				continue
			}
			hasOther = true
			if match[0] >= info.MatchIndex {
				earliest = false
				break
			}
		}
		if hasOther && earliest {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		lower := strings.ToLower(raw)
		if lower == "ben" {
			if isAfterWWWDomain(ctx.Title, match[0]) {
				return nil
			}
			after := strings.ToLower(ctx.Title[match[1]:])
			if strings.HasPrefix(after, ".the") || strings.HasPrefix(after, " the") ||
				strings.HasPrefix(after, ".and") || strings.HasPrefix(after, " and") ||
				strings.HasPrefix(after, ".of") || strings.HasPrefix(after, " of") {
				return nil
			}
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "bn")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})

	// Baltics / Eastern Europe
	ltRe := reExact(`(?i)\bLT\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := ltRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if hasSuffixIgnoreCase(ctx.Title[:match[0]], "yts.") {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "lt")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: true}
	})
	p.AddRegexHandler("languages", re(`\blithuanian\b`), TransformUniqConcat(TransformValue("lt")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\blatvian\b`), TransformUniqConcat(TransformValue("lv")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bestonian\b`), TransformUniqConcat(TransformValue("et")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	plCodeRe := reExact(`(?i)\bPL\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := plCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "pl")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bpol\b`), TransformUniqConcat(TransformValue("pl")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(polish|polon[eê]s|polaco)\b`), TransformUniqConcat(TransformValue("pl")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(PLDUB|PLSUB|DUBPL|DubbingPL|LekPL|LektorPL)\b`), TransformUniqConcat(TransformValue("pl")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bCZ[EH]?\b`), TransformUniqConcat(TransformValue("cs")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bczech\b`), TransformUniqConcat(TransformValue("cs")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bslo(?:vak|vakian|subs|[\]_)]?\.\w{2,4}$)\b`), TransformUniqConcat(TransformValue("sk")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bHU\b`), TransformUniqConcat(TransformValue("hu")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bHUN(?:garian)?\b`), TransformUniqConcat(TransformValue("hu")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bROM(?:anian)?\b`), TransformUniqConcat(TransformValue("ro")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	roCodeRe := reExact(`(?i)\bRO`)
	roSubTailRe := reExact(`(?i)^[ .,/-]*(?:[A-Z]{2}[ .,/-]+)*sub`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := roCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if !roSubTailRe.MatchString(ctx.Title[match[1]:]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "ro")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bbul(?:garian)?\b`), TransformUniqConcat(TransformValue("bg")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:srp|serbian)\b`), TransformUniqConcat(TransformValue("sr")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:HRV|croatian)\b`), TransformUniqConcat(TransformValue("hr")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	hrCodeRe := reExact(`(?i)\bHR`)
	hrSubTailRe := reExact(`(?i)^[ .,/-]*(?:[A-Z]{2}[ .,/-]+)*sub`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := hrCodeRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		if !hrSubTailRe.MatchString(ctx.Title[match[1]:]) {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "hr")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bslovenian\b`), TransformUniqConcat(TransformValue("sl")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Dutch / Scandinavian
	nlRe := reExact(`(?i)\b(?:NL|dut|holand[eê]s)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := nlRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		if strings.EqualFold(raw, "nl") && isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "nl")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bdutch\b`), TransformUniqConcat(TransformValue("nl")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bflemish\b`), TransformUniqConcat(TransformValue("nl")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:DK|danska|dansub|nordic)\b`), TransformUniqConcat(TransformValue("da")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(danish|dinamarqu[eê]s)\b`), TransformUniqConcat(TransformValue("da")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	danRe := reExact(`(?i)\bdan\b`)
	subExtRe := reExact(`(?i)\.(?:srt|vtt|ssa|ass|sub|idx)$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if !subExtRe.MatchString(ctx.Title) {
			return nil
		}
		match := danRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "da")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false, SkipFromTitle: true}
	})
	fiRe := reExact(`(?i)\b(?:FI|finsk|finsub|nordic)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := fiRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		lower := strings.ToLower(raw)
		if lower == "fi" {
			if isAfterWWWDomain(ctx.Title, match[0]) {
				return nil
			}
			if hasSuffixIgnoreCase(ctx.Title[:match[0]], "sci-") {
				return nil
			}
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "fi")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\bfinnish\b`), TransformUniqConcat(TransformValue("fi")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	seRe := reExact(`(?i)\b(?:SE|swe|swesubs?|sv(?:ensk)?|nordic)\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := seRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		raw := ctx.Title[match[0]:match[1]]
		lower := strings.ToLower(raw)
		if lower == "se" && isAfterWWWDomain(ctx.Title, match[0]) {
			return nil
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "sv")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: match[0], Remove: false}
	})
	p.AddRegexHandler("languages", re(`\b(swedish|sueco)\b`), TransformUniqConcat(TransformValue("sv")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:NOR|norsk|norsub|nordic)\b`), TransformUniqConcat(TransformValue("no")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(norwegian|noruegu[eê]s|bokm[aå]l|nob|nor)\b`), TransformUniqConcat(TransformValue("no")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bnor[\]_)]?\.\w{2,4}$`), TransformUniqConcat(TransformValue("no")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Arabic / Turkish / other
	arabicWordRe := reExact(`(?i)(arabic|[aá]rabe|ara)`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := arabicWordRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 2 {
			return nil
		}
		start, end := match[0], match[1]
		if start > 0 {
			r, _ := utf8.DecodeLastRuneInString(ctx.Title[:start])
			if isWordRune(r) {
				return nil
			}
		}
		if end < len(ctx.Title) {
			r, _ := utf8.DecodeRuneInString(ctx.Title[end:])
			if isWordRune(r) {
				return nil
			}
		}
		// Skip if this is the earliest match among other fields (skipIfFirst behavior).
		earliest := true
		hasOther := false
		for key, info := range ctx.Matched {
			if key == "languages" || info == nil {
				continue
			}
			hasOther = true
			if start >= info.MatchIndex {
				earliest = false
				break
			}
		}
		if hasOther && earliest {
			return nil
		}
		raw := ctx.Title[start:end]
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "ar")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: raw, MatchIndex: start}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: start, Remove: false}
	})
	p.AddRegexHandler("languages", re(`\barab.*(?:audio|lang(?:uage)?|sub(?:s|titles?)?)\b`), TransformUniqConcat(TransformValue("ar")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bar\.(?:ass|ssa|srt|sub|idx)$`), TransformUniqConcat(TransformValue("ar")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:turkish|tur(?:co)?)\b`), TransformUniqConcat(TransformValue("tr")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(TİVİBU|tivibu|bitturk(.net)?|turktorrent)\b`), TransformUniqConcat(TransformValue("tr")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bvietnamese\b|\bvie[\]_)]?\.\w{2,4}$`), TransformUniqConcat(TransformValue("vi")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bind(?:onesian)?\b`), TransformUniqConcat(TransformValue("id")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(thai|tailand[eê]s)\b`), TransformUniqConcat(TransformValue("th")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact(`\b(THA|tha)\b`), TransformUniqConcat(TransformValue("th")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\bmay[\]_)]?\.\w{2,4}$`), TransformUniqConcat(TransformValue("ms")), HandlerOptions{SkipIfFirst: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	subsMayRe := reExact(`(?i)subs?\([a-z,]+`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		match := subsMayRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil {
			return nil
		}
		segment := strings.ToLower(ctx.Title[match[0]:match[1]])
		idx := strings.Index(segment, "may")
		if idx == -1 {
			return nil
		}
		matchIndex := match[0] + idx
		if shouldSkipIfFirst(ctx, matchIndex) {
			return nil
		}
		ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "ms")
		if ctx.Matched["languages"] == nil {
			ctx.Matched["languages"] = &MatchInfo{RawMatch: "may", MatchIndex: matchIndex}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], "may") {
				skipFromTitle = true
			}
		}
		return &MatchResult{RawMatch: "may", MatchIndex: matchIndex, Remove: false, SkipFromTitle: skipFromTitle}
	})
	p.AddRegexHandler("languages", re(`\bheb(?:rew|raico)?\b`), TransformUniqConcat(TransformValue("he")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(persian|persa)\b`), TransformUniqConcat(TransformValue("fa")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})

	// Unicode ranges for language inference
	p.AddRegexHandler("languages", reExact("[\u3040-\u30ff]+"), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u3400-\u4dbf]+"), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u4e00-\u9fff]+"), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\uf900-\ufaff]+"), TransformUniqConcat(TransformValue("zh")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\uff66-\uff9f]+"), TransformUniqConcat(TransformValue("ja")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0400-\u04ff]+"), TransformUniqConcat(TransformValue("ru")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0600-\u06ff]+"), TransformUniqConcat(TransformValue("ar")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0750-\u077f]+"), TransformUniqConcat(TransformValue("ar")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0c80-\u0cff]+"), TransformUniqConcat(TransformValue("kn")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0d00-\u0d7f]+"), TransformUniqConcat(TransformValue("ml")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0e00-\u0e7f]+"), TransformUniqConcat(TransformValue("th")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0900-\u097f]+"), TransformUniqConcat(TransformValue("hi")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0980-\u09ff]+"), TransformUniqConcat(TransformValue("bn")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", reExact("[\u0a00-\u0a7f]+"), TransformUniqConcat(TransformValue("gu")), HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addNetworkHandlers(p *Parser) {
	p.AddRegexHandler("network", re(`\bATVP?\b`), TransformValue("Apple TV"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bAMZN\b`), TransformValue("Amazon"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bNF|Netflix\b`), TransformValue("Netflix"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bNICK(elodeon)?\b`), TransformValue("Nickelodeon"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bDSNY?P?\b`), TransformValue("Disney"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bH(MAX|BO)\b`), TransformValue("HBO"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bHULU\b`), TransformValue("Hulu"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bCBS\b`), TransformValue("CBS"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bNBC\b`), TransformValue("NBC"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bAMC\b`), TransformValue("AMC"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bPBS\b`), TransformValue("PBS"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\b(Crunchyroll|[. -]CR[. -])\b`), TransformValue("Crunchyroll"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", reExact(`\bVICE\b`), TransformValue("VICE"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bSony\b`), TransformValue("Sony"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bHallmark\b`), TransformValue("Hallmark"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bAdult.?Swim\b`), TransformValue("Adult Swim"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bAnimal.?Planet|ANPL\b`), TransformValue("Animal Planet"), HandlerOptions{Remove: true})
	p.AddRegexHandler("network", re(`\bCartoon.?Network(.TOONAMI.BROADCAST)?\b`), TransformValue("Cartoon Network"), HandlerOptions{Remove: true})
}

func addGroupHandlers(p *Parser) {
	groupCandidateRe := reExact(`- ?([^\-. []+[^\-. [)\]\d][^\-. [)\]]*)(?:\[[\w.-]+])?`)
	extSuffixRe := reExact(`^\.\w{2,4}$`)
	invalidGroupRe := reExact(`(?i)^(?:\d+|S\d+|\d+x|ep?\d+|S\d+E\d+|S\d+xE?\d+)$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "group") {
			return nil
		}
		matches := groupCandidateRe.FindAllStringSubmatchIndex(ctx.Title, -1)
		if len(matches) == 0 {
			return nil
		}

		for i := len(matches) - 1; i >= 0; i-- {
			match := matches[i]
			if len(match) < 4 {
				continue
			}
			fullMatch := ctx.Title[match[0]:match[1]]
			cleanMatch := strings.TrimSpace(ctx.Title[match[2]:match[3]])
			if cleanMatch == "" {
				continue
			}

			suffix := ctx.Title[match[1]:]
			if suffix != "" && !extSuffixRe.MatchString(suffix) {
				continue
			}
			if invalidGroupRe.MatchString(cleanMatch) {
				continue
			}
			lower := strings.ToLower(cleanMatch)
			if lower == "hd" || lower == "1xbet" || lower == "jyk" || lower == "wiki" || lower == "taxi" {
				continue
			}

			setField(ctx.Result, "group", cleanMatch)
			if ctx.Matched["group"] == nil {
				ctx.Matched["group"] = &MatchInfo{RawMatch: fullMatch, MatchIndex: match[0]}
			}

			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], fullMatch) {
					skipFromTitle = true
				}
			}

			return &MatchResult{RawMatch: fullMatch, MatchIndex: match[0], Remove: false, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
}

func addExtensionHandlers(p *Parser) {
	p.AddRegexHandler("extension", re(`\.(3g2|3gp|avi|flv|mkv|mk3d|mov|mp2|mp4|m4v|mpe|mpeg|mpg|mpv|webm|wmv|ogm|divx|ts|m2ts|iso|vob|sub|idx|ttxt|txt|smi|srt|ssa|ass|vtt|nfo|html)$`), TransformLowercase, HandlerOptions{Remove: true})
}

func addVolumeHandlers(p *Parser) {
	p.AddRegexHandler("volumes", re(`\bvol(?:s|umes?)?[. -]*(?:\d{1,2}[., +/\\&-]+)+\d{1,2}\b`), TransformRange, HandlerOptions{Remove: true})

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		title := ctx.Title
		startIndex := 0
		if info := ctx.Matched["year"]; info != nil {
			startIndex = info.MatchIndex
		}
		if startIndex < 0 || startIndex > len(title) {
			startIndex = 0
		}
		sub := title[startIndex:]
		match := re(`\bvol(?:ume)?[. -]*(\d{1,2})`).FindStringSubmatchIndex(sub)
		if match == nil {
			return nil
		}
		rawStart := startIndex + match[0]
		rawEnd := startIndex + match[1]
		if rawStart < 0 || rawEnd > len(title) || rawStart > rawEnd {
			return nil
		}
		raw := title[rawStart:rawEnd]
		val := ""
		if len(match) >= 4 {
			valStart := startIndex + match[2]
			valEnd := startIndex + match[3]
			if valStart >= 0 && valEnd <= len(title) && valStart <= valEnd {
				val = title[valStart:valEnd]
			}
		}
		num, err := strconv.Atoi(val)
		if err != nil {
			return nil
		}
		ctx.Result.Volumes = []int{num}
		if ctx.Matched["volumes"] == nil {
			ctx.Matched["volumes"] = &MatchInfo{RawMatch: raw, MatchIndex: startIndex + match[0]}
		}
		return &MatchResult{RawMatch: raw, MatchIndex: startIndex + match[0], Remove: true}
	})
}

func addPreLanguageHandlers(p *Parser) {
	p.AddRegexHandler("languages", re(`\b(temporadas?|completa)\b`), TransformUniqConcat(TransformValue("es")), HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:INT[EÉ]GRALE?)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("languages", re(`\b(?:Saison)\b`), TransformUniqConcat(TransformValue("fr")), HandlerOptions{Remove: false, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addCompleteHandlers(p *Parser) {
	p.AddRegexHandler("complete", re(`\b(?:INTEGRALE?|INTÉGRALE?)\b`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`(Movie|Complete).Collection`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`Complete(.\d{1,2})`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`(?:\bthe\W)?(?:\bcomplete|collection|dvd)?\b[ .]?\bbox[ .-]?set\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`(?:\bthe\W)?(?:\bcomplete|collection|dvd)?\b[ .]?\bmini[ .-]?series\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("complete", re(`(?:\bthe\W)?(?:\bcomplete\b|\bfull\b|\ball\b)\b.*\b(?:series|seasons|collection|episodes|set|pack|movies)\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("complete", re(`(Top\W+)?\d+\W+(movies?|series|seasons?)\W+Collection`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`(?:\bthe\W)?\bultimate\b[ .]\bcollection\b`), TransformBoolean, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`\bcollection\b.*\b(?:set|pack|movies)\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("complete", re(`\bcollection(?:(\s\[|\s\())`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`duology|trilogy|quadr[oi]logy|tetralogy|pentalogy|hexalogy|heptalogy|anthology`), TransformBoolean, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("complete", re(`\bcompleta\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`\bsaga\b`), TransformBoolean, HandlerOptions{SkipFromTitle: true, SkipIfAlreadyFound: true, SkipIfAlreadyFoundSet: true})
	p.AddRegexHandler("complete", re(`\b\[Complete\]\b`), TransformBoolean, HandlerOptions{Remove: true})
	completeRe := reExact(`(?i)\bComplete\b`)
	completePrefixRe := reExact(`(?i)(A.?|The.?)$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "complete") {
			return nil
		}
		matches := completeRe.FindAllStringIndex(ctx.Title, -1)
		if len(matches) == 0 {
			return nil
		}
		for _, match := range matches {
			start, end := match[0], match[1]
			prefix := ctx.Title[:start]
			if completePrefixRe.MatchString(prefix) {
				continue
			}
			raw := ctx.Title[start:end]
			setField(ctx.Result, "complete", true)
			if ctx.Matched["complete"] == nil {
				ctx.Matched["complete"] = &MatchInfo{RawMatch: raw, MatchIndex: start}
			}
			skipFromTitle := false
			if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
				if strings.Contains(beforeTitle[1], raw) {
					skipFromTitle = true
				}
			}
			return &MatchResult{RawMatch: raw, MatchIndex: start, Remove: true, SkipFromTitle: skipFromTitle}
		}
		return nil
	})
	p.AddRegexHandler("complete", reExact(`COMPLETE`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("complete", re(`\bkolekcja\b(?:\Wfilm(?:y|ów|ow)?)?`), TransformBoolean, HandlerOptions{Remove: true})
}

func addCountryHandlers(p *Parser) {
	p.AddRegexHandler("country", reExact(`\b(US|UK|AU|NZ|CA)\b`), TransformValue("$1"), HandlerOptions{Remove: false})
}

func addInferLanguageHandlers(p *Parser) {
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if len(ctx.Result.Languages) > 0 {
			has := false
			for _, l := range ctx.Result.Languages {
				if l == "pt" || l == "es" {
					has = true
					break
				}
			}
			if has {
				return nil
			}
		}
		if info := ctx.Matched["episodes"]; info != nil {
			if re(`capitulo|ao`).MatchString(info.RawMatch) {
				ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "pt")
				return nil
			}
		}
		if re(`dublado`).MatchString(ctx.Title) {
			ctx.Result.Languages = appendUniqString(ctx.Result.Languages, "pt")
		}
		return nil
	})
}

func addSubbedHandlers(p *Parser) {
	p.AddRegexHandler("subbed", re(`\bmulti(?:ple)?[ .-]*(?:su?$|sub\w*|dub\w*)\b|msub`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("subbed", re(`\b(?:Official.*?|Dual-?)?sub(s|bed)?\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addDubbedHandlers(p *Parser) {
	p.AddRegexHandler("dubbed", re(`[\[(\s]?\bmulti(?:ple)?[ .-]*(?:lang(?:uages?)?|audio|VF2)\b\][\[(\s]?`), TransformBoolean, HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("dubbed", re(`\btri(?:ple)?[ .-]*(?:audio|dub\w*)\b`), TransformBoolean, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("dubbed", re(`\bdual[ .-]*(?:au?$|[aá]udio|line)\b`), TransformBoolean, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("dubbed", re(`\bdual\b`), TransformBoolean, HandlerOptions{SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
	p.AddRegexHandler("dubbed", re(`\b(fan\s?dub)\b`), TransformBoolean, HandlerOptions{Remove: true, SkipFromTitle: true})
	p.AddRegexHandler("dubbed", re(`\b(Fan.*)?(?:DUBBED|dublado|dubbing|DUBS?)\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("dubbed", re(`([ _\-\[(\.])?(dual|multi)([ _\-\[(\.])?(audio)\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("dubbed", re(`\b(JAP?(anese)?|ZH)\+ENG?(lish)?|ENG?(lish)?\+(JAP?(anese)?|ZH)\b`), TransformBoolean, HandlerOptions{Remove: true})
	p.AddRegexHandler("dubbed", re(`\bMULTi\b`), TransformBoolean, HandlerOptions{Remove: true})
}

func addGroupPostHandlers(p *Parser) {
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		info := ctx.Matched["group"]
		if info == nil {
			return nil
		}
		raw := info.RawMatch
		if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
			endIndex := info.MatchIndex + len(raw)
			for key, other := range ctx.Matched {
				if key == "group" || other == nil {
					continue
				}
				if other.MatchIndex > info.MatchIndex && other.MatchIndex < endIndex {
					if ctx.Result.Group != "" {
						ctx.Result.Group = ""
					}
					break
				}
			}
		}
		return nil
	})
}

func addThreeDHandlers(p *Parser) {
	p.AddRegexHandler("3d", re(`\b[12]\d{3}\b.*\b(3d|sbs|half[ .-]ou|half[ .-]sbs)\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\b((Half.)?SBS|HSBS)\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\bBluRay3D\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\bBD3D\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
	p.AddRegexHandler("3d", re(`\b3D\b`), TransformBoolean, HandlerOptions{Remove: false, SkipIfFirst: true})
}

func addSizeHandlers(p *Parser) {
	sizeRe := reExact(`(?i)\b(\d+(\.\d+)?\s?(MB|GB|TB))\b`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "size") {
			return nil
		}
		source := ctx.Title
		remove := true
		match := sizeRe.FindStringSubmatchIndex(source)
		if match == nil {
			source = ctx.RawTitle
			if source == "" {
				source = ctx.Title
			}
			match = sizeRe.FindStringSubmatchIndex(source)
			remove = false
		}
		if match == nil || len(match) < 4 {
			return nil
		}
		fullMatch := source[match[0]:match[1]]
		cleanMatch := source[match[2]:match[3]]
		ctx.Result.Size = strings.TrimSpace(cleanMatch)
		if ctx.Matched["size"] == nil {
			ctx.Matched["size"] = &MatchInfo{RawMatch: fullMatch, MatchIndex: match[0]}
		}
		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], fullMatch) {
				skipFromTitle = true
			}
		}
		if !remove {
			// Avoid trimming title when match was only found in the original string.
			skipFromTitle = true
		}
		return &MatchResult{RawMatch: fullMatch, MatchIndex: match[0], Remove: remove, SkipFromTitle: skipFromTitle}
	})
}

func addSiteHandlersLate(p *Parser) {
	p.AddRegexHandler("site", re(`\b(?:www?.?)?(?:\w+\-)?\w+[\.\s](?:com|org|net|ms|tv|mx|co|party|vip|nu|pics)\b`), TransformValue("$1"), HandlerOptions{Remove: true})
	p.AddRegexHandler("site", re(`rarbg|torrentleech|(?:the)?piratebay`), TransformValue("$1"), HandlerOptions{Remove: true})

	bracketSiteRe := re(`\[([^\]]+\.[^\]]+)\]`)
	extSuffixRe := reExact(`^\.\w{2,4}$`)
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "site") {
			return nil
		}
		match := bracketSiteRe.FindStringSubmatchIndex(ctx.Title)
		if match == nil || len(match) < 4 {
			return nil
		}
		fullMatch := ctx.Title[match[0]:match[1]]
		cleanMatch := strings.TrimSpace(ctx.Title[match[2]:match[3]])

		suffix := ctx.Title[match[1]:]
		if suffix == "" {
			return nil
		}
		if !extSuffixRe.MatchString(suffix) && !strings.HasPrefix(suffix, " ") && !strings.HasPrefix(suffix, "\t") {
			return nil
		}

		if ctx.Matched["site"] == nil {
			ctx.Matched["site"] = &MatchInfo{RawMatch: fullMatch, MatchIndex: match[0]}
		}
		ctx.Result.Site = cleanMatch

		skipFromTitle := false
		if beforeTitle := beforeTitleMatchRegex.FindStringSubmatch(ctx.Title); len(beforeTitle) > 1 {
			if strings.Contains(beforeTitle[1], fullMatch) {
				skipFromTitle = true
			}
		}

		return &MatchResult{RawMatch: fullMatch, MatchIndex: match[0], Remove: true, SkipFromTitle: skipFromTitle}
	})

	// Fallback: bracketed site prefix like [example.com]
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if hasField(ctx.Result, "site") {
			return nil
		}
		if !strings.HasPrefix(ctx.Title, "[") {
			return nil
		}
		end := strings.Index(ctx.Title, "]")
		if end <= 1 {
			return nil
		}
		candidate := strings.TrimSpace(ctx.Title[1:end])
		if candidate == "" || !looksLikeDomain(candidate) {
			return nil
		}
		ctx.Result.Site = candidate
		if ctx.Matched["site"] == nil {
			ctx.Matched["site"] = &MatchInfo{RawMatch: ctx.Title[:end+1], MatchIndex: 0}
		}
		return &MatchResult{RawMatch: ctx.Title[:end+1], MatchIndex: 0, Remove: true, SkipFromTitle: true}
	})
}

func addAudioMP3Handler(p *Parser) {
	p.AddRegexHandler("audio", re(`\bMP3\b`), TransformUniqConcat(TransformValue("MP3")), HandlerOptions{Remove: true, SkipIfAlreadyFoundSet: true, SkipIfAlreadyFound: false})
}

func addGroupAdditionalHandlers(p *Parser) {
	p.AddRegexHandler("group", re(`\(([\w-]+)\)(?:$|\.\w{2,4}$)`), TransformNone, HandlerOptions{Remove: false})
	p.AddRegexHandler("group", reExact(`\b(INFLATE|DEFLATE)\b`), TransformValue("$1"), HandlerOptions{Remove: true})
	p.AddRegexHandler("group", re(`\b(?:Erai-raws|Erai-raws\.com)\b`), TransformValue("Erai-raws"), HandlerOptions{Remove: true})
	p.AddRegexHandler("group", re(`^\[([^[\]]+)]`), TransformNone, HandlerOptions{Remove: false})

	// Fallback for bracketed group prefixes (avoid domains).
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Group != "" {
			return nil
		}
		if !strings.HasPrefix(ctx.Title, "[") {
			return nil
		}
		end := strings.Index(ctx.Title, "]")
		if end <= 1 {
			return nil
		}
		group := strings.TrimSpace(ctx.Title[1:end])
		if group == "" || looksLikeDomain(group) {
			return nil
		}
		ctx.Result.Group = group
		if ctx.Matched["group"] == nil {
			ctx.Matched["group"] = &MatchInfo{RawMatch: ctx.Title[:end+1], MatchIndex: 0}
		}
		return &MatchResult{RawMatch: ctx.Title[:end+1], MatchIndex: 0, Remove: false}
	})

	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Group == "-" || ctx.Result.Group == "" {
			ctx.Result.Group = ""
		}
		return nil
	})
}

func addTrashAdditionalHandlers(p *Parser) {
	p.AddRegexHandler("trash", re(`acesse o original`), TransformBoolean, HandlerOptions{Remove: true})
}

func addTitleCleanupHandlers(p *Parser) {
	p.AddRegexHandler("title", re(`\bHigh.?Quality\b`), TransformNone, HandlerOptions{Remove: true, SkipFromTitle: true})
}

func addBooleanFlagHandlers(p *Parser) {
	// Trash detection (CAM, TS, etc.) - simplified without negative lookahead
	p.AddRegexHandler("trash", re(`\b(?:H[DQ][ .-]*)?CAM(?:H[DQ])?(?:[ .-]*Rip|Rp)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\b(?:HD[ .-]*)?T(?:ELE)?(C|S)(?:INE|YNC)?(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bPre.?DVD(?:Rip)?\b`), TransformBoolean, HandlerOptions{Remove: false})
	p.AddRegexHandler("trash", re(`\bDeleted.*Scenes?\b`), TransformBoolean, HandlerOptions{Remove: true})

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
p.AddRegexHandler("hardcoded", reExact(`\b(HC|HARDCODED)\b`), TransformBoolean, HandlerOptions{Remove: true})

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
