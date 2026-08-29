package fhl

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

const (
	maxResponseBytes = 4 << 20 // 4 MiB
	userAgent        = "fhl-bible-go/0.1"
)

// Fetcher retrieves qb.php verse responses.
type Fetcher interface {
	Fetch(context.Context, QBQuery) (QBResponse, error)
}

// Client retrieves and validates FHL qb.php responses using the fixed endpoint.
type Client struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewClient creates a production Client using the FHL qb.php endpoint.
// If httpClient is nil a default client with a safe redirect policy is used.
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(qbEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL qb endpoint constant: %v", err))
	}
	return &Client{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

func rejectUnsafeRedirect(req *http.Request, _ []*http.Request) error {
	if req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Host, "bible.fhl.net") {
		return fmt.Errorf("redirect outside FHL HTTPS endpoint is not allowed")
	}
	return nil
}

// Fetch retrieves, decodes, and validates a qb.php response.
func (c *Client) Fetch(ctx context.Context, query QBQuery) (QBResponse, error) {
	if err := query.Validate(); err != nil {
		return QBResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return QBResponse{}, fmt.Errorf("create qb request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return QBResponse{}, fmt.Errorf("request qb API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return QBResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// Some FHL versions (e.g. ncv) return Content-Type: text/html even though
	// the body is valid JSON. Record the mismatch but still attempt decoding;
	// only surface the content-type error if JSON parsing also fails.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return QBResponse{}, err
	}

	result, err := decodeQBResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return QBResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return QBResponse{}, err
	}
	if err := ValidateQBResponse(result, query); err != nil {
		return QBResponse{}, err
	}
	return result, nil
}

func requireJSONContentType(value string) error {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil || (mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json")) {
		return fmt.Errorf("%w: got %q", ErrInvalidContentType, value)
	}
	return nil
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read qb response: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%w: limit is %d bytes", ErrResponseTooLarge, limit)
	}
	return body, nil
}

func decodeQBResponse(body []byte) (QBResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result QBResponse
	if err := dec.Decode(&result); err != nil {
		return QBResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	// Reject trailing JSON values.
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return QBResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return QBResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
