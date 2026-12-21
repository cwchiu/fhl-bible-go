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

// ReferenceFetcher retrieves qsb.php reference-string responses.
type ReferenceFetcher interface {
	FetchReference(context.Context, QSBQuery) (QSBResponse, error)
}

// ReferenceClient retrieves and validates FHL qsb.php responses.
type ReferenceClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewReferenceClient creates a production ReferenceClient using the FHL
// qsb.php endpoint. If httpClient is nil a default client with a safe
// redirect policy is used.
func NewReferenceClient(httpClient *http.Client) *ReferenceClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(qsbEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL qsb endpoint constant: %v", err))
	}
	return &ReferenceClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchReference retrieves, decodes, and validates a qsb.php response.
// qsb.php returns truncated (invalid) JSON for unparseable reference
// strings; that surfaces as ErrInvalidQSBResponse so callers can show a
// friendly format hint instead of a raw JSON error.
func (c *ReferenceClient) FetchReference(ctx context.Context, query QSBQuery) (QSBResponse, error) {
	if err := query.Validate(); err != nil {
		return QSBResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return QSBResponse{}, fmt.Errorf("create qsb request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return QSBResponse{}, fmt.Errorf("request qsb API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return QSBResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return QSBResponse{}, err
	}

	result, err := decodeQSBResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return QSBResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return QSBResponse{}, err
	}
	if err := ValidateQSBResponse(result); err != nil {
		return QSBResponse{}, err
	}
	return result, nil
}

func decodeQSBResponse(body []byte) (QSBResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result QSBResponse
	if err := dec.Decode(&result); err != nil {
		return QSBResponse{}, fmt.Errorf("%w: %w", ErrInvalidQSBResponse, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return QSBResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidQSBResponse)
		}
		return QSBResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidQSBResponse, err)
	}
	return result, nil
}
