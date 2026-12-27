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

// Signal delivers a lifecycle event to a module's native view.
func Signal(task string) { panic("client only") }

// Panel registers the standard slash command for a module with modes.
// Modules using only Panel and RefreshOn retain no VM callback state.
func Panel() { panic("client only") }

// RefreshOn subscribes only while the module's panel is visible.
func RefreshOn(event string) { panic("client only") }
