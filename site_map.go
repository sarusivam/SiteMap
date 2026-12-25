package main

import (
	"fmt"
	"sitemap/link"
	"strings"
)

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
	for link, _ := range visited {
		fmt.Println(link)
	}
	fmt.Println("Total links found:", len(visited))
}
