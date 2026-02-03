package ptt

import (
	_ "embed"
	"strings"
	"sync"
)

//go:embed keywords/combined-keywords.txt
var adultKeywordsFile string

var (
	adultKeywords     map[string]struct{}
	adultKeywordsOnce sync.Once
)

// loadAdultKeywords loads adult keywords from the embedded file.
func loadAdultKeywords() map[string]struct{} {
	adultKeywordsOnce.Do(func() {
		adultKeywords = make(map[string]struct{})
		lines := strings.Split(adultKeywordsFile, "\n")
		for _, line := range lines {
			keyword := strings.ToLower(strings.TrimSpace(line))
			if keyword != "" && !strings.HasPrefix(keyword, "#") {
				adultKeywords[keyword] = struct{}{}
			}
		}
	})
	return adultKeywords
}

// IsAdultContent checks if the title contains adult content keywords.
func IsAdultContent(title string) bool {
	keywords := loadAdultKeywords()
	lowerTitle := strings.ToLower(title)

	// Check each keyword
	for keyword := range keywords {
		if strings.Contains(lowerTitle, keyword) {
			return true
		}
	}
	return false
}

// AddAdultHandler adds the adult content detection handler.
func AddAdultHandler(p *Parser) {
	p.AddHandler(func(ctx *ParseContext) *MatchResult {
		if ctx.Result.Adult {
			return nil // Already flagged
		}

		if IsAdultContent(ctx.Title) {
			ctx.Result.Adult = true
			return &MatchResult{
				Remove:     false,
				MatchIndex: 0,
			}
		}
		return nil
	})
}
