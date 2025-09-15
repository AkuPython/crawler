package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	nBaseURL, err := normalizeURL(rawBaseURL)
	if err != nil {
		fmt.Printf("ERROR -  failed to normalize: %s\n%s\n", rawBaseURL, err)
		return
	}

	nCurrentURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("ERROR - failed to normalize: %s\n%s\n", rawCurrentURL, err)
		return
	}

	u, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("ERROR - failed to normalize: %s\n%s\n", rawCurrentURL, err)
		return
	}

	if !strings.Contains(nCurrentURL, nBaseURL) {
		fmt.Printf("SKIP - Base: %s not in Current: %s\n", nBaseURL, nCurrentURL)
		return
	}

	_, ok := pages[nCurrentURL]
	if ok {
		// fmt.Printf("SKIP - Current: %s -- already crawled\n", nCurrentURL)
		pages[nCurrentURL] += 1
		return
	}
	pages[nCurrentURL] = 1
	scheme := u.Scheme

	page, err := getHTML(fmt.Sprintf("%s://%s", scheme, nCurrentURL))
	if err != nil {
		fmt.Printf("ERROR - failed to getHTML: %s\n%s\n", fmt.Sprintf("%s://%s", scheme, nCurrentURL), err)
		return
	}

	bURL, err := url.Parse(fmt.Sprintf("%s://%s", scheme, nBaseURL))
	if err != nil {
		fmt.Printf("ERROR - failed to parse: %s\n%s\n", fmt.Sprintf("%s://%s", scheme, nBaseURL), err)
		return
	}
	urls, err := getURLsFromHTML(page, bURL)
	if err != nil {
		fmt.Printf("ERROR - failed to getURLsFromHTML: %s\n%s\n", bURL, err)
		return
	}
	for _, url := range urls {
		crawlPage(fmt.Sprintf("%s://%s", scheme, nBaseURL), url, pages)
	}

}

func getHTML(rawURL string) (string, error) {
	fmt.Println("Getting page:", rawURL)
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "BootCrawler/1.0")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode > 399 {
		return "", fmt.Errorf("Error: Status %d", resp.StatusCode)
	}
	if !strings.Contains(strings.ToLower(resp.Header.Get("content-type")), "text/html") {
		// fmt.Printf("CONTENT-TYPE: %s\n", resp.Header.Get("content-type"))
		return "", fmt.Errorf("Error: Not a html page")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil

}

func main() {
	a := os.Args[1:]
	if len(a) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	} else if len(a) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	fmt.Printf("starting crawl of: %s\n", a[0])
	var pages = make(map[string]int)
	crawlPage(a[0], a[0], pages)
	// if err != nil {
	// 	fmt.Println(err)
	// 	os.Exit(1)
	// }
	for n, p := range pages {
		fmt.Println(n, p)
	}
}
