// Copyright 2026 The naja-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codec

import (
	"errors"
	"math/big"
	"net"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type (
	port  uint16
	level string
	tree  []tree
)

// decodes checks that v decodes to want, as the type of want.
func decodes[T any](t *testing.T, v any, want T) {
	t.Helper()
	got, err := Decode[T](v)
	if err != nil {
		t.Errorf("Decode[%s](%#v): %v", reflect.TypeFor[T](), v, err)
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Decode[%s](%#v) = %#v, want %#v", reflect.TypeFor[T](), v, got, want)
	}
}

// fails checks that v does not decode to a T, with an error that contains msg.
func fails[T any](t *testing.T, v any, msg string) {
	t.Helper()
	_ = failure[T](t, v, msg)
}

// failure is fails, returning the error for further checks.
func failure[T any](t *testing.T, v any, msg string) error {
	t.Helper()
	got, err := Decode[T](v)
	if err == nil {
		t.Errorf("Decode[%s](%#v) = %#v, want an error", reflect.TypeFor[T](), v, got)
		return nil
	}
	if !strings.Contains(err.Error(), msg) {
		t.Errorf("Decode[%s](%#v) error = %q, want it to contain %q", reflect.TypeFor[T](), v, err, msg)
	}
	if !reflect.ValueOf(&got).Elem().IsZero() {
		t.Errorf("Decode[%s](%#v) = %#v with an error, want the zero value", reflect.TypeFor[T](), v, got)
	}
	return err
}

func TestDecodeScalars(t *testing.T) {
	// Integers, from every form a decoder gives a number in.
	decodes(t, 8080, 8080)
	decodes(t, "8080", 8080)
	decodes(t, 8080.0, 8080)
	decodes(t, int64(8080), 8080)
	decodes(t, uint8(80), 80)
	decodes(t, "0x1F", 31)
	decodes(t, float64(1000000), int64(1000000))
	decodes(t, 8080, port(8080))
	decodes(t, "8080", port(8080))
	decodes(t, port(8080), 8080)
	decodes(t, uint64(1<<63), uint64(1<<63))

	fails[int](t, 80.5, "must be an integer")
	fails[int](t, "http", "must be an integer")
	fails[int](t, true, "must be an integer")
	fails[int](t, "", "must be an integer")
	fails[uint](t, -1, "must be a non-negative integer")
	if err := failure[int8](t, 300, "out of range for int8"); !errors.Is(err, strconv.ErrRange) {
		t.Errorf("out of range error = %v, want it to wrap strconv.ErrRange", err)
	}
	fails[port](t, 70000, "out of range")

	// Floats.
	decodes(t, 1.5, 1.5)
	decodes(t, "1.5", 1.5)
	decodes(t, 2, 2.0)
	decodes(t, float32(0.25), 0.25)
	decodes(t, 1.5, float32(1.5))
	fails[float64](t, "fast", "must be a number")

	// Bools.
	decodes(t, true, true)
	decodes(t, "true", true)
	decodes(t, "F", false)
	decodes(t, 1, true)
	fails[bool](t, "yes", "must be true or false")
	fails[bool](t, 2, "must be true or false")

	// Strings.
	decodes(t, "text", "text")
	decodes(t, []byte("text"), "text")
	decodes(t, 8080, "8080")
	decodes(t, 1.5, "1.5")
	decodes(t, true, "true")
	decodes(t, "debug", level("debug"))
	decodes(t, level("debug"), "debug")
	decodes(t, 90*time.Second, "1m30s")
}

func TestDecodeStandardLibraryTypes(t *testing.T) {
	decodes(t, "1m30s", 90*time.Second)
	decodes(t, 90*time.Second, 90*time.Second)
	fails[time.Duration](t, 90, `must be a duration like "30s" or "5m"`)
	fails[time.Duration](t, "2d", "must be a duration")

	at := time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC)
	decodes(t, "2026-11-18T10:00:00Z", at)
	decodes(t, at, at)
	fails[time.Time](t, "yesterday", "cannot parse")
	fails[time.Time](t, 1795000000, "cannot parse")

	decodes(t, "10.0.0.1", net.ParseIP("10.0.0.1"))
	decodes(t, net.ParseIP("10.0.0.1"), net.ParseIP("10.0.0.1"))
	fails[net.IP](t, "localhost", "invalid IP address")

	_, cidr, _ := net.ParseCIDR("10.0.0.0/8")
	decodes(t, "10.0.0.0/8", *cidr)
	decodes(t, *cidr, *cidr)
	decodes(t, "ffffff00", net.IPv4Mask(255, 255, 255, 0))

	n, _ := new(big.Int).SetString("12345678901234567890", 10)
	decodes(t, "12345678901234567890", n)
	decodes(t, n, n)
	fails[*big.Int](t, (*big.Int)(nil), "no value")
	fails[int](t, (*big.Int)(nil), "no value")
}

func TestDecodeSlices(t *testing.T) {
	decodes(t, []any{1, "2", 3.0}, []int{1, 2, 3})
	decodes(t, []int{1, 2}, []int{1, 2})
	decodes(t, []int{1, 2}, []string{"1", "2"})
	decodes(t, [2]string{"a", "b"}, []string{"a", "b"})
	decodes(t, []any{"1s", "2m"}, []time.Duration{time.Second, 2 * time.Minute})
	decodes(t, []any{"10.0.0.1"}, []net.IP{net.ParseIP("10.0.0.1")})
	decodes(t, []any{80, 443}, []port{80, 443})
	decodes(t, []any{[]any{1}, []any{2, 3}}, [][]int{{1}, {2, 3}})
	decodes(t, []any{}, []int{})
	decodes(t, []any{1, "a", nil}, []any{1, "a", nil})

	fails[[]int](t, []any{1, "x", 3}, "index 1: must be an integer")
	fails[[]int](t, []any{1, nil}, "index 1: no value")
	fails[[]int](t, "1,2,3", "cannot convert a value of type string to []int")
	fails[[]int](t, 1, "cannot convert a value of type int to []int")
	fails[[][]int](t, []any{[]any{1}, []any{"x"}}, "index 1: index 0: must be an integer")

	// Bytes are also the bytes of a string.
	decodes(t, "hi", []byte("hi"))
	decodes(t, []byte("hi"), []byte("hi"))
	decodes(t, []any{104, 105}, []byte("hi"))
}

func TestDecodeMaps(t *testing.T) {
	decodes(t, map[string]any{"a": 1, "b": "2"}, map[string]int{"a": 1, "b": 2})
	decodes(t, map[string]int{"a": 1}, map[string]string{"a": "1"})
	decodes(t, map[any]any{"a": 1}, map[string]int{"a": 1})
	decodes(t, map[string]any{"debug": true}, map[level]bool{"debug": true})
	decodes(t, map[string]any{"a": []any{1, 2}}, map[string][]int{"a": {1, 2}})
	decodes(t, map[string]any{"a": map[string]any{"b": "1s"}}, map[string]map[string]time.Duration{"a": {"b": time.Second}})
	decodes(t, map[string]any{}, map[string]int{})
	decodes(t, map[string]any{"a": 1, "b": nil}, map[string]any{"a": 1, "b": nil})

	fails[map[string]int](t, map[string]any{"a": 1, "b": "x"}, `key "b": must be an integer`)
	fails[map[string]int](t, map[any]any{1: 1}, "cannot convert")
	fails[map[string]int](t, []any{1}, "cannot convert a value of type []interface {} to map[string]int")
}

func TestDecodeAny(t *testing.T) {
	decodes[any](t, 1, 1)
	decodes[any](t, nil, nil)
	decodes[any](t, []any{1}, []any{1})
}

func TestDecodeNoValue(t *testing.T) {
	for _, err := range []error{
		failure[int](t, nil, "no value"),
		failure[string](t, nil, "no value"),
		failure[[]int](t, nil, "no value"),
		failure[map[string]int](t, nil, "no value"),
		failure[time.Time](t, nil, "no value"),
	} {
		if !errors.Is(err, ErrNoValue) {
			t.Errorf("error = %v, want it to wrap ErrNoValue", err)
		}
	}
}

func TestDecodeUnsupported(t *testing.T) {
	type conf struct{ Port int }

	for _, err := range []error{
		failure[conf](t, map[string]any{"Port": 1}, "unsupported type"),
		failure[*int](t, 1, "unsupported type *int"),
		failure[[]conf](t, []any{}, "unsupported type"),
		failure[map[int]string](t, map[int]string{}, "unsupported type map[int]string"),
		failure[error](t, "x", "unsupported type error"),
		failure[chan int](t, nil, "unsupported type chan int"),
		failure[tree](t, []any{}, "unsupported type"),
	} {
		if !errors.Is(err, ErrUnsupported) {
			t.Errorf("error = %v, want it to wrap ErrUnsupported", err)
		}
	}

	if Supports(reflect.TypeFor[conf]()) || Supports(reflect.TypeFor[tree]()) {
		t.Error("Supports reports a struct or a self-containing type as supported")
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[any](), reflect.TypeFor[[]port](),
		reflect.TypeFor[map[string][]time.Time](), reflect.TypeFor[*big.Int](),
	} {
		if !Supports(typ) {
			t.Errorf("Supports(%s) = false", typ)
		}
	}
}

// Decoded values must not share storage with their source.
func TestDecodeDoesNotAlias(t *testing.T) {
	ints := []int{1, 2}
	got, _ := Decode[[]int](ints)
	got[0] = 9

	raw := []byte("hi")
	gotBytes, _ := Decode[[]byte](raw)
	gotBytes[0] = 'x'

	ip := net.ParseIP("10.0.0.1")
	gotIP, _ := Decode[net.IP](ip)
	gotIP[len(gotIP)-1] = 9

	n := big.NewInt(1)
	gotN, _ := Decode[*big.Int](n)
	gotN.SetInt64(9)

	nested := map[string][]string{"a": {"x"}}
	gotNested, _ := Decode[map[string][]string](nested)
	gotNested["a"][0] = "changed"

	if ints[0] != 1 || raw[0] != 'h' || !ip.Equal(net.ParseIP("10.0.0.1")) || n.Int64() != 1 || nested["a"][0] != "x" {
		t.Errorf("a decoded value shares storage with its source: %v %q %v %v %v", ints, raw, ip, n, nested)
	}
}

func TestSharesStorage(t *testing.T) {
	type conf struct{ Port int }

	for typ, want := range map[reflect.Type]bool{
		reflect.TypeFor[any]():                        true,
		reflect.TypeFor[[]any]():                      true,
		reflect.TypeFor[map[string]any]():             true,
		reflect.TypeFor[map[string][]any]():           true,
		reflect.TypeFor[[]map[string][]any]():         true,
		reflect.TypeFor[int]():                        false,
		reflect.TypeFor[string]():                     false,
		reflect.TypeFor[[]byte]():                     false,
		reflect.TypeFor[net.IP]():                     false,
		reflect.TypeFor[*big.Int]():                   false,
		reflect.TypeFor[[]port]():                     false,
		reflect.TypeFor[map[string][]time.Duration](): false,

		// Types that are not supported share nothing, as nothing is decoded.
		reflect.TypeFor[conf]():          false,
		reflect.TypeFor[tree]():          false,
		reflect.TypeFor[error]():         false,
		reflect.TypeFor[map[int]any]():   false,
		reflect.TypeFor[[]map[int]any](): false,
	} {
		if got := SharesStorage(typ); got != want {
			t.Errorf("SharesStorage(%s) = %v, want %v", typ, got, want)
		}
	}

	// What SharesStorage reports is what Decode does.
	src := []any{[]any{"a"}}
	shared, _ := Decode[[]any](src)
	shared[0].([]any)[0] = "changed"
	if src[0].([]any)[0] != "changed" {
		t.Error("Decode[[]any] copied a value it is documented to take as it is")
	}
}

func TestDecodeValue(t *testing.T) {
	v, err := DecodeValue("8080", reflect.TypeFor[port]())
	if err != nil || v.Type() != reflect.TypeFor[port]() || v.Uint() != 8080 {
		t.Errorf("DecodeValue = %v, %v", v, err)
	}
	if _, err := DecodeValue(1, reflect.TypeFor[struct{}]()); !errors.Is(err, ErrUnsupported) {
		t.Errorf("DecodeValue to a struct = %v", err)
	}
}

type celsius float64

func (c celsius) String() string { return strconv.FormatFloat(float64(c), 'f', 1, 64) + "°C" }

func TestText(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{"text", "text"},
		{[]byte("text"), "text"},
		{level("debug"), "debug"},
		{true, "true"},
		{-7, "-7"},
		{int8(-8), "-8"},
		{port(8080), "8080"},
		{uint64(1 << 63), "9223372036854775808"},
		{1.5, "1.5"},
		{float64(1000000), "1000000"},
		{float32(0.1), "0.1"},
		{1e21, "1000000000000000000000"},
		{complex(1, 2), "(1+2i)"},
		{90 * time.Second, "1m30s"},
		{time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC), "2026-11-18T10:00:00Z"},
		{net.ParseIP("10.0.0.1"), "10.0.0.1"},
		{big.NewInt(42), "42"},
		{celsius(21.5), "21.5°C"},
	}
	for _, test := range tests {
		if got, ok := Text(test.value); !ok || got != test.want {
			t.Errorf("Text(%#v) = %q, %v, want %q", test.value, got, ok, test.want)
		}
	}

	for _, value := range []any{nil, (*big.Int)(nil), []int{1}, []any{}, map[string]any{}, struct{}{}, make(chan int)} {
		if got, ok := Text(value); ok {
			t.Errorf("Text(%#v) = %q, want no text", value, got)
		}
	}
}
