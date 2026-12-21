package fhl

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// DictKeywordFetcher retrieves sdict.php reverse-lookup responses.
type DictKeywordFetcher interface {
	FetchDictKeyword(context.Context, DictKeywordQuery) (DictKeywordResponse, error)
}

// DictKeywordClient retrieves and parses FHL sdict.php HTML responses.
type DictKeywordClient struct {
	httpClient       *http.Client
	endpoint         string
	maxResponseBytes int64
}

// NewDictKeywordClient creates a production DictKeywordClient using the
// FHL sdict.php endpoint. If httpClient is nil a default client with a
// safe redirect policy is used.
func NewDictKeywordClient(httpClient *http.Client) *DictKeywordClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	return &DictKeywordClient{
		httpClient:       httpClient,
		endpoint:         sdictEndpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchDictKeyword posts the keyword form to sdict.php and parses the
// HTML response, discarding the licensed 浸宣 section.
func (c *DictKeywordClient) FetchDictKeyword(ctx context.Context, query DictKeywordQuery) (DictKeywordResponse, error) {
	form, err := query.Form()
	if err != nil {
		return DictKeywordResponse{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint,
		strings.NewReader(form.Encode()))
	if err != nil {
		return DictKeywordResponse{}, fmt.Errorf("create sdict request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return DictKeywordResponse{}, fmt.Errorf("request sdict API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return DictKeywordResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return DictKeywordResponse{}, err
	}
	return ParseDictKeywordHTML(body, query)
}
