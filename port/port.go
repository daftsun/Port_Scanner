package port

import (
	"net"
	"strconv"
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
