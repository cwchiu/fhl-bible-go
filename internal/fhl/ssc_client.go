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
	"strings"
)

// CommentarySearchFetcher retrieves ssc.php commentary search responses.
type CommentarySearchFetcher interface {
	FetchCommentarySearch(context.Context, SSCQuery) (SSCResponse, error)
}

// CommentarySearchClient retrieves and validates FHL ssc.php responses.
type CommentarySearchClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewCommentarySearchClient creates a production CommentarySearchClient
// using the FHL ssc.php endpoint. If httpClient is nil a default client
// with a safe redirect policy is used.
func NewCommentarySearchClient(httpClient *http.Client) *CommentarySearchClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(sscEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL ssc endpoint constant: %v", err))
	}
	return &CommentarySearchClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchCommentarySearch retrieves, decodes, and validates an ssc.php
// response. The chinesef field is trimmed of its trailing spaces.
func (c *CommentarySearchClient) FetchCommentarySearch(ctx context.Context, query SSCQuery) (SSCResponse, error) {
	if err := query.Validate(); err != nil {
		return SSCResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SSCResponse{}, fmt.Errorf("create ssc request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SSCResponse{}, fmt.Errorf("request ssc API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SSCResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// ssc.php may return text/html with valid JSON body — tolerate the mismatch.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SSCResponse{}, err
	}

	result, err := decodeSSCResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SSCResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SSCResponse{}, err
	}
	if err := ValidateSSCResponse(result); err != nil {
		return SSCResponse{}, err
	}
	for i := range result.Records {
		result.Records[i].ChineseF = strings.TrimSpace(result.Records[i].ChineseF)
	}
	return result, nil
}

func decodeSSCResponse(body []byte) (SSCResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SSCResponse
	if err := dec.Decode(&result); err != nil {
		return SSCResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SSCResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SSCResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
