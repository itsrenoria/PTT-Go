package ptt

import "testing"

func TestAdultDetection(t *testing.T) {
	cases := []struct {
		input         string
		expectedAdult bool
		expectedTitle string
	}{
		{
			input:         "Wicked 24 02 23 Liz Jordan And Xxlayna Marie Phantasia XXX 1080p HEVC x265 PRT",
			expectedAdult: true,
			expectedTitle: "Wicked",
		},
		{
			input:         "Wicked.24.11.01.Liz.Jordan.It.Didnt.Have.To.End.This.Way.XXX.1080p.HEVC.x265.PRT.mp4",
			expectedAdult: true,
			expectedTitle: "Wicked",
		},
		{
			input:         "The.Sopranos.S04E01.For.All.Debts.Public.and.Private.480p.WEB-DL.x264-Sticky83.mkv",
			expectedAdult: false,
			expectedTitle: "The Sopranos",
		},
	}

	p := newTestParser()
	for _, tt := range cases {
		result := p.Parse(tt.input)
		if tt.expectedAdult {
			if !result.Adult {
				t.Fatalf("%s: expected adult to be true", tt.input)
			}
		}
		if result.Title != tt.expectedTitle {
			t.Fatalf("%s: title = %q, want %q", tt.input, result.Title, tt.expectedTitle)
		}
	}
}
