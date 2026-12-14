package main

import "github.com/mrzizik/gopulse/internal/loader"

func main() {
	v, _ := loader.Load()
	println("Config", v.Workers)
	println("GoPulse initalized")
}
