package digest_test

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/dustedcodes/blog/internal/digest"
)

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestFieldsKnownAnswers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		fields []string
		want   string
	}{
		{
			name:   "no fields hashes empty input",
			fields: nil,
			// SHA-256("") from FIPS 180-4 test vectors.
			want: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name:   "single empty field",
			fields: []string{""},
			want:   sha256Hex("0:"),
		},
		{
			name:   "multiple fields are length-prefixed",
			fields: []string{"ab", "c"},
			want:   sha256Hex("2:ab1:c"),
		},
		{
			name:   "multi-byte UTF-8 uses byte length",
			fields: []string{"café"},
			want:   sha256Hex("5:café"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := digest.Fields(tc.fields...); got != tc.want {
				t.Errorf("Fields(%q) = %s, want %s", tc.fields, got, tc.want)
			}
		})
	}
}

func TestFieldsDistinguishesFieldBoundaries(t *testing.T) {
	t.Parallel()

	lists := [][]string{
		{"abc"},
		{"ab", "c"},
		{"a", "bc"},
		{"abc", ""},
		{"", "abc"},
		{"1:a"},
		{"a", ""},
		{"a"},
		{},
	}

	seen := make(map[string][]string, len(lists))
	for _, fields := range lists {
		got := digest.Fields(fields...)
		if len(got) != sha256.Size*2 {
			t.Fatalf("Fields(%q) length = %d, want %d", fields, len(got), sha256.Size*2)
		}
		if prev, ok := seen[got]; ok {
			t.Errorf("Fields(%q) collides with Fields(%q)", fields, prev)
		}
		seen[got] = fields
	}
}

func FuzzFieldsInjective(f *testing.F) {
	f.Add("ab", "c", "a", "bc")
	f.Add("abc", "", "", "abc")
	f.Add("1:a", "", "a", "")

	f.Fuzz(func(t *testing.T, a, b, c, d string) {
		left, right := []string{a, b}, []string{c, d}
		if slices.Equal(left, right) {
			return
		}
		if digest.Fields(left...) == digest.Fields(right...) {
			t.Fatalf("Fields(%q) == Fields(%q)", left, right)
		}
	})
}
