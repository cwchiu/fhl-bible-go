package fhl

import (
	"context"
	"fmt"
	"net/http"
)

// DictTopFetcher retrieves flash.php frequency-list responses.
type DictTopFetcher interface {
	FetchDictTop(context.Context, DictTopQuery) (DictTopResponse, error)
}

// DictTopClient retrieves and parses FHL flash.php HTML responses.
type DictTopClient struct {
	httpClient       *http.Client
	endpoint         string
	maxResponseBytes int64
}

// NewDictTopClient creates a production DictTopClient using the FHL
// flash.php endpoint. If httpClient is nil a default client with a safe
// redirect policy is used.
func NewDictTopClient(httpClient *http.Client) *DictTopClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	return &DictTopClient{
		httpClient:       httpClient,
		endpoint:         flashEndpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchDictTop requests the frequency list from flash.php and parses the
// HTML response.
func (c *DictTopClient) FetchDictTop(ctx context.Context, query DictTopQuery) (DictTopResponse, error) {
	endpoint, err := query.URL()
	if err != nil {
		return DictTopResponse{}, err
	}
	// query.URL uses the production endpoint; honor a custom endpoint
	// (tests) by swapping the base.
	if c.endpoint != flashEndpoint {
		endpoint = c.endpoint + endpoint[len(flashEndpoint):]
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return DictTopResponse{}, fmt.Errorf("create flash request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return DictTopResponse{}, fmt.Errorf("request flash API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return DictTopResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return DictTopResponse{}, err
	}
	return ParseDictTopHTML(body, query)
}
