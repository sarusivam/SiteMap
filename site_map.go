package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"sitemap/link"
	"strings"
)

type url struct {
	Location string `xml:"loc"`
}
type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	Urls    []url    `xml:"url"`
}

func main() {
	base := "https://calhoun.io"
	queue := []string{base}
	visited := make(map[string]bool)
	for len(queue) > 0 {
		l := queue[0]
		queue = queue[1:]
		links, err := link.ParseLinks(l)
		for _, link := range links {
			if err != nil {
				panic(err)
			}
			if idx := strings.Index(link.Href, "#"); idx != -1 {
				link.Href = link.Href[:idx]
			}

			switch {
			case strings.HasPrefix(link.Href, "/") && !strings.HasPrefix(link.Href, "//"):
				newLink := base + link.Href
				if strings.HasSuffix(newLink, "/") {
					newLink = newLink[:len(newLink)-1]
				}
				if !visited[newLink] {
					visited[newLink] = true
					queue = append(queue, newLink)
				}
			case strings.HasPrefix(link.Href, base+"/") || base == link.Href:
				newLink := link.Href
				if strings.HasSuffix(newLink, "/") {
					newLink = newLink[:len(newLink)-1]
				}
				if !visited[newLink] {
					visited[newLink] = true
					queue = append(queue, newLink)
				}
			}

		}
	}
	linksAsXml := []url{}
	for link, _ := range visited {
		linksAsXml = append(linksAsXml, url{Location: link})

	}
	rootUrlSet := urlset{Urls: linksAsXml}
	xmlBytes, err := xml.MarshalIndent(rootUrlSet, "", "  ")
	finalXml := append([]byte(xml.Header), xmlBytes...)
	if err != nil {
		panic(err)
	}
	err = os.WriteFile("output.xml", finalXml, 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("Total links found:", len(visited))
}
