package main

import (
	"fmt"
	"net"
	"sync"
)

func workers(jobs chan int, wg *sync.WaitGroup) {
	for j := range jobs {
		address := fmt.Sprintf("scanme.nmap.org:%d", j)
		conn, err := net.Dial("tcp", address)
		if err == nil {
			conn.Close()
			fmt.Printf("%d open\n", j)
		}
		wg.Done()
	}
}

func main() {
	var wg sync.WaitGroup
	jobs := make(chan int, 100)
	for i := 1; i < cap(jobs); i++ {
		go workers(jobs, &wg)
	}

	for i := 1; i < 1024; i++ {
		wg.Add(1)
		jobs <- i
	}
	wg.Wait()

}
