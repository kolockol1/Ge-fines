package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds runtime settings from the environment.
type Config struct {
	TelegramBotToken string
	TelegramChatID   string

	Plate string

	PollInterval time.Duration

	// HTTP client
	HTTPTimeout   time.Duration
	UserAgent     string
	TLSSkipVerify bool

	// Police request: URL template must contain {plate} or body must (for POST).
	RequestMethod  string // GET or POST
	URLTemplate    string
	PostBody       string // application/x-www-form-urlencoded; {plate} replaced
	AdditionalForm map[string]string

	// Parsing
	FineListSelector string // goquery selector for each fine row/block
	FineIDSelector   string // optional, relative to each match; if empty, hash row text
	FineTextSelector string // optional, relative; used in message preview

	StateFilePath string
}

func Load() (*Config, error) {
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}
	chat := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))
	if chat == "" {
		return nil, fmt.Errorf("TELEGRAM_CHAT_ID is required (numeric ID or @channelusername for public channels)")
	}
	plate := strings.TrimSpace(os.Getenv("CAR_PLATE"))
	if plate == "" {
		return nil, fmt.Errorf("CAR_PLATE is required (vehicle registration as you enter it on the site)")
	}

	poll := getenvDuration("POLL_INTERVAL", 1*time.Hour)
	timeout := getenvDuration("HTTP_TIMEOUT", 45*time.Second)

	method := strings.ToUpper(strings.TrimSpace(getenv("POLICE_REQUEST_METHOD", "GET")))
	if method != "GET" && method != "POST" {
		return nil, fmt.Errorf("POLICE_REQUEST_METHOD must be GET or POST")
	}

	// Default includes a placeholder so GET validates; replace the query key (e.g. plate=) using DevTools → Network.
	urlTpl := strings.TrimSpace(getenv("POLICE_URL_TEMPLATE", "https://police.ge/protocol/index.php?lang=en&plate={plate_raw}"))
	postBody := strings.TrimSpace(os.Getenv("POLICE_FORM_EXTRA_BODY"))
	if postBody == "" {
		postBody = strings.TrimSpace(os.Getenv("POLICE_POST_BODY"))
	}

	additional := parseAdditionalForm(os.Getenv("POLICE_FORM_EXTRA"))

	cfg := &Config{
		TelegramBotToken: token,
		TelegramChatID:   chat,
		Plate:            plate,
		PollInterval:     poll,
		HTTPTimeout:      timeout,
		UserAgent:        getenv("HTTP_USER_AGENT", "GeFinesBot/1.0 (+https://github.com)"),
		TLSSkipVerify:    getenvBool("HTTP_TLS_INSECURE_SKIP_VERIFY", false),
		RequestMethod:    method,
		URLTemplate:      urlTpl,
		PostBody:         postBody,
		AdditionalForm:   additional,
		FineListSelector: strings.TrimSpace(os.Getenv("POLICE_FINE_LIST_SELECTOR")),
		FineIDSelector:   strings.TrimSpace(os.Getenv("POLICE_FINE_ID_SELECTOR")),
		FineTextSelector: strings.TrimSpace(os.Getenv("POLICE_FINE_TEXT_SELECTOR")),
		StateFilePath:    getenv("STATE_FILE", "data/state.json"),
	}

	if cfg.RequestMethod == "GET" && !containsPlatePlaceholder(cfg.URLTemplate) {
		return nil, fmt.Errorf("POLICE_URL_TEMPLATE must contain {plate} or {plate_raw} for GET requests")
	}
	if cfg.RequestMethod == "POST" && !postHasPlate(cfg) {
		return nil, fmt.Errorf("for POST, include {plate} or {plate_raw} in POLICE_URL_TEMPLATE, POLICE_POST_BODY / POLICE_FORM_EXTRA_BODY, or POLICE_FORM_EXTRA values")
	}
	if cfg.FineListSelector == "" {
		return nil, fmt.Errorf("POLICE_FINE_LIST_SELECTOR is required (CSS selector for each fine row from DevTools)")
	}

	return cfg, nil
}

func getenv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func getenvBool(key string, def bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func getenvDuration(key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

// parseAdditionalForm parses KEY=VAL pairs separated by & or ; (values may be URL-encoded).
func parseAdditionalForm(s string) map[string]string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	out := make(map[string]string)
	sep := "&"
	if strings.Contains(s, ";") && !strings.Contains(s, "&") {
		sep = ";"
	}
	for _, part := range strings.Split(s, sep) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}

// DebugString returns non-secret summary for logs.
func (c *Config) DebugString() string {
	return fmt.Sprintf("plate=%q poll=%s method=%s urlTpl_len=%d listSel=%q state=%q",
		c.Plate, c.PollInterval, c.RequestMethod, len(c.URLTemplate), c.FineListSelector, c.StateFilePath)
}

func containsPlatePlaceholder(s string) bool {
	return strings.Contains(s, "{plate}") || strings.Contains(s, "{plate_raw}")
}

func postHasPlate(cfg *Config) bool {
	if containsPlatePlaceholder(cfg.URLTemplate) {
		return true
	}
	if containsPlatePlaceholder(cfg.PostBody) {
		return true
	}
	for _, v := range cfg.AdditionalForm {
		if containsPlatePlaceholder(v) {
			return true
		}
	}
	return false
}
