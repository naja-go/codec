// Copyright 2026 The naja-go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package codec_test

import (
	"fmt"
	"reflect"
	"time"

	"github.com/naja-go/codec"
)

func ExampleDecode() {
	// What a JSON or YAML decoder gives for a config file.
	config := map[string]any{
		"port":    8080.0,
		"timeout": "1m30s",
		"hosts":   []any{"a.example.com", "b.example.com"},
		"limits":  map[string]any{"cpu": 2, "memory": "512"},
	}

	port, _ := codec.Decode[uint16](config["port"])
	timeout, _ := codec.Decode[time.Duration](config["timeout"])
	hosts, _ := codec.Decode[[]string](config["hosts"])
	limits, _ := codec.Decode[map[string]int](config["limits"])
	fmt.Println(port, timeout, hosts, limits)

	_, err := codec.Decode[uint16](config["timeout"])
	fmt.Println(err)

	// Output:
	// 8080 1m30s [a.example.com b.example.com] map[cpu:2 memory:512]
	// must be a non-negative integer
}

func ExampleFor() {
	c, _ := codec.For(reflect.TypeFor[time.Duration]())

	v, _ := c.Parse("90s")
	fmt.Println(c.TypeName, c.Format(v))

	_, err := c.Parse("soon")
	fmt.Println(err)

	// Output:
	// duration 1m30s
	// must be a duration like "30s" or "5m"
}

func ExampleText() {
	for _, value := range []any{8080.0, true, 90 * time.Second, []any{1, 2}} {
		text, ok := codec.Text(value)
		fmt.Printf("%q %v\n", text, ok)
	}

	// Output:
	// "8080" true
	// "true" true
	// "1m30s" true
	// "" false
}
