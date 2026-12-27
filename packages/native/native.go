// Package native declares the Go intrinsics for the WoW UI adapter compiler.
// Values from restricted game APIs must go directly to native widgets.
package native

type V struct{}

var World, Private V
var Name string

func Table() V                                  { panic("client only") }
func VM() V                                     { panic("runtime only") }
func Program() V                                { panic("entry only") }
func Config() V                                 { panic("entry only") }
func Call(name string, args ...any) V           { panic("client only") }
func Nth(n int, call V) V                       { panic("client only") }
func Number(value any) float64                  { panic("client only") }
func Text(value any) string                     { panic("client only") }
func Format(pattern string, args ...any) string { panic("client only") }
func Cat(parts ...any) string                   { panic("client only") }
func Wrap(value any) V                          { panic("client only") }
func (v V) Get(key any) V                       { panic("client only") }
func (v V) Set(key, value any)                  { panic("client only") }
func (v V) Has() bool                           { panic("client only") }
func (v V) Invoke(args ...any) V                { panic("client only") }
func (v V) Do(method string, args ...any) V     { panic("client only") }

// L looks up a literal key in the current add-on's localized catalog.
func L(key string) string { panic("client only") }

// ResultsN reads the first N return values from one Call or Do in a short declaration.
func Results2(call V) (V, V)                                { panic("client only") }
func Results3(call V) (V, V, V)                             { panic("client only") }
func Results4(call V) (V, V, V, V)                          { panic("client only") }
func Results8(call V) (V, V, V, V, V, V, V, V)              { panic("client only") }
func Results9(call V) (V, V, V, V, V, V, V, V, V)           { panic("client only") }
func Results12(call V) (V, V, V, V, V, V, V, V, V, V, V, V) { panic("client only") }
