package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	csvFile, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer csvFile.Close()
	fmt.Printf("Opened for writing: %s\n", csvFile.Name())

	csvWriter := csv.NewWriter(csvFile)

	headers := []string{
		"page_url",
		"h1",
		"first_paragraph",
		"outgoing_link_urls",
		"image_urls",
	}

	err = csvWriter.Write(headers)
	if err != nil {
		return err
	}

	numEntries := 0

	for _, page := range pages {
		err = csvWriter.Write([]string{
			page.url,
			page.h1,
			page.firstParagraph,
			strings.Join(page.outgoingLinks, ";"),
			strings.Join(page.imageURLs, ";"),
		})
		if err != nil {
			return err
		}
		numEntries += 1

	}
	fmt.Printf("%d page entries written\n", numEntries)

	return nil
}
