/*
 * DirFuzz - High-Performance Directory Fuzzer
 * Author: bad-antics | GitHub: bad-antics | Discord: discord.gg/killers
 * License: NWEB-XXX (Get key at discord.gg/killers)
 *
 *     ▓█████▄  ██▀███   ██▓ ██▓███      █████▒█    ██ ▒███████▒▒███████▒
 *     ▒██▀ ██▌▓██ ▒ ██▒▓██▒▓██░  ██▒  ▓██   ▒ ██  ▓██▒▒ ▒ ▒ ▄▀░▒ ▒ ▒ ▄▀░
 */

package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	VERSION = "2.0.0"
	BANNER  = `
     ▓█████▄  ██▀███   ██▓ ██▓███      █████▒█    ██ ▒███████▒▒███████▒
     ▒██▀ ██▌▓██ ▒ ██▒▓██▒▓██░  ██▒  ▓██   ▒ ██  ▓██▒▒ ▒ ▒ ▄▀░▒ ▒ ▒ ▄▀░
     ░██   █▌▓██ ░▄█ ▒▒██▒▓██░ ██▓▒  ▒████ ░▓██  ▒██░░ ▒ ▄▀▒░ ░ ▒ ▄▀▒░ 
     ░▓█▄   ▌▒██▀▀█▄  ░██░▒██▄█▓▒ ▒  ░▓█▒  ░▓▓█  ░██░  ▄▀▒   ░  ▄▀▒   ░
     ░▒████▓ ░██▓ ▒██▒░██░▒██▒ ░  ░  ░▒█░   ▒▒█████▓ ▒███████▒▒███████▒
      ▒▒▓  ▒ ░ ▒▓ ░▒▓░░▓  ▒▓▒░ ░  ░   ▒ ░   ░▒▓▒ ▒ ▒ ░▒▒ ▓░▒░▒░▒▒ ▓░▒░▒
     ═════════════════════════════════════════════════════════════════════
                      DirFuzz v2.0 | github.com/bad-antics
     ═════════════════════════════════════════════════════════════════════`
)

type Result struct {
	URL        string
	StatusCode int
	Size       int64
	Words      int
	Lines      int
	Redirect   string
}

type DirFuzzer struct {
	baseURL     string
	wordlist    string
	extensions  []string
	threads     int
	timeout     time.Duration
	filterCodes []int
	matchCodes  []int
	recursive   bool
	followRedir bool
	headers     map[string]string
	results     []Result
	mutex       sync.Mutex
	processed   int64
	found       int64
	httpClient  *http.Client
}

func NewDirFuzzer(baseURL string, threads int, timeout time.Duration) *DirFuzzer {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		MaxIdleConns:    threads,
		MaxConnsPerHost: threads,
		IdleConnTimeout: 30 * time.Second,
	}

	return &DirFuzzer{
		baseURL:     strings.TrimSuffix(baseURL, "/"),
		threads:     threads,
		timeout:     timeout,
		filterCodes: []int{404},
		headers:     make(map[string]string),
		results:     make([]Result, 0),
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (df *DirFuzzer) fuzz(ctx context.Context, path string) *Result {
	fullURL := fmt.Sprintf("%s/%s", df.baseURL, strings.TrimPrefix(path, "/"))

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil
	}

	// Set headers
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	for key, value := range df.headers {
		req.Header.Set(key, value)
	}

	resp, err := df.httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	// Read body for stats
	body, _ := io.ReadAll(resp.Body)
	
	// Count words and lines
	words := len(strings.Fields(string(body)))
	lines := strings.Count(string(body), "\n")

	result := &Result{
		URL:        fullURL,
		StatusCode: resp.StatusCode,
		Size:       int64(len(body)),
		Words:      words,
		Lines:      lines,
	}

	// Check for redirect
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		result.Redirect = resp.Header.Get("Location")
	}

	return result
}

func (df *DirFuzzer) shouldInclude(result *Result) bool {
	// Check filter codes
	for _, code := range df.filterCodes {
		if result.StatusCode == code {
			return false
		}
	}

	// Check match codes if specified
	if len(df.matchCodes) > 0 {
		for _, code := range df.matchCodes {
			if result.StatusCode == code {
				return true
			}
		}
		return false
	}

	return true
}

func (df *DirFuzzer) printResult(result *Result) {
	statusColor := "\033[32m" // Green for 2xx
	if result.StatusCode >= 300 && result.StatusCode < 400 {
		statusColor = "\033[33m" // Yellow for 3xx
	} else if result.StatusCode >= 400 {
		statusColor = "\033[31m" // Red for 4xx/5xx
	}
	reset := "\033[0m"

	redirectInfo := ""
	if result.Redirect != "" {
		redirectInfo = fmt.Sprintf(" -> %s", result.Redirect)
	}

	fmt.Printf("%s[%d]%s %-50s [Size: %d] [Words: %d]%s\n",
		statusColor, result.StatusCode, reset,
		result.URL, result.Size, result.Words, redirectInfo)
}

func (df *DirFuzzer) Run(ctx context.Context) error {
	fmt.Println(BANNER)
	fmt.Printf("\n[*] Target: %s\n", df.baseURL)
	fmt.Printf("[*] Wordlist: %s\n", df.wordlist)
	fmt.Printf("[*] Extensions: %v\n", df.extensions)
	fmt.Printf("[*] Threads: %d\n", df.threads)
	fmt.Println()

	// Load wordlist
	words, err := loadWordlist(df.wordlist)
	if err != nil {
		return fmt.Errorf("failed to load wordlist: %v", err)
	}

	fmt.Printf("[*] Loaded %d words\n", len(words))
	fmt.Println("[*] Starting fuzzer...")
	fmt.Println("═══════════════════════════════════════════════════════════════════")

	startTime := time.Now()

	// Create paths with extensions
	var paths []string
	for _, word := range words {
		paths = append(paths, word)
		for _, ext := range df.extensions {
			paths = append(paths, fmt.Sprintf("%s.%s", word, ext))
		}
	}

	// Create worker pool
	jobs := make(chan string, df.threads*2)
	var wg sync.WaitGroup

	for i := 0; i < df.threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
					result := df.fuzz(ctx, path)
					atomic.AddInt64(&df.processed, 1)

					if result != nil && df.shouldInclude(result) {
						df.mutex.Lock()
						df.results = append(df.results, *result)
						df.mutex.Unlock()
						atomic.AddInt64(&df.found, 1)
						df.printResult(result)
					}
				}
			}
		}()
	}

	// Progress reporter
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				processed := atomic.LoadInt64(&df.processed)
				found := atomic.LoadInt64(&df.found)
				rate := float64(processed) / time.Since(startTime).Seconds()
				fmt.Printf("\r[*] Progress: %d/%d | Found: %d | Rate: %.0f/s     ",
					processed, len(paths), found, rate)
			}
		}
	}()

	// Send jobs
	for _, path := range paths {
		jobs <- path
	}
	close(jobs)

	wg.Wait()

	elapsed := time.Since(startTime)
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════════")
	fmt.Printf("[+] Completed in %v\n", elapsed)
	fmt.Printf("[+] Requests: %d | Found: %d\n", df.processed, df.found)
	fmt.Printf("[+] Rate: %.0f req/s\n", float64(df.processed)/elapsed.Seconds())

	return nil
}

func (df *DirFuzzer) SaveResults(outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, result := range df.results {
		fmt.Fprintf(file, "%d\t%s\t%d\n", result.StatusCode, result.URL, result.Size)
	}

	fmt.Printf("[+] Results saved to %s\n", outputPath)
	return nil
}

func loadWordlist(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		word := strings.TrimSpace(scanner.Text())
		if word != "" && !strings.HasPrefix(word, "#") {
			words = append(words, word)
		}
	}

	return words, scanner.Err()
}

func parseCodes(s string) []int {
	var codes []int
	for _, part := range strings.Split(s, ",") {
		code, err := strconv.Atoi(strings.TrimSpace(part))
		if err == nil {
			codes = append(codes, code)
		}
	}
	return codes
}

func main() {
	targetURL := flag.String("u", "", "Target URL")
	wordlist := flag.String("w", "", "Wordlist file")
	extensions := flag.String("x", "", "Extensions (comma-separated)")
	threads := flag.Int("t", 50, "Number of threads")
	timeout := flag.Int("timeout", 10, "Request timeout in seconds")
	filterCodes := flag.String("fc", "404", "Filter status codes")
	matchCodes := flag.String("mc", "", "Match status codes")
	output := flag.String("o", "", "Output file")
	recursive := flag.Bool("r", false, "Recursive scanning")
	version := flag.Bool("v", false, "Show version")

	flag.Parse()

	if *version {
		fmt.Printf("DirFuzz v%s\n", VERSION)
		fmt.Println("github.com/bad-antics | discord.gg/killers")
		return
	}

	if *targetURL == "" || *wordlist == "" {
		fmt.Println(BANNER)
		fmt.Println("\nUsage: dirfuzz -u <URL> -w <wordlist> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  -u string     Target URL (required)")
		fmt.Println("  -w string     Wordlist file (required)")
		fmt.Println("  -x string     Extensions (comma-separated)")
		fmt.Println("  -t int        Number of threads (default: 50)")
		fmt.Println("  -timeout int  Request timeout (default: 10)")
		fmt.Println("  -fc string    Filter codes (default: 404)")
		fmt.Println("  -mc string    Match codes (e.g., 200,301)")
		fmt.Println("  -o string     Output file")
		fmt.Println("  -r            Recursive scanning")
		fmt.Println("\nExamples:")
		fmt.Println("  dirfuzz -u https://target.com -w common.txt")
		fmt.Println("  dirfuzz -u https://target.com -w dirs.txt -x php,html -t 100")
		fmt.Println("  dirfuzz -u https://target.com -w big.txt -fc 404,403 -o found.txt")
		fmt.Println("\nGet premium at discord.gg/killers")
		return
	}

	// Validate URL
	_, err := url.Parse(*targetURL)
	if err != nil {
		fmt.Printf("[-] Invalid URL: %v\n", err)
		return
	}

	df := NewDirFuzzer(*targetURL, *threads, time.Duration(*timeout)*time.Second)
	df.wordlist = *wordlist
	df.recursive = *recursive

	if *extensions != "" {
		df.extensions = strings.Split(*extensions, ",")
	}

	if *filterCodes != "" {
		df.filterCodes = parseCodes(*filterCodes)
	}

	if *matchCodes != "" {
		df.matchCodes = parseCodes(*matchCodes)
	}

	ctx := context.Background()
	if err := df.Run(ctx); err != nil {
		fmt.Printf("[-] Error: %v\n", err)
		return
	}

	if *output != "" {
		if err := df.SaveResults(*output); err != nil {
			fmt.Printf("[-] Error saving results: %v\n", err)
		}
	}
}
