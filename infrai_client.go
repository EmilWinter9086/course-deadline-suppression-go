package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const apiBase = "https://api.infrai.cc"

// The Go spelling of the documented call idiom is infrai.email.send.

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type InfraiError struct {
	Status int
	Body   string
}

func (e *InfraiError) Error() string {
	return fmt.Sprintf("infrai request failed (%d): %s", e.Status, e.Body)
}

type InfraiClient struct {
	key        string
	httpClient *http.Client
}

func NewInfraiClient() (*InfraiClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &InfraiClient{key: key, httpClient: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *InfraiClient) request(ctx context.Context, method, path string, body []byte) (json.RawMessage, error) {
	for attempt := 0; attempt < 4; attempt++ {
		var reader io.Reader
		if body != nil {
			reader = strings.NewReader(string(body))
		}
		req, err := http.NewRequestWithContext(ctx, method, apiBase+path, reader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		payload, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		var env envelope
		if err := json.Unmarshal(payload, &env); err != nil {
			return nil, &InfraiError{Status: res.StatusCode, Body: string(payload)}
		}
		if !env.OK {
			if res.StatusCode == http.StatusTooManyRequests {
				wait := time.Duration(1<<attempt) * time.Second
				if value, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && value > 0 {
					wait = time.Duration(value) * time.Second
				}
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return nil, ctx.Err()
				case <-timer.C:
				}
				continue
			}
			return nil, &InfraiError{Status: res.StatusCode, Body: string(env.Error)}
		}
		return env.Data, nil
	}
	return nil, fmt.Errorf("request retry limit reached")
}

func (c *InfraiClient) SuppressionCheck(ctx context.Context, email string) (bool, error) {
	data, err := c.request(ctx, http.MethodGet, "/v1/email/suppression/check/"+url.PathEscape(email), nil)
	if err != nil {
		return false, err
	}
	var result struct {
		Suppressed bool `json:"suppressed"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return false, err
	}
	return result.Suppressed, nil
}

func (c *InfraiClient) Send(ctx context.Context, to, subject, body string) (string, error) {
	payload, _ := json.Marshal(map[string]string{"to": to, "subject": subject, "body": body})
	data, err := c.request(ctx, http.MethodPost, "/v1/email/send", payload)
	if err != nil {
		return "", err
	}
	var result struct {
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	return result.MessageID, nil
}
