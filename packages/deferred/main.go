// Package main registers a view whose implementation is loaded on first use.
package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func main() { Private.Set("deferred", true) }
