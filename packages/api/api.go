// Package api is the checked boundary between VM code and the WoW host.
package api

func On(event string, handler func()) { panic("client only") }
func Slash(handler func(string))      { panic("client only") }
func Print(message string)            { panic("client only") }
func Combat() bool                    { panic("client only") }
func Action(action, arg string)       { panic("client only") }
func Count(metric string) int         { panic("client only") }
func Itoa(n int) string               { panic("client only") }

// Notify prints one entry from this add-on's message catalog.
func Notify(key string) { panic("client only") }
