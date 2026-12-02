# percent-kit

Converts text to and from URI-safe percent-encoded format, letting you choose which characters stay unescaped.

```go
package main

import (
	"fmt"

	percentkit "github.com/example/percent-kit"
)

func main() {
	encoded := percentkit.Encode("a b/c", percentkit.SafeUnreserved())
	fmt.Println(encoded) // a%20b%2Fc

	decoded := percentkit.Decode(encoded)
	fmt.Println(decoded) // a b/c
}
```

## Why this exists

Most standard-library percent encoders bake in a fixed safe set. That is convenient until you need to encode a URI path segment, where `+` is a literal plus, or a query value, where different rules apply. `percent-kit` makes the safe set an explicit argument so the caller decides. The trade-off is that callers must pass a safe set; the library will not guess one for you. `SafeUnreserved` and `SafePathSegment` are provided as starting points, but they are plain `[]byte` values and can be replaced or extended.

## The awkward edge

A `%` that is not followed by two hexadecimal digits is treated as a literal `%` by `Decode`. This means `Decode("%zz")` returns `"%zz"` rather than an error. The alternative — rejecting malformed input — would make the function harder to use on real-world data, where malformed percent sequences do occur. If you need strict validation, check the input yourself before calling `Decode`.

## API

- `Encode(src string, safe []byte) string`
- `Decode(src string) string`
- `EncodeToString(src string, safe []byte) string`
- `DecodeString(src string) string`
- `SafeUnreserved() []byte`
- `SafePathSegment() []byte`
- `MustEncode(src string, safe []byte) string`
- `MustDecode(src string) string`
- `NewString(src string, safe []byte) String`
- `String.Value() string`
- `String.String() string`
- `String.GoString() string`
