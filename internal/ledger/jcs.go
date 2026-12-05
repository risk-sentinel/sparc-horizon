package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// ErrNotCanonicalisable reports JSON that Canonical refuses: a fraction or an
// exponent, an integer outside the range a double holds exactly, invalid
// UTF-8, a duplicate key, or trailing data.
var ErrNotCanonicalisable = errors.New("ledger: not canonicalisable")

// maxSafeInteger is 2^53 - 1. RFC 8785 serialises numbers as IEEE 754
// doubles, and above this an integer is no longer represented exactly, so two
// implementations could disagree about its bytes.
const maxSafeInteger = 1<<53 - 1

// Canonical returns the RFC 8785 (JCS) form of a JSON document, for the
// subset the ledger writes: objects, arrays, strings, integers, booleans and
// null.
//
// Numbers with a fraction or an exponent are refused rather than serialised.
// RFC 8785 formats them by ECMAScript's Number-to-String algorithm, which is
// the hard part to get identical across languages, and no ledger entry needs
// one. Refusing keeps the implementation small enough to check by reading.
//
// Invalid UTF-8 is refused here, because encoding/json would otherwise
// replace it with U+FFFD and two different inputs would hash the same.
func Canonical(doc []byte) ([]byte, error) {
	if !utf8.Valid(doc) {
		return nil, fmt.Errorf("%w: invalid UTF-8", ErrNotCanonicalisable)
	}
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	var buf bytes.Buffer
	if err := canonValue(dec, &buf); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing data after the document", ErrNotCanonicalisable)
	}
	return buf.Bytes(), nil
}

func canonValue(dec *json.Decoder, buf *bytes.Buffer) error {
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotCanonicalisable, err)
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			return canonObject(dec, buf)
		}
		return canonArray(dec, buf)
	case string:
		return writeString(buf, t)
	case json.Number:
		return writeInteger(buf, t)
	case bool:
		buf.WriteString(strconv.FormatBool(t))
	case nil:
		buf.WriteString("null")
	}
	return nil
}

type member struct {
	key   string
	value []byte
}

func canonObject(dec *json.Decoder, buf *bytes.Buffer) error {
	var members []member
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("%w: %w", ErrNotCanonicalisable, err)
		}
		key, _ := tok.(string)
		if seen[key] {
			// RFC 8785 requires unique names (I-JSON), and the last-wins
			// rule most parsers apply would let two documents that read
			// differently hash the same.
			return fmt.Errorf("%w: duplicate key %q", ErrNotCanonicalisable, key)
		}
		seen[key] = true
		var v bytes.Buffer
		if err := canonValue(dec, &v); err != nil {
			return err
		}
		members = append(members, member{key, v.Bytes()})
	}
	if _, err := dec.Token(); err != nil { // '}'
		return fmt.Errorf("%w: %w", ErrNotCanonicalisable, err)
	}
	// RFC 8785 §3.2.3: names sort by their UTF-16 code units, not by UTF-8
	// bytes. The two orders differ above U+FFFF, where a surrogate pair
	// sorts below U+E000..U+FFFF.
	slices.SortFunc(members, func(a, b member) int { return slices.Compare(utf16.Encode([]rune(a.key)), utf16.Encode([]rune(b.key))) })
	buf.WriteByte('{')
	for i, m := range members {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := writeString(buf, m.key); err != nil {
			return err
		}
		buf.WriteByte(':')
		buf.Write(m.value)
	}
	buf.WriteByte('}')
	return nil
}

func canonArray(dec *json.Decoder, buf *bytes.Buffer) error {
	buf.WriteByte('[')
	for i := 0; dec.More(); i++ {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := canonValue(dec, buf); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil { // ']'
		return fmt.Errorf("%w: %w", ErrNotCanonicalisable, err)
	}
	buf.WriteByte(']')
	return nil
}

func writeInteger(buf *bytes.Buffer, n json.Number) error {
	s := n.String()
	if strings.ContainsAny(s, ".eE") {
		return fmt.Errorf("%w: %s is not an integer", ErrNotCanonicalisable, s)
	}
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil || i > maxSafeInteger || i < -maxSafeInteger {
		return fmt.Errorf("%w: %s is outside ±(2^53-1)", ErrNotCanonicalisable, s)
	}
	buf.WriteString(strconv.FormatInt(i, 10))
	return nil
}

// writeString escapes as RFC 8785 §3.2.2.2 does (ECMAScript JSON.stringify):
// the two-character escapes for \b \t \n \f \r " and \, \u00xx in lower case
// for the other controls, and every other character as itself in UTF-8.
// encoding/json is not used because it also escapes <, >, & and U+2028/9.
func writeString(buf *bytes.Buffer, s string) error {
	if !utf8.ValidString(s) {
		return fmt.Errorf("%w: invalid UTF-8", ErrNotCanonicalisable)
	}
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\b':
			buf.WriteString(`\b`)
		case '\t':
			buf.WriteString(`\t`)
		case '\n':
			buf.WriteString(`\n`)
		case '\f':
			buf.WriteString(`\f`)
		case '\r':
			buf.WriteString(`\r`)
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		default:
			if r < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, r)
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
	return nil
}
