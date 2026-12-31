package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type apiEnvelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type InfraiError struct {
	Status int
	Detail string
}

func (e *InfraiError) Error() string {
	return fmt.Sprintf("infrai response %d: %s", e.Status, e.Detail)
}

type Client struct {
	baseURL, key string
	httpClient   *http.Client
}

const realtimeChannelCreateCapability = "infrai.realtime.channel.create"

func NewClient(baseURL, key string) *Client {
	return &Client{baseURL: baseURL, key: key, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) request(ctx context.Context, method, path string, body any, result any) error {
	var rawBody []byte
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rawBody = raw
	}
	for attempt := 0; attempt < 4; attempt++ {
		var payload io.Reader
		if rawBody != nil {
			payload = bytes.NewReader(rawBody)
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "fieldservice-dashboard")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		raw, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env apiEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return fmt.Errorf("decode envelope: %w", err)
		}
		if !env.OK {
			return &InfraiError{Status: resp.StatusCode, Detail: string(env.Error)}
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			delay := time.Duration(1<<attempt) * 200 * time.Millisecond
			if value := resp.Header.Get("Retry-After"); value != "" {
				if seconds, e := strconv.Atoi(value); e == nil {
					delay = time.Duration(seconds) * time.Second
				}
			}
			time.Sleep(delay)
			continue
		}
		if resp.StatusCode >= 500 {
			return fmt.Errorf("infrai server response %d", resp.StatusCode)
		}
		if result != nil {
			return json.Unmarshal(env.Data, result)
		}
		return nil
	}
	return fmt.Errorf("request retry budget exhausted")
}

type statusEvent struct{ Channel, Event, Data, AccountID string }

func (c *Client) CreateChannel(ctx context.Context, channel string) error {
	_ = realtimeChannelCreateCapability
	return c.request(ctx, http.MethodPost, "/v1/realtime/channel/create", map[string]any{"channel": channel, "type": "fieldservice", "vendor": "infrai"}, nil)
}

func (c *Client) PublishStatus(ctx context.Context, event statusEvent) error {
	return c.request(ctx, http.MethodPost, "/v1/realtime/publish", map[string]string{"channel": event.Channel, "event": event.Event, "data": event.Data, "account_id": event.AccountID}, nil)
}

func (c *Client) QueryMetrics(ctx context.Context, result any) error {
	query := url.Values{}
	query.Set("name", "fieldservice.device.status")
	query.Set("agg", "count")
	return c.request(ctx, http.MethodGet, "/v1/metrics/query?"+query.Encode(), nil, result)
}
