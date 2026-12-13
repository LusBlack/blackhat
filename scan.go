package main

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

func parsePorts(s string) ([]int, error) {
	var ports []int

	for _, item := range strings.Split(s, ",") {
		item = strings.TrimSpace(item)
		startStr, endStr, isRange := strings.Cut(item, "-")

		start, err := strconv.Atoi(startStr)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q", item)
		}

		end := start
		if isRange {
			end, err = strconv.Atoi(endStr)
			if err != nil {
				return nil, fmt.Errorf("invalid range %q", item)
			}
		}

		if start < 1 || end > 65535 || start > end {
			return nil, fmt.Errorf("port out of range or backwards: %q", item)
		}

		for p := start; p <= end; p++ {
			ports = append(ports, p)
		}
	}
	return ports, nil
}

func workers(jobs, results chan int) {
	for j := range jobs {
		address := fmt.Sprintf("localhost:%d", j)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			results <- 0
			continue
		}
		conn.Close()
		results <- j
	}
}

func main() {

	jobs := make(chan int, 600)
	results := make(chan int)
	var openports []int

	for i := 0; i < cap(jobs); i++ {
		go workers(jobs, results)
	}

	go func() {
		for i := 1; i <= 1024; i++ {
			jobs <- i
		}
	}()

	for i := 1; i < 1024; i++ {
		port := <-results
		if port != 0 {
			openports = append(openports, port)
		}
	}

	close(jobs)
	close(results)
	sort.Ints(openports)
	for _, port := range openports {
		fmt.Printf("%d open\n", port)
	}

}
