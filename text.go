// Copyright 2026 The naja-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codec

import (
	"encoding"
	"fmt"
	"reflect"
	"strconv"
)

// Text returns the text of a single value, in the form that the Codec of a
// matching type parses. It reports false for nil, for a nil pointer, and for a
// list, a map or anything else that has no text form.
//
// In order of precedence:
//
//   - a string or a []byte is its own text
//   - an encoding.TextMarshaler is the text it marshals to, so a time.Time is
//     formatted as RFC 3339
//   - a fmt.Stringer is its String, so a time.Duration reads "1m30s"
//   - a bool, a number or a string of a named type is formatted by its kind.
//     Floats are written without an exponent, so that the 1000000.0 of a JSON
//     decoder still parses as an integer
func Text(value any) (string, bool) {
	if value == nil {
		return "", false
	}
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return "", false
	}

	switch value := value.(type) {
	case string:
		return value, true
	case []byte:
		return string(value), true
	case encoding.TextMarshaler:
		if text, err := value.MarshalText(); err == nil {
			return string(text), true
		}
	case fmt.Stringer:
		return value.String(), true
	}

	switch v.Kind() {
	case reflect.String:
		return v.String(), true
	case reflect.Bool:
		return strconv.FormatBool(v.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10), true
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, v.Type().Bits()), true
	case reflect.Complex64, reflect.Complex128:
		return strconv.FormatComplex(v.Complex(), 'g', -1, v.Type().Bits()), true
	}
	return "", false
}
