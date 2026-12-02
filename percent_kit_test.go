package percentkit

import (
	"strings"
	"testing"
)

func TestEncodeEmpty(t *testing.T) {
	if got := Encode("", nil); got != "" {
		t.Fatalf("Encode(\"\", nil) = %q, want \"\"", got)
	}
	if got := Encode("", SafeUnreserved()); got != "" {
		t.Fatalf("Encode(\"\", SafeUnreserved()) = %q, want \"\"", got)
	}
}

func TestEncodeAllUnsafe(t *testing.T) {
	got := Encode("abc", nil)
	want := "%61%62%63"
	if got != want {
		t.Fatalf("Encode(\"abc\", nil) = %q, want %q", got, want)
	}
}

func TestEncodeUnreservedSafe(t *testing.T) {
	got := Encode("abc-_.~", SafeUnreserved())
	want := "abc-_.~"
	if got != want {
		t.Fatalf("Encode(\"abc-_.~\", SafeUnreserved()) = %q, want %q", got, want)
	}
}

func TestEncodeSpaceAndSlash(t *testing.T) {
	got := Encode("a b/c", SafeUnreserved())
	want := "a%20b%2Fc"
	if got != want {
		t.Fatalf("Encode(\"a b/c\", SafeUnreserved()) = %q, want %q", got, want)
	}
}

func TestEncodePlusIsLiteralUnlessSafe(t *testing.T) {
	got := Encode("a+b", SafeUnreserved())
	want := "a%2Bb"
	if got != want {
		t.Fatalf("Encode(\"a+b\", SafeUnreserved()) = %q, want %q", got, want)
	}

	got = Encode("a+b", SafePathSegment())
	want = "a+b"
	if got != want {
		t.Fatalf("Encode(\"a+b\", SafePathSegment()) = %q, want %q", got, want)
	}
}

func TestEncodeHighBytes(t *testing.T) {
	got := Encode("\u00e9", nil)
	want := "%C3%A9"
	if got != want {
		t.Fatalf("Encode(\"\u00e9\", nil) = %q, want %q", got, want)
	}
}

func TestDecodeEmpty(t *testing.T) {
	if got := Decode(""); got != "" {
		t.Fatalf("Decode(\"\") = %q, want \"\"", got)
	}
}

func TestDecodePlain(t *testing.T) {
	got := Decode("hello")
	want := "hello"
	if got != want {
		t.Fatalf("Decode(\"hello\") = %q, want %q", got, want)
	}
}

func TestDecodeUpperAndLowerHex(t *testing.T) {
	got := Decode("%41%61")
	want := "Aa"
	if got != want {
		t.Fatalf("Decode(\"%%41%%61\") = %q, want %q", got, want)
	}

	got = Decode("%4a%4A")
	want = "JJ"
	if got != want {
		t.Fatalf("Decode(\"%%4a%%4A\") = %q, want %q", got, want)
	}
}

func TestDecodeMalformedPercent(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"%", "%"},
		{"%2", "%2"},
		{"%zz", "%zz"},
		{"a%2", "a%2"},
		{"a%zzb", "a%zzb"},
		{"%%41", "%A"},
	}
	for _, tc := range cases {
		got := Decode(tc.in)
		if got != tc.want {
			t.Errorf("Decode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	original := "Hello, World! \u00e9 \u4e16\u754c"
	encoded := Encode(original, SafeUnreserved())
	decoded := Decode(encoded)
	if decoded != original {
		t.Fatalf("round trip mismatch: got %q, want %q", decoded, original)
	}
}

func TestRoundTripAllBytes(t *testing.T) {
	var buf strings.Builder
	for i := 0; i < 256; i++ {
		buf.WriteByte(byte(i))
	}
	src := buf.String()
	encoded := Encode(src, nil)
	decoded := Decode(encoded)
	if decoded != src {
		t.Fatalf("round trip over all bytes failed")
	}
}

func TestEncodeToStringAlias(t *testing.T) {
	got := EncodeToString("a b", SafeUnreserved())
	want := "a%20b"
	if got != want {
		t.Fatalf("EncodeToString(\"a b\", SafeUnreserved()) = %q, want %q", got, want)
	}
}

func TestDecodeStringAlias(t *testing.T) {
	got := DecodeString("a%20b")
	want := "a b"
	if got != want {
		t.Fatalf("DecodeString(\"a%%20b\") = %q, want %q", got, want)
	}
}

func TestSafeUnreservedFreshSlice(t *testing.T) {
	a := SafeUnreserved()
	b := SafeUnreserved()
	if len(a) != len(b) {
		t.Fatalf("SafeUnreserved lengths differ: %d vs %d", len(a), len(b))
	}
	a[0] = 'X'
	if b[0] == 'X' {
		t.Fatalf("SafeUnreserved returned a shared slice")
	}
}

func TestSafePathSegmentFreshSlice(t *testing.T) {
	a := SafePathSegment()
	b := SafePathSegment()
	if len(a) != len(b) {
		t.Fatalf("SafePathSegment lengths differ: %d vs %d", len(a), len(b))
	}
	a[0] = 'X'
	if b[0] == 'X' {
		t.Fatalf("SafePathSegment returned a shared slice")
	}
}

func TestSafePathSegmentContents(t *testing.T) {
	s := SafePathSegment()
	for _, c := range []byte("!$&'()*+,;=:") {
		if !isSafe(c, s) {
			t.Errorf("SafePathSegment is missing %q", c)
		}
	}
}

func TestMustEncodeAndDecode(t *testing.T) {
	if got := MustEncode("a b", SafeUnreserved()); got != "a%20b" {
		t.Fatalf("MustEncode = %q, want a%%20b", got)
	}
	if got := MustDecode("a%20b"); got != "a b" {
		t.Fatalf("MustDecode = %q, want a b", got)
	}
}

func TestStringType(t *testing.T) {
	s := NewString("a b", SafeUnreserved())
	if s.Value() != "a%20b" {
		t.Fatalf("Value() = %q, want a%%20b", s.Value())
	}
	if s.String() != "a%20b" {
		t.Fatalf("String() = %q, want a%%20b", s.String())
	}
	if s.GoString() != `percentkit.String("a%20b")` {
		t.Fatalf("GoString() = %q", s.GoString())
	}
}
