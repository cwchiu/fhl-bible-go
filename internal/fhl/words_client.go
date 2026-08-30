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

// WordAnalysisFetcher retrieves qp.php word analysis responses.
type WordAnalysisFetcher interface {
	FetchWordAnalysis(context.Context, QPQuery) (QPResponse, error)
}

// WordAnalysisClient retrieves and validates FHL qp.php responses.
type WordAnalysisClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewWordAnalysisClient creates a production WordAnalysisClient using the FHL
// qp.php endpoint. If httpClient is nil a default client with a safe redirect
// policy is used.
func NewWordAnalysisClient(httpClient *http.Client) *WordAnalysisClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(qpEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL qp endpoint constant: %v", err))
	}
	return &WordAnalysisClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchWordAnalysis retrieves, decodes, and validates a qp.php response.
func (c *WordAnalysisClient) FetchWordAnalysis(ctx context.Context, query QPQuery) (QPResponse, error) {
	if err := query.Validate(); err != nil {
		return QPResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return QPResponse{}, fmt.Errorf("create qp request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return QPResponse{}, fmt.Errorf("request qp API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return QPResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// qp.php may return text/html with valid JSON body — tolerate the mismatch.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return QPResponse{}, err
	}

	result, err := decodeQPResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return QPResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return QPResponse{}, err
	}
	if err := ValidateQPResponse(result); err != nil {
		return QPResponse{}, err
	}
	return result, nil
}

func decodeQPResponse(body []byte) (QPResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result QPResponse
	if err := dec.Decode(&result); err != nil {
		return QPResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return QPResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return QPResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
