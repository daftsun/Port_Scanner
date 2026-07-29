package main

import (
	"fmt"

	"github.com/daftsun/port_scanner/port"
)

func main() {
	fmt.Println("Port Scanning")
	results := port.WideScan("tcp", "localhost", 49152)
	for _, result := range results {
		if result.State == "Open" {
			fmt.Println(result)
		}
	}
}
