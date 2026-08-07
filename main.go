package main

import (
	"fmt"
	"time"

	"github.com/daftsun/port_scanner/port"
)

func main() {
	fmt.Println("Port Scanning")
	start := time.Now()
	port.WideScan("tcp", "localhost", 49152)
	elapsed := time.Since(start)
	fmt.Printf("Serial Run took: %s seconds\n", elapsed)

	start = time.Now()
	port.ParallelWideScan("tcp", "localhost", 49152)
	elapsed = time.Since(start)
	fmt.Printf("Parallel Run took: %s seconds\n", elapsed)
}
