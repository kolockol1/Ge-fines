package police

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"ge-fines/internal/config"
)

// Fine is one detected penalty row/block.
type Fine struct {
	ID   string
	Text string
}

// Client fetches and parses the police.ge (or configured) page.
type Client struct {
	cfg    *config.Config
	client *http.Client
}

func NewClient(cfg *config.Config) *Client {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.TLSSkipVerify,
		},
	}
	return &Client{
		cfg: cfg,
		client: &http.Client{
			Timeout:   cfg.HTTPTimeout,
			Transport: tr,
		},
	}
}

// ListFines performs the HTTP request and returns fines matching the configured selectors.
func (c *Client) ListFines(plate string) ([]Fine, error) {
	escaped := url.QueryEscape(plate)
	reqURL := strings.ReplaceAll(c.cfg.URLTemplate, "{plate}", escaped)
	reqURL = strings.ReplaceAll(reqURL, "{plate_raw}", plate)

	var body io.Reader
	method := c.cfg.RequestMethod
	if method == "POST" {
		form := url.Values{}
		for k, v := range c.cfg.AdditionalForm {
			v = strings.ReplaceAll(strings.ReplaceAll(v, "{plate}", escaped), "{plate_raw}", plate)
			form.Set(k, v)
		}
		if c.cfg.PostBody != "" {
			raw := strings.ReplaceAll(strings.ReplaceAll(c.cfg.PostBody, "{plate}", escaped), "{plate_raw}", plate)
			extra, err := url.ParseQuery(raw)
			if err != nil {
				return nil, fmt.Errorf("POLICE_POST_BODY: %w", err)
			}
			for k, vals := range extra {
				for _, v := range vals {
					form.Add(k, v)
				}
			}
		}
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequest(method, reqURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en,ka;q=0.9")
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(slurp)))
	}

	html, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return nil, err
	}

	var out []Fine
	sel := doc.Find(c.cfg.FineListSelector)
	sel.Each(func(i int, s *goquery.Selection) {
		id := ""
		if c.cfg.FineIDSelector != "" {
			id = strings.TrimSpace(s.Find(c.cfg.FineIDSelector).First().Text())
		}
		textSel := s
		if c.cfg.FineTextSelector != "" {
			textSel = s.Find(c.cfg.FineTextSelector).First()
		}
		text := strings.TrimSpace(textSel.Text())
		text = strings.Join(strings.Fields(text), " ")
		if id == "" {
			id = stableID(text, i)
		}
		if text == "" && id == "" {
			return
		}
		if text == "" {
			text = id
		}
		out = append(out, Fine{ID: id, Text: text})
	})
	return out, nil
}

func stableID(text string, index int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%d|%s", index, text)))
	return hex.EncodeToString(h[:16])
}

// WarmupDelay helps avoid hammering the origin on startup.
func WarmupDelay() {
	time.Sleep(500 * time.Millisecond)
}
