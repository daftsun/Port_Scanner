package port

import (
	"net"
	"strconv"
	"sync"
	"time"
)

type ScanResult struct {
	Port, State string
}

func ScanPort(protocol, hostname string, port int) ScanResult {
	result := ScanResult{Port: strconv.Itoa(port) + string("/") + protocol, State: "Closed"}
	address := hostname + ":" + strconv.Itoa(port)
	conn, err := net.DialTimeout(protocol, address, 60*time.Second)
	if err != nil {
		return result
	}
	defer conn.Close()
	result.State = "Open"
	return result
}

func WideScan(protocol, hostname string, port_limit int) []ScanResult {
	var results []ScanResult

	for i := 0; i <= port_limit; i++ {
		results = append(results, ScanPort(protocol, hostname, i))
	}

	return results
}

func ParallelScanPort(protocol, hostname string, port int, results chan<- ScanResult, wg *sync.WaitGroup) {
	defer wg.Done()

	result := ScanResult{Port: strconv.Itoa(port) + string("/") + protocol, State: "Closed"}
	address := hostname + ":" + strconv.Itoa(port)
	conn, err := net.DialTimeout(protocol, address, 60*time.Second)
	if err != nil {
		results <- result
		return
	}
	defer conn.Close()
	result.State = "Open"
	results <- result
}

func ParallelWideScan(protocol, hostname string, port_limit int) []ScanResult {
	var wg sync.WaitGroup

	results := make(chan ScanResult, port_limit+1)

	for i := 0; i <= port_limit; i++ {
		wg.Add(1)
		go ParallelScanPort(protocol, hostname, i, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var scannedResults []ScanResult
	for res := range results {
		scannedResults = append(scannedResults, res)
	}

	return scannedResults
}
