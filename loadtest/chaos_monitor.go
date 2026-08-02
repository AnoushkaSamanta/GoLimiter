package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	client := &http.Client{
		Timeout: 500 * time.Millisecond,
	}

	fmt.Println("Starting continuous monitoring...")
	
	failing := false
	var failStart time.Time

	for {
		req, _ := http.NewRequest("GET", "http://localhost:8080/api/v1/users", nil)
		req.Header.Set("X-API-Key", "chaos-user")
		
		resp, err := client.Do(req)
		
		if err != nil || resp.StatusCode >= 500 {
			if !failing {
				failing = true
				failStart = time.Now()
				fmt.Printf("[%s] ERROR DETECTED! Failover started...\n", failStart.Format(time.RFC3339Nano))
			}
		} else {
			if failing {
				failing = false
				recovered := time.Now()
				duration := recovered.Sub(failStart)
				fmt.Printf("[%s] RECOVERED! Gateway is serving requests again.\n", recovered.Format(time.RFC3339Nano))
				fmt.Printf("Total Failover Gap: %v\n", duration)
				return // we captured the gap, exit
			}
		}
		
		if resp != nil {
			resp.Body.Close()
		}
		
		time.Sleep(10 * time.Millisecond)
	}
}
