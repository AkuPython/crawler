package main

import (
	"fmt"
	"strings"
)

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	if cfg.getLenPages() >= cfg.maxPages {
		return
	}

	nCurrentURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("ERROR - failed to normalize: %s\n%s\n", rawCurrentURL, err)
		return
	}

	if !strings.Contains(nCurrentURL, cfg.baseURL.Hostname()) {
		fmt.Printf("SKIP - Base: %s not in Current: %s\n", cfg.baseURL.Hostname(), nCurrentURL)
		return
	}

	if !cfg.addPageVisit(nCurrentURL) {
		// already visited
		return
	}

	page, err := getHTML(fmt.Sprintf("%s://%s", cfg.baseURL.Scheme, nCurrentURL))
	if err != nil {
		fmt.Printf("ERROR - failed to getHTML: %s\n\t%s\n", fmt.Sprintf("%s://%s", cfg.baseURL.Scheme, nCurrentURL), err)
		cfg.setPageData(nCurrentURL, PageData{url: nCurrentURL, h1: fmt.Sprintf("%v", err)})
		return
	}

	pageData, err := extractPageData(page, cfg.baseURL)
	pageData.url = nCurrentURL

	if err != nil {
		fmt.Printf("ERROR - failed to extractPageData: %s\n%s\n", cfg.baseURL, err)
		return
	}

	cfg.setPageData(nCurrentURL, pageData)

	for _, url := range pageData.outgoingLinks {
		if cfg.getLenPages() >= cfg.maxPages {
			break
		}
		cfg.wg.Add(1)
		go cfg.crawlPage(url)
	}
}
