package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	url            string
	h1             string
	firstParagraph string
	outgoingLinks  []string
	imageURLs      []string
}

func normalizeURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	u.Path = strings.TrimRight(strings.TrimPrefix(u.Path, "/"), "/")

	pURL := fmt.Sprintf("%s/%s", u.Host, u.Path)

	return pURL, nil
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
		return "", fmt.Errorf("crawl error: %d - %s", resp.StatusCode, resp.Status)
	}
	if !strings.Contains(strings.ToLower(resp.Header.Get("content-type")), "text/html") {
		// fmt.Printf("CONTENT-TYPE: %s\n", resp.Header.Get("content-type"))
		return "", fmt.Errorf("error: not a html page")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil

}

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.Find("h1").Text())
	return doc.Find("h1").First().Text()
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	m := doc.Find("main p").First().Text()
	if len(m) > 0 {
		return m
	}
	return doc.Find("p").First().Text()
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}
	rawURLs := []string{}
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		rs, _ := s.Attr("href")
		if strings.HasPrefix(rs, "/") || rs == "" {
			rs = baseURL.JoinPath(rs).String()
		}
		rawURLs = append(rawURLs, rs)
	})
	return rawURLs, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}
	rawURLs := []string{}
	doc.Find("img[src]").Each(func(i int, s *goquery.Selection) {
		rs, _ := s.Attr("src")
		if strings.HasPrefix(rs, "/") || rs == "" {
			rs = baseURL.JoinPath(rs).String()
		}
		rawURLs = append(rawURLs, rs)
	})
	return rawURLs, nil
}

func extractPageData(htmlBody string, baseUrl *url.URL) (PageData, error) {
	bURL := baseUrl.String()
	h1 := getH1FromHTML(htmlBody)
	firstPara := getFirstParagraphFromHTML(htmlBody)
	outLinks, err := getURLsFromHTML(htmlBody, baseUrl)
	if err != nil {
		return PageData{}, err
	}
	imgURLs, err := getImagesFromHTML(htmlBody, baseUrl)
	if err != nil {
		return PageData{}, err
	}
	return PageData{
		url: 			bURL,
		h1:             h1,
		firstParagraph: firstPara,
		outgoingLinks:  outLinks,
		imageURLs:      imgURLs,
	}, nil
}
