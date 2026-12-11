package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
)

func workers(jobs, results chan int, wg *sync.WaitGroup) {
	for j := range jobs {
		address := fmt.Sprintf("localhost:%d", j)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			results <- 0

			fmt.Printf("%d open\n", j)
		}
		conn.Close()
		results <- j
		wg.Done()
	}
}

func main() {
	var wg sync.WaitGroup
	jobs := make(chan int, 600)
	results := make(chan int)
	var openports []int

	for i := 0; i < cap(jobs); i++ {
		go workers(jobs, results, &wg)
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

	wg.Wait()

}
