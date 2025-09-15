package main

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"log"
	"net/url"
	"strings"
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

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	return doc.Find("h1").First().Text()
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	m := doc.Find("main p").Text()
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
			rs = fmt.Sprintf("%s", baseURL.JoinPath(rs))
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
			rs = fmt.Sprintf("%s", baseURL.JoinPath(rs))
		}
		rawURLs = append(rawURLs, rs)
	})
	return rawURLs, nil
}

func extractPageData(htmlBody string, baseUrl *url.URL) (PageData, error) {
	uRL := fmt.Sprintf("%s", baseUrl)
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
		url:            uRL,
		h1:             h1,
		firstParagraph: firstPara,
		outgoingLinks:  outLinks,
		imageURLs:      imgURLs,
	}, nil
}
