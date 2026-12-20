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

// CommentaryFetcher retrieves sc.php commentary responses.
type CommentaryFetcher interface {
	FetchCommentary(context.Context, SCQuery) (SCResponse, error)
	FetchCommentarySources(ctx context.Context, simplified bool) (SCValidBookResponse, error)
}

// CommentaryClient retrieves FHL sc.php commentary using the fixed endpoint.
type CommentaryClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewCommentaryClient creates a production CommentaryClient using the FHL sc.php endpoint.
// If httpClient is nil a default client with a safe redirect policy is used.
func NewCommentaryClient(httpClient *http.Client) *CommentaryClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(scEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL sc endpoint constant: %v", err))
	}
	return &CommentaryClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchCommentary retrieves, decodes, and validates an sc.php response.
func (c *CommentaryClient) FetchCommentary(ctx context.Context, query SCQuery) (SCResponse, error) {
	if err := query.Validate(); err != nil {
		return SCResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SCResponse{}, fmt.Errorf("create sc request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SCResponse{}, fmt.Errorf("request sc API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SCResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// sc.php may also return text/html with valid JSON; apply the same
	// tolerant content-type policy as the qb.php client.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SCResponse{}, err
	}

	result, err := decodeSCResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SCResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SCResponse{}, err
	}
	if err := ValidateSCResponse(result); err != nil {
		return SCResponse{}, err
	}
	return result, nil
}

func decodeSCResponse(body []byte) (SCResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SCResponse
	if err := dec.Decode(&result); err != nil {
		return SCResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SCResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SCResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}

// FetchCommentarySources retrieves the valid commentary source list
// (sc.php?validbook=1), decodes, and validates it.
func (c *CommentaryClient) FetchCommentarySources(ctx context.Context, simplified bool) (SCValidBookResponse, error) {
	reqURL := validBookURLForEndpoint(c.endpoint, simplified)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SCValidBookResponse{}, fmt.Errorf("create sc validbook request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SCValidBookResponse{}, fmt.Errorf("request sc validbook API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SCValidBookResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SCValidBookResponse{}, err
	}

	result, err := decodeSCValidBookResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SCValidBookResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SCValidBookResponse{}, err
	}
	if err := ValidateSCValidBookResponse(result); err != nil {
		return SCValidBookResponse{}, err
	}
	return result, nil
}

func decodeSCValidBookResponse(body []byte) (SCValidBookResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SCValidBookResponse
	if err := dec.Decode(&result); err != nil {
		return SCValidBookResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SCValidBookResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SCValidBookResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
