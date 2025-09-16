package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	a := os.Args[1:]
	if len(a) != 3 {
		fmt.Println("usage: ./crawler URL maxConcurrency maxPages")
		os.Exit(1)
	}
	urlArg := a[0]
	conCurArg, err := strconv.Atoi(a[1])
	maxPageArg, err2 := strconv.Atoi(a[2])

	if err != nil || err2 != nil {
		fmt.Println("usage: ./crawler URL maxConcurrency maxPages\n- maxConcurrency and maxPages must be digits")
		os.Exit(1)
	}

	fmt.Printf("crawling %d pages of: %s\n%d pages at a time\n", maxPageArg, urlArg, conCurArg)

	nBaseURL, err := normalizeURL(urlArg)
	if err != nil {
		fmt.Printf("ERROR -  failed to normalize: %s\n%s\n", urlArg, err)
		return
	}

	u, _ := url.Parse(urlArg)
	scheme := u.Scheme

	u, err = url.Parse(fmt.Sprintf("%s://%s", scheme, nBaseURL))
	if err != nil {
		fmt.Printf("ERROR -  failed to Parse: %s://%s\n\t%s\n", scheme, nBaseURL, err)
		return
	}

	var pages = make(map[string]PageData)

	conf := config{
		pages:              pages,
		baseURL:            u,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, conCurArg),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPageArg,
	}

	conf.wg.Add(1)
	conf.crawlPage(conf.baseURL.String())
	conf.wg.Wait()
	// for n, p := range pages {
	// 	fmt.Println(n, p.url, p.h1)
	// }

	err = writeCSVReport(conf.pages, "report.csv")
	if err != nil {
		fmt.Printf("Error writing csv: %v", err)
	}
}
