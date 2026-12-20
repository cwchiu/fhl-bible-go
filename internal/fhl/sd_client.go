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

// DictFetcher retrieves sd.php dictionary responses.
type DictFetcher interface {
	FetchDict(context.Context, SDQuery) (SDResponse, error)
}

// DictClient retrieves and validates FHL sd.php responses.
type DictClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewDictClient creates a production DictClient using the FHL sd.php
// endpoint. If httpClient is nil a default client with a safe redirect
// policy is used.
func NewDictClient(httpClient *http.Client) *DictClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(sdEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL sd endpoint constant: %v", err))
	}
	return &DictClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchDict retrieves, decodes, and validates an sd.php response.
func (c *DictClient) FetchDict(ctx context.Context, query SDQuery) (SDResponse, error) {
	if err := query.Validate(); err != nil {
		return SDResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SDResponse{}, fmt.Errorf("create sd request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SDResponse{}, fmt.Errorf("request sd API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SDResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// sd.php may return text/html with valid JSON body — tolerate the mismatch.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SDResponse{}, err
	}

	result, err := decodeSDResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SDResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SDResponse{}, err
	}
	if err := ValidateSDResponse(result, query); err != nil {
		return SDResponse{}, err
	}
	return result, nil
}

func decodeSDResponse(body []byte) (SDResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SDResponse
	if err := dec.Decode(&result); err != nil {
		return SDResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SDResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SDResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
