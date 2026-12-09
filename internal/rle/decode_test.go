package rle

import (
	"strings"
	"testing"
)

func TestDecodeValid(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "empty string",
			input:   "",
			want:    "",
			wantErr: false,
		},
		{
			name:    "plain text without brackets",
			input:   "hello Tampere",
			want:    "hello Tampere",
			wantErr: false,
		},
		{
			name:    "single char group",
			input:   "[5 a]",
			want:    "aaaaa",
			wantErr: false,
		},
		{
			name:    "single space group",
			input:   "[6  ]",
			want:    "      ",
			wantErr: false,
		},
		{
			name:    "two chars pattern group",
			input:   "[8 .-]",
			want:    ".-.-.-.-.-.-.-.-",
			wantErr: false,
		},
		{
			name:    "mixed group",
			input:   "front[5 #]mid[5 -_]-[5 *]back",
			want:    "front#####mid-_-_-_-_-_-*****back",
			wantErr: false,
		},
		{
			name:    "zero count",
			input:   "[0 a]",
			want:    "",
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Decode(tc.input)
			// if there is an error (true)
			if (err != nil) != tc.wantErr {
				t.Errorf("Decode(%v) err = %v, want %t.", tc.input, err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			if got != tc.want {
				t.Errorf("Decode(%v) = %v, want %v.", tc.input, got, tc.wantErr)
			}

		})
	}

}

func TestDecodeErrors(t *testing.T) {
	testCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "unbalanced extra open bracket",
			input:   "[3 a][2 b",
			wantErr: "unbalanced amout of brackets",
		},
		{
			name:    "unbalanced extra close bracket",
			input:   "[3 a]]",
			wantErr: "unbalanced amout of brackets",
		},
		{
			name:    "close bracket before open bracket",
			input:   "]3 a[",
			wantErr: "wrong place for close bracket",
		},
		{
			name:    "empty group",
			input:   "[   ]",
			wantErr: "empty group",
		},
		{
			name:    "nested bracket inside group",
			input:   "[3 [a]]",
			wantErr: "illegal char inside bracket",
		},
		{
			name:    "missing space separator",
			input:   "[3a]",
			wantErr: "missing space separator",
		},
		{
			name:    "negative count",
			input:   "[-2 a]",
			wantErr: "invalid count",
		},
		{
			name:    "non numeric count",
			input:   "[abc a]",
			wantErr: "invalid count",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Decode(tc.input)
			if err == nil {
				t.Fatalf("Decode(%q) expected error containing %q, but got nil", tc.input, tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Decode(%q) error = %q, want %q", tc.input, err, tc.wantErr)
			}

		})
	}
}
