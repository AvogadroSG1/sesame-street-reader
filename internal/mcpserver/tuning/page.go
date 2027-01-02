package tuning

import (
	"bytes"
	_ "embed"
	"errors"
	"html/template"

	"github.com/yuin/goldmark"
)

//go:embed maple-library.md
var mapleMarkdown string

//go:embed sentence-pacing-shortest.md
var shortestMarkdown string

//go:embed sentence-pacing-longest.md
var longestMarkdown string

//go:embed page.html
var pageHTML string
var (
	mapleArticle, mapleArticleErr       = renderMapleArticle(mapleMarkdown)
	shortestArticle, shortestArticleErr = renderMapleArticle(shortestMarkdown)
	longestArticle, longestArticleErr   = renderMapleArticle(longestMarkdown)
	pageTemplate                        = template.Must(template.New("tuning-page").Parse(pageHTML))
)

const maxRenderedArticleBytes = 2 << 20

// RenderMarkdown converts untrusted Markdown with Goldmark's safe HTML defaults.
func RenderMarkdown(markdown string) (string, error) {
	var rendered bytes.Buffer
	if err := goldmark.New().Convert([]byte(markdown), &rendered); err != nil {
		return "", err
	}
	if rendered.Len() > maxRenderedArticleBytes {
		return "", errors.New("rendered Markdown exceeds the page limit")
	}
	return rendered.String(), nil
}

// renderMapleArticle returns the safe HTML rendered from the embedded Original.
func renderMapleArticle(markdown string) (template.HTML, error) {
	rendered, err := RenderMarkdown(markdown)
	if err != nil {
		return "", err
	}
	return template.HTML(rendered), nil
}

type pageData struct {
	Article  template.HTML
	Shortest template.HTML
	Longest  template.HTML
	Token    string
}
