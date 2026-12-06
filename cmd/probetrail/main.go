package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("probetrail v0.1.0-dev")
		return
	}
	fmt.Println("ProbeTrail - Linux Hardware Lifecycle & Diagnostics Platform")
}
