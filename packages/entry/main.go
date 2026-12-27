package main

import . "github.com/nsgo-dev/nsgo-wow/packages/native"

func main() {
	World.Get("NSGoWoW").Get("start").Invoke(Config(), Private, Program())
}
