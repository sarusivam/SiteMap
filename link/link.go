package link

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

type Link struct {
	Href string
	Text string
}

func ParseLinks(url string) ([]Link, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	rawHTML := string(body)

	z := html.NewTokenizer(strings.NewReader(rawHTML))
	allLinks := []Link{}
	cur := -1
	for {
		tokenType := z.Next()

		if tokenType == html.ErrorToken {
			if z.Err() == io.EOF {
				break
			}
			return nil, fmt.Errorf("error parsing HTML: %v", z.Err())
		}

		switch tokenType {
		case html.StartTagToken:
			curToken := z.Token()
			if curToken.Data == "a" {
				for _, attr := range curToken.Attr {
					if attr.Key == "href" {
						allLinks = append(allLinks, Link{Href: attr.Val, Text: ""})
						cur++
					}
				}
			}

		case html.TextToken:
			tok := z.Token()
			if cur >= 0 {
				allLinks[cur].Text += strings.TrimSpace(tok.Data) // Remove the trailing newline
			}
		case html.EndTagToken:
			tok := z.Token()
			if tok.Data == "a" {
				cur = -1
			}
		}
	}

	return allLinks, nil
}
