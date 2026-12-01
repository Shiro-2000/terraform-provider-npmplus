// Package client is a small NPMplus API client using cookie based authentication.
//
// NPMplus does not hand out bearer tokens. POST /api/tokens answers with an
// httpOnly "__Host-Http-token" cookie which has to be replayed on every call, so the
// client keeps a cookie jar and transparently logs in again when the session expires.
package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

// SessionCookie is the cookie NPMplus uses to carry the session.
const SessionCookie = "__Host-Http-token"

var ErrNotFound = errors.New("not found")

type Config struct {
	URL                string
	Username           string
	Password           string
	TOTPCode           string
	InsecureSkipVerify bool
	CACertPEM          []byte
}

type Client struct {
	cfg  Config
	base *url.URL
	http *http.Client

	mu       sync.Mutex
	loggedIn bool

	schemaOnce sync.Once
	schema     *apiSchema
}

func New(cfg Config) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(cfg.URL, "/"))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("invalid NPMplus url %q", cfg.URL)
	}
	// NPMplus only issues its session cookie over https; refusing plain http also keeps the
	// login password from being sent in clear text.
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, fmt.Errorf("NPMplus url must use https, got %q", cfg.URL)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: cfg.InsecureSkipVerify} //nolint:gosec // user opt-in
	if len(cfg.CACertPEM) > 0 {
		pool, err := newCertPool(cfg.CACertPEM)
		if err != nil {
			return nil, err
		}
		tr.TLSClientConfig.RootCAs = pool
	}
	return &Client{
		cfg:  cfg,
		base: u,
		http: &http.Client{Jar: jar, Transport: tr, Timeout: 5 * time.Minute},
	}, nil
}

type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("NPMplus API returned HTTP %d: %s", e.Status, e.Message)
}

// Login authenticates and stores the session cookie in the jar.
func (c *Client) Login() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loginLocked()
}

func (c *Client) loginLocked() error {
	c.loggedIn = false
	var res struct {
		RequiresTotp bool   `json:"requiresTotp"`
		Expires      string `json:"expires"`
	}
	err := c.raw(http.MethodPost, "/api/tokens", map[string]string{
		"identity": c.cfg.Username,
		"secret":   c.cfg.Password,
	}, &res)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}
	if res.RequiresTotp {
		if c.cfg.TOTPCode == "" {
			return errors.New("login failed: the user has 2FA enabled, set totp_code (or NPMPLUS_TOTP_CODE)")
		}
		if err := c.raw(http.MethodPost, "/api/tokens/totp", map[string]string{"code": c.cfg.TOTPCode}, nil); err != nil {
			return fmt.Errorf("totp verification failed: %w", err)
		}
	}
	if !c.hasSessionCookie() {
		return fmt.Errorf("login succeeded but no %s cookie was stored; NPMplus must be reached via https", SessionCookie)
	}
	c.loggedIn = true
	return nil
}

func (c *Client) hasSessionCookie() bool {
	for _, ck := range c.http.Jar.Cookies(c.base) {
		if ck.Name == SessionCookie {
			return true
		}
	}
	return false
}

// Do performs an authenticated JSON request. out may be nil.
func (c *Client) Do(method, path string, in, out any) error {
	c.mu.Lock()
	if !c.loggedIn || !c.hasSessionCookie() {
		if err := c.loginLocked(); err != nil {
			c.mu.Unlock()
			return err
		}
	}
	c.mu.Unlock()

	err := c.raw(method, path, in, out)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized {
		// Session expired or was revoked: log in again once and retry.
		c.mu.Lock()
		if lerr := c.loginLocked(); lerr != nil {
			c.mu.Unlock()
			return lerr
		}
		c.mu.Unlock()
		return c.raw(method, path, in, out)
	}
	return err
}

func (c *Client) raw(method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base.String()+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%w: %s %s", ErrNotFound, method, path)
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		msg := strings.TrimSpace(string(data))
		if json.Unmarshal(data, &e) == nil && e.Error.Message != "" {
			msg = e.Error.Message
		}
		return &APIError{Status: resp.StatusCode, Message: msg}
	}
	if out != nil && len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decoding response of %s %s: %w", method, path, err)
		}
	}
	return nil
}
