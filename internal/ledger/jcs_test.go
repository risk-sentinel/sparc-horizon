package ledger

import (
	"embed"
	"errors"
	"testing"
)

//go:embed testdata/jcs
var vectors embed.FS

// The vectors in testdata/jcs are RFC 8785's own, byte for byte: §3.2.2.2's
// string escapes, and §3.2.3's sorting, where U+1F600 (a surrogate pair from
// D83D) sorts before U+FB33 although its UTF-8 bytes sort after. They are
// files because their escapes are the point, and a Go literal would decode
// them.
func TestCanonicalMatchesTheRFC8785Vectors(t *testing.T) {
	for _, name := range []string{"strings", "sorting"} {
		t.Run(name, func(t *testing.T) {
			in, err := vectors.ReadFile("testdata/jcs/" + name + ".input.json")
			if err != nil {
				t.Fatal(err)
			}
			want, err := vectors.ReadFile("testdata/jcs/" + name + ".want.json")
			if err != nil {
				t.Fatal(err)
			}
			got, err := Canonical(in)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestCanonicalForms(t *testing.T) {
	lineSep := string(rune(0x2028))
	cases := []struct{ name, in, want string }{
		{
			name: "literals, nesting, negative zero and whitespace",
			in:   "[ 56 , {\"d\": true, \"10\": null, \"1\": [ ] } , -0, 9007199254740991 ]",
			want: `[56,{"1":[],"10":null,"d":true},0,9007199254740991]`,
		},
		{
			// Every two-character escape, and a control with none.
			name: "short escapes",
			in:   `"\b\t\n\f\r\"\\\u001f"`,
			want: `"\b\t\n\f\r\"\\\u001f"`,
		},
		{
			// encoding/json would write <, & and U+2028 as escapes.
			name: "characters encoding/json escapes and JCS does not",
			in:   `"<&>` + lineSep + `"`,
			want: `"<&>` + lineSep + `"`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Canonical([]byte(c.in))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}

func TestCanonicalRefusesWhatItDoesNotImplement(t *testing.T) {
	for name, in := range map[string]string{
		"RFC 8785 §3.2.2 example": `{"numbers": [333333333.33333329, 1E30, 4.50, 2e-3, 0.000000000000000000000000001]}`,
		"a fraction":              `1.5`,
		"an exponent":             `1e3`,
		"above 2^53-1":            `9007199254740992`,
		"below -(2^53-1)":         `-9007199254740992`,
		"a duplicate key":         `{"a":1,"a":2}`,
		"invalid UTF-8":           `"` + string([]byte{0xff}) + `"`,
		"trailing data":           `{} {}`,
		"truncated":               `{"a":`,
		"empty":                   ``,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Canonical([]byte(in)); !errors.Is(err, ErrNotCanonicalisable) {
				t.Errorf("want ErrNotCanonicalisable, got %v", err)
			}
		})
	}
}
