package prompt

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/aocclient"
	"github.com/jimmynguyen/advent-of-code/cli/internal/consts"
	"golang.org/x/net/html"
)

// Options configures single-day and bulk puzzle prompt fetching.
type Options struct {
	BaseURL          string
	SessionCookie    string
	HTTPClient       *http.Client
	Delay            time.Duration
	Part             int
	Raw              bool
	OverrideExisting bool
	Writer           io.Writer
}

// RunDay fetches a single day's puzzle prompt and writes it either to filePath (if non-empty)
// or to opts.Writer (defaulting to os.Stdout).
func RunDay(
	ctx context.Context,
	year int,
	day int,
	filePath string,
	opts Options,
) error {
	_, err := fetchDay(ctx, year, day, filePath, opts)
	return err
}

// RunBulk fetches puzzle prompts for all specified days and writes them into outputDir as
// day{DD}.md (or day{DD}.html when opts.Raw is true).
func RunBulk(
	ctx context.Context,
	year int,
	daysList []int,
	outputDir string,
	opts Options,
) error {
	if len(daysList) == 0 {
		return errors.New("no days specified for bulk prompt fetch")
	}

	ext := "md"
	if opts.Raw {
		ext = "html"
	}

	for i, day := range daysList {
		filePath := filepath.Join(outputDir, fmt.Sprintf("day%02d.%s", day, ext))
		fetched, err := fetchDay(ctx, year, day, filePath, opts)
		if err != nil {
			return err
		}

		if fetched && i < len(daysList)-1 && opts.Delay > 0 {
			timer := time.NewTimer(opts.Delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}

	return nil
}

// DayStatus describes unlocked and completion state inspected from a puzzle page.
type DayStatus struct {
	Part2Unlocked bool
	BothComplete  bool
}

// FetchPage fetches the raw HTML for an Advent of Code puzzle page.
func FetchPage(ctx context.Context, year int, day int, opts Options) ([]byte, error) {
	client := aocclient.Client{
		BaseURL:       opts.BaseURL,
		SessionCookie: opts.SessionCookie,
		HTTPClient:    opts.HTTPClient,
	}

	pageHTML, err := client.Get(ctx, fmt.Sprintf("/%d/day/%d", year, day))
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch puzzle prompt")
	}
	return pageHTML, nil
}

// InspectHTML parses a puzzle page and reports whether Part 2 is unlocked and whether both parts are complete.
func InspectHTML(pageHTML []byte) (DayStatus, error) {
	articles, err := parseArticles(pageHTML)
	if err != nil {
		return DayStatus{}, err
	}
	return DayStatus{
		Part2Unlocked: len(articles) >= 2,
		BothComplete:  strings.Contains(string(pageHTML), "Both parts of this puzzle are complete!"),
	}, nil
}

// SaveMarkdown writes pre-rendered prompt content to filePath.
func SaveMarkdown(content string, filePath string, year int, day int) error {
	return writePromptFile(filePath, year, day, content)
}

func fetchDay(
	ctx context.Context,
	year int,
	day int,
	filePath string,
	opts Options,
) (bool, error) {
	if opts.Part < 0 || opts.Part > 2 {
		return false, errors.Errorf("invalid --part=%d. Valid values: 0 (all), 1, 2", opts.Part)
	}
	if opts.Part == 2 && opts.SessionCookie == "" {
		return false, errors.New("--part=2 requires a session cookie (-s or AOC_SESSION)")
	}

	if filePath != "" {
		if _, err := os.Stat(filePath); err == nil {
			if !opts.OverrideExisting {
				fmt.Printf("Skipping existing prompt for year=%d, day=%d at %s\n", year, day, filePath)
				return false, nil
			}
		} else if !os.IsNotExist(err) {
			return false, errors.Wrapf(err, "failed to check existing file: filePath=%s", filePath)
		}
	}

	pageHTML, err := FetchPage(ctx, year, day, opts)
	if err != nil {
		return false, err
	}

	rendered, err := ExtractArticles(pageHTML, opts.Part, opts.Raw)
	if err != nil {
		return false, err
	}

	if filePath == "" {
		writer := opts.Writer
		if writer == nil {
			writer = os.Stdout
		}
		if _, err := fmt.Fprintln(writer, rendered); err != nil {
			return false, errors.Wrap(err, "failed to write prompt to output")
		}
		return true, nil
	}

	if err := writePromptFile(filePath, year, day, rendered); err != nil {
		return false, err
	}
	return true, nil
}

func writePromptFile(filePath string, year int, day int, rendered string) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return errors.Wrapf(err, "failed to create parent directory: filePath=%s", filePath)
	}

	if err := os.WriteFile(filePath, []byte(rendered+"\n"), 0644); err != nil {
		return errors.Wrapf(err, "failed to write prompt to file: filePath=%s", filePath)
	}

	fmt.Printf("Successfully saved prompt for year=%d, day=%d to %s\n", year, day, filePath)
	return nil
}

func parseArticles(pageHTML []byte) ([]*html.Node, error) {
	doc, err := html.Parse(bytes.NewReader(pageHTML))
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse puzzle HTML")
	}

	var articles []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "article" && hasClass(n, "day-desc") {
			articles = append(articles, n)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	if len(articles) == 0 {
		return nil, errors.New("no puzzle description found in response")
	}
	return articles, nil
}

// ExtractArticles parses <article class="day-desc"> nodes from an Advent of Code puzzle page
// and renders the requested part(s) as Markdown or raw HTML.
func ExtractArticles(pageHTML []byte, part int, raw bool) (string, error) {
	if part < 0 || part > 2 {
		return "", errors.Errorf("invalid --part=%d. Valid values: 0 (all), 1, 2", part)
	}

	articles, err := parseArticles(pageHTML)
	if err != nil {
		return "", err
	}

	var selected []*html.Node
	switch part {
	case 0:
		selected = articles
	case 1:
		selected = articles[:1]
	case 2:
		if len(articles) < 2 {
			return "", errors.New("part 2 is not unlocked yet (ensure Part 1 is solved and a valid session cookie is provided)")
		}
		selected = articles[1:2]
	}

	rendered := make([]string, 0, len(selected))
	for _, article := range selected {
		if raw {
			var buf bytes.Buffer
			if err := html.Render(&buf, article); err != nil {
				return "", errors.Wrap(err, "failed to render raw article HTML")
			}
			rendered = append(rendered, strings.TrimSpace(buf.String()))
		} else {
			rendered = append(rendered, renderArticleMarkdown(article))
		}
	}

	sep := "\n\n---\n\n"
	if raw {
		sep = "\n\n"
	}
	return strings.Join(rendered, sep), nil
}

func hasClass(n *html.Node, className string) bool {
	for _, attr := range n.Attr {
		if attr.Key == "class" {
			return slices.Contains(strings.Fields(attr.Val), className)
		}
	}
	return false
}

func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func renderArticleMarkdown(article *html.Node) string {
	var blocks []string
	for c := article.FirstChild; c != nil; c = c.NextSibling {
		if block := renderBlock(c); block != "" {
			blocks = append(blocks, block)
		}
	}
	return strings.TrimSpace(strings.Join(blocks, "\n\n"))
}

func renderBlock(n *html.Node) string {
	if n.Type == html.TextNode {
		return strings.TrimSpace(n.Data)
	}
	if n.Type != html.ElementNode {
		return ""
	}

	switch n.Data {
	case "h2":
		return "## " + strings.TrimSpace(renderInline(n, false))
	case "p":
		return strings.TrimSpace(renderInline(n, false))
	case "pre":
		code := strings.TrimRight(renderInline(n, true), "\n")
		return "```\n" + code + "\n```"
	case "ul":
		var items []string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode && c.Data == "li" {
				item := strings.TrimSpace(renderInline(c, false))
				if item != "" {
					items = append(items, "- "+item)
				}
			}
		}
		return strings.Join(items, "\n")
	default:
		return strings.TrimSpace(renderInline(n, false))
	}
}

func renderInline(n *html.Node, inPre bool) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Type != html.ElementNode {
		return ""
	}

	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(renderInline(c, inPre || n.Data == "pre"))
	}
	inner := b.String()

	if inPre {
		return inner
	}

	switch n.Data {
	case "code":
		if strings.Contains(inner, "`") {
			return "`` " + inner + " ``"
		}
		return "`" + inner + "`"
	case "em":
		return "**" + inner + "**"
	case "a":
		href := getAttr(n, "href")
		if strings.HasPrefix(href, "/") {
			href = consts.AdventOfCodeURL + href
		}
		if href == "" {
			return inner
		}
		return fmt.Sprintf("[%s](%s)", inner, href)
	default:
		return inner
	}
}
