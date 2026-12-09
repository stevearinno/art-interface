package rle

import (
	"strings"
	"testing"
)

func TestEncodeEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		opt   bool
		want  string
	}{
		{
			name:  "empty string opt false",
			input: "",
			opt:   false,
			want:  "",
		},
		{
			name:  "empty string opt true",
			input: "",
			opt:   true,
			want:  "",
		},
		{
			name:  "single char",
			input: "x",
			opt:   false,
			want:  "x",
		},
		{
			name:  "two identical chars opt false",
			input: "aa",
			opt:   false,
			want:  "[2 a]",
		},
		{
			name:  "two identical chars opt true keeps literal",
			input: "aa",
			opt:   true,
			want:  "aa",
		},
		{
			name:  "short run of spaces opt true keeps literal",
			input: "   ",
			opt:   true,
			want:  "   ",
		},
		{
			name:  "long run of spaces opt true compresses",
			input: "        ",
			opt:   true,
			want:  "[8  ]",
		},
		{
			name:  "two byte repeat opt false",
			input: "ababab",
			opt:   false,
			want:  "[3 ab]",
		},
		{
			name:  "two byte repeat equal length opt true",
			input: "ababab",
			opt:   true,
			want:  "[3 ab]",
		},
		{
			name:  "trailing odd byte after two byte repeat",
			input: "abababa",
			opt:   false,
			want:  "[3 ab]a",
		},
		{
			name:  "non repeating four bytes",
			input: "abcd",
			opt:   false,
			want:  "abcd",
		},
		{
			name:  "mixed ascii art line",
			input: "                    |        | |        | |        |",
			opt:   false,
			want:  "[20  ]|[8  ]| |[8  ]| |[8  ]|",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Encode(tc.input, tc.opt)
			if err != nil {
				t.Fatalf("Encode(%q, opt=%v) unexpected error: %v", tc.input, tc.opt, err)
			}
			if got != tc.want {
				t.Errorf("Encode(%q, opt=%v) = %q, want %q", tc.input, tc.opt, got, tc.want)
			}
		})
	}
}

func TestEncodeBracketErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "open bracket in multi-char input",
			input: "a[b",
		},
		{
			name:  "single bracket",
			input: "[",
		},
		{
			name:  "close bracket in multi-char input",
			input: "a]b",
		},
		{
			name:  "both brackets in input",
			input: "[test]",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, opt := range []bool{false, true} {
				got, err := Encode(tc.input, opt)
				if err == nil {
					t.Fatalf("Encode(%q, opt=%v) expected error, got nil (out=%q)", tc.input, opt, got)
				}
				if !strings.Contains(err.Error(), "illegal char inside bracket") {
					t.Errorf("Encode(%q, opt=%v) error = %q, want substring %q", tc.input, opt, err.Error(), "illegal char inside bracket")
				}
				if got != tc.input {
					t.Errorf("Encode(%q, opt=%v) fallback return = %q, want %q", tc.input, opt, got, tc.input)
				}
			}
		})
	}
}

func TestEncode1Char(t *testing.T) {
	got, endPos := encode1Char("  ##ab", 2)
	if got != "[2 #]" || endPos != 3 {
		t.Errorf("encode1Char(\"  ##ab\", 2) = (%q, %d), want (\"[2 #]\", 3)", got, endPos)
	}

	gotNoRepeat, endNoRepeat := encode1Char("abcd", 0)
	if gotNoRepeat != "" || endNoRepeat != 0 {
		t.Errorf("encode1Char(\"abcd\", 0) = (%q, %d), want (\"\", 0)", gotNoRepeat, endNoRepeat)
	}
}

func TestEncode2Chars(t *testing.T) {
	got, endPos := encode2Chars("ababxy", 0)
	if got != "[2 ab]" || endPos != 3 {
		t.Errorf("encode2Chars(\"ababxy\", 0) = (%q, %d), want (\"[2 ab]\", 3)", got, endPos)
	}

	gotNone, endNone := encode2Chars("abxy", 0)
	if gotNone != "" || endNone != 0 {
		t.Errorf("encode2Chars(\"abxy\", 0) = (%q, %d), want (\"\", 0)", gotNone, endNone)
	}

	gotAdjust, endAdjust := encode2Chars("ababax", 0)
	if gotAdjust != "[2 ab]" || endAdjust != 3 {
		t.Errorf("encode2Chars(\"ababax\", 0) = (%q, %d), want (\"[2 ab]\", 3)", gotAdjust, endAdjust)
	}
}

func TestEncodeRoundTripWithDecode(t *testing.T) {
	art := strings.Join([]string{
		"                      /^--^\\     /^--^\\     /^--^\\",
		"                      \\____/     \\____/     \\____/",
		"                     /      \\   /      \\   /      \\",
		"                    |        | |        | |        |",
	}, "\n")

	for _, opt := range []bool{false, true} {
		encoded, err := Encode(art, opt)
		if err != nil {
			t.Fatalf("Encode(..., opt=%v) failed: %+v", opt, err)
		}
		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatalf("Decode(Encode(..., opt=%v)) failed: %+v\nencoded output:\n%s", opt, err, encoded)
		}
		if decoded != art {
			t.Errorf("round-trip mismatch (opt=%v):\ngot : %q\nwant: %q", opt, decoded, art)
		}
	}
}
