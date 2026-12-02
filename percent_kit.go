// Package percentkit converts text to and from URI-safe percent-encoded format,
// allowing the caller to choose which characters remain unescaped.
//
// The package intentionally does not implement the full application/x-www-form-urlencoded
// rules (where '+' means space). It treats '+' as a literal character unless it is
// included in the safe set. This keeps the library predictable for URI path and query
// components, where '+' is a valid literal.
package percentkit

import (
	"fmt"
	"strings"
)

const hexUpper = "0123456789ABCDEF"

// Encode percent-encodes src, leaving every byte in safe unescaped. If safe is nil,
// no byte is considered safe and every byte is percent-encoded. Bytes that are already
// valid unreserved characters (A-Z, a-z, 0-9, '-', '_', '.', '~') can be left unescaped
// by including them in safe, but they are not automatically safe: the caller decides.
//
// The function always returns a new string and never mutates safe.
func Encode(src string, safe []byte) string {
	if len(src) == 0 {
		return ""
	}

	var b strings.Builder
	b.Grow(len(src))

	for i := 0; i < len(src); i++ {
		c := src[i]
		if isSafe(c, safe) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexUpper[c>>4])
		b.WriteByte(hexUpper[c&0x0f])
	}

	return b.String()
}

// Decode percent-decodes src. It accepts both uppercase and lowercase hex digits.
// A '%' that is not followed by two hexadecimal digits is treated as a literal '%'
// rather than an error, which matches how browsers and many servers behave when they
// encounter malformed input. The function returns a new string and never mutates src.
func Decode(src string) string {
	if len(src) == 0 {
		return ""
	}

	var b strings.Builder
	b.Grow(len(src))

	for i := 0; i < len(src); i++ {
		c := src[i]
		if c != '%' || i+2 >= len(src) {
			b.WriteByte(c)
			continue
		}

		hi, ok := fromHex(src[i+1])
		if !ok {
			b.WriteByte(c)
			continue
		}
		lo, ok := fromHex(src[i+2])
		if !ok {
			b.WriteByte(c)
			continue
		}

		b.WriteByte(hi<<4 | lo)
		i += 2
	}

	return b.String()
}

// EncodeToString is an alias for Encode, provided so callers can use a name that
// matches the standard library's net/url convention without importing anything else.
func EncodeToString(src string, safe []byte) string {
	return Encode(src, safe)
}

// DecodeString is an alias for Decode, provided for symmetry with EncodeToString.
func DecodeString(src string) string {
	return Decode(src)
}

// SafeUnreserved returns a fresh slice containing the RFC 3986 unreserved characters:
// A-Z, a-z, 0-9, '-', '_', '.', '~'. The caller owns the returned slice and may modify it.
func SafeUnreserved() []byte {
	return []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~")
}

// SafePathSegment returns a fresh slice containing the characters commonly left
// unescaped in a single URI path segment: the unreserved set plus '!', '$', '&',
// '\'', '(', ')', '*', '+', ',', ';', '=' and ':'. The caller owns the returned slice.
func SafePathSegment() []byte {
	return []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~!$&'()*+,;=:")
}

// isSafe reports whether c appears in safe. It uses a linear scan because safe sets
// are typically small; a map or bitmap would add allocation and complexity for no gain.
func isSafe(c byte, safe []byte) bool {
	for _, s := range safe {
		if s == c {
			return true
		}
	}
	return false
}

// fromHex returns the value of a hexadecimal digit and whether the input was valid.
// Both uppercase and lowercase are accepted because real-world percent-encoded strings
// are inconsistent about case.
func fromHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	default:
		return 0, false
	}
}

// MustEncode encodes src and panics if the result would be invalid. It exists only so
// callers who prefer a fluent API can avoid error handling; Encode itself never fails,
// so this wrapper is intentionally trivial.
func MustEncode(src string, safe []byte) string {
	return Encode(src, safe)
}

// MustDecode decodes src and panics if the result would be invalid. Like MustEncode,
// Decode never fails, so this is a convenience wrapper.
func MustDecode(src string) string {
	return Decode(src)
}

// String implements fmt.Stringer for a precomputed encoding. It is not used internally
// but is exported so callers can build small value types around an encoded form.
type String struct {
	value string
}

// NewString returns a String holding the encoded form of src with the given safe set.
func NewString(src string, safe []byte) String {
	return String{value: Encode(src, safe)}
}

// Value returns the encoded string.
func (s String) Value() string {
	return s.value
}

// String implements fmt.Stringer.
func (s String) String() string {
	return s.value
}

// GoString implements fmt.GoStringer for debugging.
func (s String) GoString() string {
	return fmt.Sprintf("percentkit.String(%q)", s.value)
}
