package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type statsResp struct {
	Requests      int64 `json:"requests"`
	Keys          int   `json:"keys"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

func main() {
	const (
		goroutines = 50
		perWorker  = 20
	)

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				body := fmt.Sprintf(`{"key":"g%d_k%d","value":"v%d"}`, id, i, i)
				resp, err := http.Post("http://localhost:8080/data", "application/json", bytes.NewBufferString(body))
				if err != nil {
					fmt.Printf("post error: %v\n", err)
					return
				}
				_ = resp.Body.Close()
			}
		}(g)
	}

	wg.Wait()

	sent := goroutines * perWorker
	resp, err := http.Get("http://localhost:8080/stats")
	if err != nil {
		fmt.Printf("stats error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var st statsResp
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		fmt.Printf("decode error: %v\n", err)
		return
	}

	fmt.Printf("Requests sent:  %d\n", sent)
	fmt.Printf("/stats reports: %d (keys: %d, uptime: %ds)\n", st.Requests, st.Keys, st.UptimeSeconds)
}
