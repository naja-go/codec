# codec

`codec` converts text and loosely typed values to Go values of any supported
type. It is the one set of rules the [naja-go](https://github.com/naja-go)
libraries share for reading a value, so that `8080`, `"8080"` and `8080.0` mean
the same thing whether they come from a command-line flag, an environment
variable or a config file.

```sh
go get github.com/naja-go/codec
```

Requires **Go 1.27 or newer**. It depends only on the standard library.

## Decoding values

`Decode` converts what a config decoder or an environment variable gives you
to the type you ask for:

```go
port, err := codec.Decode[uint16](8080.0)                     // 8080
timeout, err := codec.Decode[time.Duration]("1m30s")          // 1m30s
hosts, err := codec.Decode[[]string]([]any{"a", "b"})         // [a b]
limits, err := codec.Decode[map[string]int](map[string]any{"cpu": 2, "memory": "512"})

_, err = codec.Decode[uint16]("http") // must be a non-negative integer
```

It supports:

- bools, strings, integers, floats and complex numbers, including named types
  such as `type Port uint16`
- `time.Duration`, `time.Time` (RFC 3339), `net.IP`, `net.IPMask` and
  `net.IPNet`
- any type that implements `encoding.TextUnmarshaler`, such as `*big.Int` or
  `netip.Addr`
- `any`, which takes the value as it is
- slices and string-keyed maps of all of the above, nested to any depth

`DecodeValue` does the same for a `reflect.Type`, and `Supports` reports
whether a type can be decoded.

### The rules

A single value decodes exactly as its text would parse. The value is turned
into text, and the text is parsed as the target type:

| Value | Target | Result |
|---|---|---|
| `8080`, `"8080"`, `8080.0` | `int` | `8080` |
| `"0x1F"` | `int` | `31` |
| `80.5`, `"http"`, `true` | `int` | error: must be an integer |
| `300` | `int8` | error: out of range for int8 |
| `"true"`, `"F"`, `1` | `bool` | `true`, `false`, `true` |
| `8080`, `1.5`, `true` | `string` | `"8080"`, `"1.5"`, `"true"` |
| `"1m30s"` | `time.Duration` | `1m30s` |
| `90` | `time.Duration` | error: must be a duration like "30s" or "5m" |

Nothing is guessed and nothing is silently dropped: a value that does not fit
is an error, never a zero. Lists and maps are all or nothing, and the error
says where it went wrong:

```go
_, err := codec.Decode[[]int]([]any{1, "x", 3}) // index 1: must be an integer
```

Errors wrap their cause, so `errors.Is(err, strconv.ErrRange)` works, as do
`codec.ErrNoValue` for a nil value and `codec.ErrUnsupported` for a type
`Decode` cannot produce, such as a struct.

Decoded values share no storage with their source, except for values taken as
`any`. `SharesStorage` reports whether that applies to a type, for callers that
need to copy the source first.

## Parsing and formatting text

A `Codec` parses and formats the text of one single value of a type that is
known only at run time. `For` finds the codec of a type:

```go
c, ok := codec.For(reflect.TypeFor[time.Duration]())

v, err := c.Parse("90s") // a reflect.Value holding 1m30s
text := c.Format(v)      // "1m30s"
name := c.TypeName       // "duration"
```

`Text` goes the other way for a value of any type, giving the text that a codec
would parse: `codec.Text(8080.0)` is `"8080"`.

## License

BSD 3-Clause. See [LICENSE](LICENSE). Parts of this package derive from
[spf13/pflag](https://github.com/spf13/pflag) and the Go standard library's
`flag` package.
