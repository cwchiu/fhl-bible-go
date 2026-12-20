package fhl

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// SearchFetcher retrieves se.php verse search responses.
type SearchFetcher interface {
	FetchSearch(context.Context, SEQuery) (SEResponse, error)
}

// SearchClient retrieves and validates FHL se.php responses.
type SearchClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewSearchClient creates a production SearchClient using the FHL se.php
// endpoint. If httpClient is nil a default client with a safe redirect
// policy is used.
func NewSearchClient(httpClient *http.Client) *SearchClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(seEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL se endpoint constant: %v", err))
	}
	return &SearchClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchSearch retrieves, decodes, and validates an se.php response.
func (c *SearchClient) FetchSearch(ctx context.Context, query SEQuery) (SEResponse, error) {
	if err := query.Validate(); err != nil {
		return SEResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SEResponse{}, fmt.Errorf("create se request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SEResponse{}, fmt.Errorf("request se API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SEResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// se.php may return text/html with valid JSON body — tolerate the mismatch.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SEResponse{}, err
	}

	result, err := decodeSEResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SEResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SEResponse{}, err
	}
	if err := ValidateSEResponse(result, query); err != nil {
		return SEResponse{}, err
	}
	return result, nil
}

func decodeSEResponse(body []byte) (SEResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SEResponse
	if err := dec.Decode(&result); err != nil {
		return SEResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SEResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SEResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
