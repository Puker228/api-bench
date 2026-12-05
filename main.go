package main

import (
	"flag"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type headerFlags []string

func (h *headerFlags) String() string {
	return strings.Join(*h, ", ")
}

func (h *headerFlags) Set(value string) error {
	*h = append(*h, value)
	return nil
}

type stats struct {
	mu        sync.Mutex
	durations []time.Duration
	failed    int
}

func (s *stats) record(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.durations = append(s.durations, d)
}

func (s *stats) fail() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failed++
}

func apiReq(method, api string, headers headerFlags, client *http.Client, wg *sync.WaitGroup, s *stats) {
	defer wg.Done()

	req, err := http.NewRequest(method, api, nil)
	if err != nil {
		fmt.Println("error:", err)
		s.fail()
		return
	}

	for _, h := range headers {
		key, value, ok := strings.Cut(h, ":")
		if !ok {
			fmt.Println(`invalid header (expected "Key: Value"):`, h)
			continue
		}
		req.Header.Add(strings.TrimSpace(key), strings.TrimSpace(value))
	}

	start := time.Now()
	resp, err := client.Do(req)
	s.record(time.Since(start))
	if err != nil {
		fmt.Println("error:", err)
		s.fail()
		return
	}
	defer resp.Body.Close()
}

func main() {
	api := flag.String("api", "http://example.com", "API URL to send requests to")
	method := flag.String("method", "GET", "HTTP method to use")
	n := flag.Int("n", 1000, "Number of requests to send")
	var headers headerFlags
	flag.Var(&headers, "header", `Header to add, format "Key: Value" (repeatable)`)
	flag.Var(&headers, "H", `Header to add, format "Key: Value" (repeatable, alias for -header)`)

	flag.Parse()

	client := &http.Client{}
	s := &stats{}

	var wg sync.WaitGroup

	start := time.Now()
	for range *n {
		wg.Add(1)
		go apiReq(*method, *api, headers, client, &wg, s)
	}
	wg.Wait()
	total := time.Since(start)

	report(*n, s, total)
}

func report(total int, s *stats, elapsed time.Duration) {
	completed := len(s.durations)
	ok := completed - s.failed

	var sum, minD, maxD time.Duration
	for i, d := range s.durations {
		sum += d
		if i == 0 || d < minD {
			minD = d
		}
		if i == 0 || d > maxD {
			maxD = d
		}
	}

	var avg time.Duration
	if completed > 0 {
		avg = sum / time.Duration(completed)
	}

	rps := 0.0
	if elapsed > 0 {
		rps = float64(completed) / elapsed.Seconds()
	}

	fmt.Println("----- results -----")
	fmt.Printf("requests sent:  %d\n", total)
	fmt.Printf("completed:      %d (ok: %d, failed: %d)\n", completed, ok, s.failed)
	fmt.Printf("total time:     %s\n", elapsed.Round(time.Microsecond))
	fmt.Printf("requests/sec:   %.2f\n", rps)
	if completed > 0 {
		sorted := append([]time.Duration(nil), s.durations...)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

		fmt.Println("--- latency ---")
		fmt.Printf("  min: %s\n", minD.Round(time.Microsecond))
		fmt.Printf("  avg: %s\n", avg.Round(time.Microsecond))
		fmt.Printf("  max: %s\n", maxD.Round(time.Microsecond))
		fmt.Printf("  p50 (median): %s\n", percentile(sorted, 0.50).Round(time.Microsecond))
		fmt.Printf("  p90: %s\n", percentile(sorted, 0.90).Round(time.Microsecond))
		fmt.Printf("  p95: %s\n", percentile(sorted, 0.95).Round(time.Microsecond))
		fmt.Printf("  p99: %s\n", percentile(sorted, 0.99).Round(time.Microsecond))
	}
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
