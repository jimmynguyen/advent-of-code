package submit

import (
	"bytes"
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/go-faster/errors"
	"github.com/jimmynguyen/advent-of-code/cli/internal/aocclient"
	"golang.org/x/net/html"
)

// ErrAlreadyCompleted indicates Advent of Code rejected the submission because
// that puzzle level is already completed or not yet unlocked.
var ErrAlreadyCompleted = stderrors.New("submission rejected (already completed or wrong level)")

// Outcome represents the classified result returned by Advent of Code for a submission.
type Outcome string

const (
	OutcomeCorrect          Outcome = "correct"
	OutcomeIncorrect        Outcome = "incorrect"
	OutcomeRateLimited      Outcome = "rate_limited"
	OutcomeAlreadyCompleted Outcome = "already_completed"
	OutcomeUnknown          Outcome = "unknown"
)

// Options configures an answer submission request.
type Options struct {
	BaseURL       string
	SessionCookie string
	HTTPClient    *http.Client
}

// Result holds the classified outcome and server message from a submission.
type Result struct {
	Outcome Outcome
	Message string
}

// Run submits an answer for the given year, day, and part (1 or 2), parses the response
// <article> message, and returns nil only if the answer was accepted.
func Run(
	ctx context.Context,
	year int,
	day int,
	part int,
	answer string,
	opts Options,
) (Result, error) {
	if opts.SessionCookie == "" {
		return Result{}, errors.New("required flag \"session\" (or AOC_SESSION) not set")
	}
	if part != 1 && part != 2 {
		return Result{}, errors.Errorf("invalid --part=%d. Valid values: 1, 2", part)
	}
	trimmedAnswer := strings.TrimSpace(answer)
	if trimmedAnswer == "" {
		return Result{}, errors.New("answer cannot be empty")
	}

	client := aocclient.Client{
		BaseURL:       opts.BaseURL,
		SessionCookie: opts.SessionCookie,
		HTTPClient:    opts.HTTPClient,
	}

	form := url.Values{
		"level":  {strconv.Itoa(part)},
		"answer": {trimmedAnswer},
	}

	body, err := client.PostForm(ctx, fmt.Sprintf("/%d/day/%d/answer", year, day), form)
	if err != nil {
		return Result{}, errors.Wrap(err, "failed to submit answer")
	}

	res, err := ParseResponse(body)
	if err != nil {
		return Result{}, err
	}

	switch res.Outcome {
	case OutcomeCorrect:
		color.Green("%s", res.Message)
		return res, nil
	case OutcomeRateLimited:
		return res, errors.Errorf("submission rate-limited: %s", res.Message)
	case OutcomeAlreadyCompleted:
		return res, fmt.Errorf("%w: %s", ErrAlreadyCompleted, res.Message)
	case OutcomeIncorrect:
		return res, errors.Errorf("incorrect answer: %s", res.Message)
	default:
		return res, errors.Errorf("unrecognized submission response: %s", res.Message)
	}
}

// ParseResponse extracts the <article> text from an Advent of Code submission response
// and classifies its Outcome.
func ParseResponse(pageHTML []byte) (Result, error) {
	doc, err := html.Parse(bytes.NewReader(pageHTML))
	if err != nil {
		return Result{}, errors.Wrap(err, "failed to parse submission response HTML")
	}

	var articleNode *html.Node
	var findArticle func(*html.Node)
	findArticle = func(n *html.Node) {
		if articleNode != nil {
			return
		}
		if n.Type == html.ElementNode && n.Data == "article" {
			articleNode = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findArticle(c)
		}
	}
	findArticle(doc)

	if articleNode == nil {
		return Result{}, errors.New("no <article> message found in submission response")
	}

	msg := strings.Join(strings.Fields(collectText(articleNode)), " ")
	if msg == "" {
		return Result{}, errors.New("empty <article> message in submission response")
	}

	return Result{
		Outcome: classifyMessage(msg),
		Message: msg,
	}, nil
}

func collectText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	if n.Type != html.ElementNode && n.Type != html.DocumentNode {
		return ""
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(collectText(c))
		b.WriteByte(' ')
	}
	return b.String()
}

func classifyMessage(msg string) Outcome {
	switch {
	case strings.Contains(msg, "That's the right answer"):
		return OutcomeCorrect
	case strings.Contains(msg, "You gave an answer too recently"):
		return OutcomeRateLimited
	case strings.Contains(msg, "You don't seem to be solving the right level"),
		strings.Contains(msg, "already complete"):
		return OutcomeAlreadyCompleted
	case strings.Contains(msg, "That's not the right answer"):
		return OutcomeIncorrect
	default:
		return OutcomeUnknown
	}
}
