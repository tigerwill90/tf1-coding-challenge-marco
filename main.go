package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

type Result struct {
	Url     string
	Status  int
	Err     error
	Latency time.Duration
}

const (
	concurrencyCount = 6
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "missing file argument")
		os.Exit(1)
	}

	path := os.Args[1]
	fmt.Printf("Opening %s\n", path)

	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	urlCh := make(chan string)
	resCh := make(chan Result)

	httpClient := http.Client{
		Timeout: 5 * time.Second,
	}

	// services := GetServices(f) // MARCO ARCH FIX #1: in case of millions of lines this function can cause a massive memory usage --> fix stream data ??
	go StreamServices(f, urlCh) // MARCO ARCH FIX #1.3: call StreamServices to init the channel (declared var before)

	startTime := time.Now()
	var wg sync.WaitGroup
	wg.Add(concurrencyCount)
	for i := 0; i < concurrencyCount; i++ {
		go HealthCheckByChannels(urlCh, resCh, &httpClient, &wg) // MARCO ARCH FIX #2.2 Use function inside a WaitGroup
	}

	go func() { // MARCO ARCH FIX #2.3 Wait and close channel
		wg.Wait()
		close(resCh)
	}()

	// results := HealthCheck(services) // MARCO ARCH FIX #2.4: removed call
	for res := range resCh {
		if res.Err != nil {
			fmt.Printf("Url: %s; Error: %s\n", res.Url, res.Err)
			continue
		}
		fmt.Printf("Url: %s; Status: %d; Latency: %s\n", res.Url, res.Status, res.Latency.Round(time.Millisecond))
	}

	fmt.Printf("Operation completed in %d ms", time.Since(startTime).Milliseconds())
}

// HealthCheck report if a list of web service is up and running.
func HealthCheck(urls []string) []Result {
	results := make([]Result, 0, len(urls))
	// MARCO FIX #1.1: Create a channel with make(chan Type). Use ch <- value to send data and value := <-ch to receive it
	resultsCh := make(chan Result, len(urls))

	// MARCO FIX #3.1: Declare an http.Client with a timeout
	httpClient := http.Client{
		Timeout: 5 * time.Second, // MARCO NOTE #3.1 this value can be declared before as a constant
	}

	var wg sync.WaitGroup
	wg.Add(len(urls))
	for _, url := range urls {
		go func(url string) { // MARCO FIX #2.1 passing url as parameter in go routine
			defer wg.Done()
			var result Result
			start := time.Now()
			result = Result{Url: url} // MARCO FIX #5.1: set result.Url before calling GET with implicit var declaration (available only inside a function)
			// MARCO FIX #2: all goroutines capture the same url variable, which changes during the loop --> fix by passing url as parameter in go routine
			// MARCO FIX #3: http.Get can hang forever if a service doesn’t respond --> fix better use http.Client to set a timeout
			resp, err := httpClient.Get(url) // MARCO FIX #3.2: replace http.Get with httpClient.Get using a timeout
			if err != nil {
				result.Err = err
				// MARCO FIX #5: Missing URL on error --> fix always set result.Url = url
			} else {
				// MARCO FIX #4: resp.Body is never closed --> fix defer resp.Body.Close() after checking err
				// MARCO FIX #4.1: close body using defer after checking if error != nil: it may cause panic
				defer resp.Body.Close()
				result.Status = resp.StatusCode
				// result.Url = url // MARCO FIX #5.2: remove assignment url assignment only in success case
				result.Latency = time.Since(start)
			}
			resultsCh <- result // MARCO FIX #1.2: send value to channel
			// results = append(results, result) MARCO FIX #1: possible data race on results --> better use channels (they are best used to communicate information between goroutines)
		}(url)
	}

	wg.Wait()

	close(resultsCh)             // MARCO FIX #1.3 closing a channel in Go signals to other goroutines that no more values will be sent, preventing indefinite blocking on receives
	for res := range resultsCh { // MARCO FIX #1.4 set results using channel
		results = append(results, res)
	}

	return results
}

// MARCO ARCH FIX #2.1: Define function to better control concurrency
func HealthCheckByChannels(urls <-chan string, results chan<- Result, client *http.Client, wg *sync.WaitGroup) {
	defer wg.Done()

	for url := range urls {
		start := time.Now()
		var res Result
		res = Result{Url: url}

		resp, err := client.Get(url)
		if err != nil {
			res.Err = err
		} else {
			resp.Body.Close()
			res.Status = resp.StatusCode
			res.Latency = time.Since(start)
		}
		results <- res
	}
}

// GetServices read each line of the input reader and return a list of url.
func GetServices(r io.Reader) []string {
	urls := make([]string, 0)
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		urls = append(urls, scanner.Text())
	}
	return urls
}

// MARCO ARCH FIX #1.2 Define StreamServices fn: it read each line of the input reader and send it as soon as it is read
func StreamServices(r io.Reader, out chan<- string) {
	scanner := bufio.NewScanner(r)
	// scanner.Split(bufio.ScanLines) // it can be skipped since it's default?
	for scanner.Scan() {
		out <- scanner.Text()
	}

	close(out)
}
