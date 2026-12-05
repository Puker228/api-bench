package main

import (
	"flag"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type headerFlags []string

func (h *headerFlags) String() string {
	return strings.Join(*h, ", ")
}

func (h *headerFlags) Set(value string) error {
	*h = append(*h, value)
	return nil
}

func apiReq(method, api string, headers headerFlags, client *http.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	req, err := http.NewRequest(method, api, nil)
	if err != nil {
		fmt.Println("error:", err)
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

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()
}

func main() {
	api := flag.String("api", "http://example.com", "API URL to send requests to")
	method := flag.String("method", "GET", "HTTP method to use")
	var headers headerFlags
	flag.Var(&headers, "header", `Header to add, format "Key: Value" (repeatable)`)
	flag.Var(&headers, "H", `Header to add, format "Key: Value" (repeatable, alias for -header)`)

	flag.Parse()

	client := &http.Client{}

	var wg sync.WaitGroup

	for range 1000 {
		wg.Add(1)
		go apiReq(*method, *api, headers, client, &wg)
	}

	wg.Wait()
}
