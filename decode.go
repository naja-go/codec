// Copyright 2026 The naja-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codec

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"
)

var (
	// ErrUnsupported is wrapped by the error Decode returns for a type it
	// cannot produce, such as a struct that has no text form.
	ErrUnsupported = errors.New("unsupported type")

	// ErrNoValue is wrapped by the error Decode returns for a nil value or a
	// nil pointer, also as an element of a list or map, that is decoded to
	// anything but any.
	ErrNoValue = errors.New("no value")
)

// Decode converts a loosely typed value, as a config file decoder or an
// environment variable gives it, to a T.
//
// T may be:
//
//   - any type that For has a Codec for: bools, strings, integers, floats and
//     complex numbers, including named types such as `type Port uint16`;
//     time.Duration, time.Time, net.IP, net.IPMask and net.IPNet; and types
//     that implement encoding.TextUnmarshaler
//   - any, which takes the value as it is
//   - a slice of, or a map with string keys of, any of the above, nested to
//     any depth
//
// A single value decodes exactly as its text would parse: v is turned into
// text by Text and that text is parsed by T's Codec. So the string "8080", the
// integer 8080 and the float 8080.0 of a JSON decoder all decode to the int
// 8080, while 80.5 and "http" do not. A value that already is a T is taken
// as it is.
//
// A slice is decoded from a slice or an array, element by element, and a map
// from a map with string keys, entry by entry. They are all or nothing: one
// element that cannot be decoded is an error. A slice of bytes is also
// decoded from a string, as the bytes of that string.
//
// The result shares no storage with v, except where the value is taken as
// any: those are handed out as they are, not copied. SharesStorage reports
// whether that applies to a type.
func Decode[T any](v any) (T, error) {
	var zero T

	// A value of a builtin type that already is a T needs no reflection.
	switch any(zero).(type) {
	case bool, string,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, uintptr,
		float32, float64, complex64, complex128:
		if out, ok := v.(T); ok {
			return out, nil
		}
	}

	rv, err := DecodeValue(v, reflect.TypeFor[T]())
	if err != nil {
		return zero, err
	}
	out, _ := rv.Interface().(T)
	return out, nil
}

// DecodeValue is Decode for a type that is only known at run time. The
// returned Value has type t.
func DecodeValue(v any, t reflect.Type) (reflect.Value, error) {
	d, err := decoderFor(t)
	if err != nil {
		return reflect.Value{}, err
	}
	return d.decode(v)
}

// Supports reports whether Decode can produce a t.
func Supports(t reflect.Type) bool {
	_, err := decoderFor(t)
	return err == nil
}

// SharesStorage reports whether a value decoded to t can share storage with
// the value it was decoded from. That is the case when t is any, or a slice
// or map that holds values of type any at some depth: those values are taken
// as they are, not copied. A caller that must not hand its own storage out,
// or have it changed, copies the value before decoding it to such a type.
//
// It reports false for every other type, including one Decode does not
// support.
func SharesStorage(t reflect.Type) bool {
	d, _ := decoderFor(t)
	return d.shares
}

// A decoder converts a value to one fixed type.
type decoder struct {
	decode func(v any) (reflect.Value, error)

	// shares is set if the decoded value can share storage with v.
	shares bool
}

type cachedDecoder struct {
	decoder
	err error
}

// decoders caches the decoder of every type asked for, as building one looks
// up codecs and allocates closures.
var decoders sync.Map // reflect.Type -> cachedDecoder

func decoderFor(t reflect.Type) (decoder, error) {
	if cached, ok := decoders.Load(t); ok {
		c := cached.(cachedDecoder)
		return c.decoder, c.err
	}
	d, err := buildDecoder(t, map[reflect.Type]bool{})
	decoders.Store(t, cachedDecoder{decoder: d, err: err})
	return d, err
}

// buildDecoder builds the decoder for t. The "building" param holds the slice and map
// types on the way down to t, so that a type that contains itself, such as
// `type Tree []Tree`, is reported as unsupported instead of recursing forever.
func buildDecoder(t reflect.Type, building map[reflect.Type]bool) (decoder, error) {
	if t.Kind() == reflect.Interface {
		if t.NumMethod() != 0 {
			return decoder{}, unsupported(t)
		}
		return decoder{decode: decodeAny(t), shares: true}, nil
	}
	if c, ok := For(t); ok {
		return decoder{decode: decodeScalar(t, c)}, nil
	}

	if t.Kind() != reflect.Slice && t.Kind() != reflect.Map {
		return decoder{}, unsupported(t)
	}
	if t.Kind() == reflect.Map && t.Key().Kind() != reflect.String {
		return decoder{}, unsupported(t)
	}
	if building[t] {
		return decoder{}, unsupported(t)
	}
	building[t] = true
	defer delete(building, t)

	elem, err := buildDecoder(t.Elem(), building)
	if err != nil {
		return decoder{}, err
	}
	if t.Kind() == reflect.Slice {
		return decoder{decode: decodeSlice(t, elem.decode), shares: elem.shares}, nil
	}
	return decoder{decode: decodeMap(t, elem.decode), shares: elem.shares}, nil
}

func unsupported(t reflect.Type) error {
	return fmt.Errorf("%w %s", ErrUnsupported, t)
}

func mismatch(v any, t reflect.Type) error {
	return fmt.Errorf("cannot convert a value of type %T to %s", v, t)
}

// decodeAny takes the value as it is.
func decodeAny(t reflect.Type) func(v any) (reflect.Value, error) {
	return func(v any) (reflect.Value, error) {
		out := reflect.New(t).Elem()
		if v != nil {
			out.Set(reflect.ValueOf(v))
		}
		return out, nil
	}
}

// decodeScalar decodes a single value through its text.
func decodeScalar(t reflect.Type, c Codec) func(v any) (reflect.Value, error) {
	// Values of these types hold no storage that could be shared, so one
	// that is already a t is used directly.
	direct := t == reflect.TypeFor[time.Time]()
	switch t.Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		direct = true
	}

	return func(v any) (reflect.Value, error) {
		if v == nil {
			return reflect.Value{}, ErrNoValue
		}

		src := reflect.ValueOf(v)
		if src.Kind() == reflect.Pointer && src.IsNil() {
			return reflect.Value{}, ErrNoValue
		}
		if src.Type() == t {
			if direct {
				return src, nil
			}
			// The codec's own text form is a copy that always parses back.
			return c.Parse(c.Format(src))
		}

		text, ok := Text(v)
		if !ok {
			return reflect.Value{}, mismatch(v, t)
		}
		return c.Parse(text)
	}
}

// decodeSlice decodes a slice or an array element by element.
func decodeSlice(t reflect.Type, elem func(v any) (reflect.Value, error)) func(v any) (reflect.Value, error) {
	isBytes := t.Elem().Kind() == reflect.Uint8

	return func(v any) (reflect.Value, error) {
		if v == nil {
			return reflect.Value{}, ErrNoValue
		}
		src := reflect.ValueOf(v)

		if isBytes {
			out := reflect.New(t).Elem()
			switch {
			case src.Kind() == reflect.String:
				out.SetBytes([]byte(src.String()))
				return out, nil
			case src.Kind() == reflect.Slice && src.Type().Elem().Kind() == reflect.Uint8:
				out.SetBytes(bytes.Clone(src.Bytes()))
				return out, nil
			}
		}

		if src.Kind() != reflect.Slice && src.Kind() != reflect.Array {
			return reflect.Value{}, mismatch(v, t)
		}
		out := reflect.MakeSlice(t, src.Len(), src.Len())
		for i := range src.Len() {
			el, err := elem(src.Index(i).Interface())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("index %d: %w", i, err)
			}
			out.Index(i).Set(el)
		}
		return out, nil
	}
}

// decodeMap decodes a map with string keys entry by entry.
func decodeMap(t reflect.Type, elem func(v any) (reflect.Value, error)) func(v any) (reflect.Value, error) {
	return func(v any) (reflect.Value, error) {
		if v == nil {
			return reflect.Value{}, ErrNoValue
		}
		src := reflect.ValueOf(v)
		if src.Kind() != reflect.Map {
			return reflect.Value{}, mismatch(v, t)
		}

		out := reflect.MakeMapWithSize(t, src.Len())
		for iter := src.MapRange(); iter.Next(); {
			// Some decoders give maps keyed by any.
			key := iter.Key()
			if key.Kind() == reflect.Interface {
				key = key.Elem()
			}
			if key.Kind() != reflect.String {
				return reflect.Value{}, mismatch(v, t)
			}

			el, err := elem(iter.Value().Interface())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("key %q: %w", key.String(), err)
			}
			out.SetMapIndex(reflect.ValueOf(key.String()).Convert(t.Key()), el)
		}
		return out, nil
	}
}
