// Command loadtest sends addresses to a running API at a fixed rate and
// reports latency percentiles and failures. It has no dependencies.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

var addresses = []string{
	"allen avenue, ikeja",
	"opp. first bank, allen avenue, ikeja, lagos",
	"computer village, ikeja",
	"victoria island, lagos",
	"adeola odeku street, victoria island",
	"lekki phase 1, lagos",
	"ikorodu road, lagos",
	"yaba, lagos",
	"wuse 2, abuja",
	"garki, abuja",
	"trans amadi, port harcourt",
	"gra, port harcourt",
	"zaria road, kano",
	"ogui road, enugu",
	"ring road, benin city",
	"bodija, ibadan",
	"first bank",
	"behind the mango tree",
}

type result struct {
	latency time.Duration
	status  int
	err     error
}

func main() {
	url := flag.String("url", "http://127.0.0.1:8080", "API base URL")
	key := flag.String("key", os.Getenv("LOAD_KEY"), "API key")
	rps := flag.Int("rps", 20, "requests per second")
	duration := flag.Duration("duration", 30*time.Second, "test duration")
	workers := flag.Int("workers", 16, "concurrent workers")
	flag.Parse()

	if *key == "" {
		fmt.Fprintln(os.Stderr, "set -key or LOAD_KEY")
		os.Exit(2)
	}
	if *rps < 1 || *duration <= 0 || *workers < 1 {
		fmt.Fprintln(os.Stderr, "rps, duration and workers must be positive")
		os.Exit(2)
	}

	total := int(float64(*rps) * duration.Seconds())
	if total < 1 {
		total = 1
	}
	jobs := make(chan int)
	results := make(chan result, total)
	ctx, cancel := context.WithTimeout(context.Background(), *duration+10*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 15 * time.Second}
	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				results <- send(ctx, client, *url, *key, addresses[n%len(addresses)])
			}
		}()
	}

	go func() {
		defer close(jobs)
		ticker := time.NewTicker(time.Second / time.Duration(*rps))
		defer ticker.Stop()
		for i := 0; i < total; i++ {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				jobs <- i
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var latencies []time.Duration
	statuses := map[int]int{}
	var failures int
	start := time.Now()
	for r := range results {
		if r.err != nil {
			failures++
			continue
		}
		statuses[r.status]++
		latencies = append(latencies, r.latency)
	}
	elapsed := time.Since(start)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	fmt.Printf("requests  %d in %s (%.1f/s)\n", len(latencies)+failures, elapsed.Round(time.Millisecond), float64(len(latencies)+failures)/elapsed.Seconds())
	fmt.Printf("ok        %d\n", len(latencies))
	fmt.Printf("failed    %d\n", failures)
	for _, code := range sortedStatuses(statuses) {
		fmt.Printf("status    %d: %d\n", code, statuses[code])
	}
	if len(latencies) == 0 {
		os.Exit(1)
	}
	fmt.Printf("p50       %s\n", percentile(latencies, 0.50).Round(time.Millisecond))
	fmt.Printf("p95       %s\n", percentile(latencies, 0.95).Round(time.Millisecond))
	fmt.Printf("p99       %s\n", percentile(latencies, 0.99).Round(time.Millisecond))
	fmt.Printf("max       %s\n", latencies[len(latencies)-1].Round(time.Millisecond))
	if failures > 0 {
		os.Exit(1)
	}
}

func send(ctx context.Context, client *http.Client, base, key, address string) result {
	body, err := json.Marshal(map[string]string{"address": address})
	if err != nil {
		return result{err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/geocode", bytes.NewReader(body))
	if err != nil {
		return result{err: err}
	}
	req.Header.Set("X-API-Key", key)
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return result{latency: latency, err: err}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return result{latency: latency, status: resp.StatusCode}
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

func sortedStatuses(m map[int]int) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}
