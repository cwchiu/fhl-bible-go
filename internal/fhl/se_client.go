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

const (
	// sePageSize is the largest page se.php returns in one request; larger
	// result sets fail upstream with "record count > 500".
	sePageSize = 500
	// seMaxAllRecords caps limit=0 auto-pagination as a safety bound.
	seMaxAllRecords = 20000
)

// FetchSearch retrieves, decodes, and validates an se.php response.
// Count-only queries ignore Limit/Offset so the total is never truncated.
// Limit=0 returns all matches by paging upstream in sePageSize batches.
func (c *SearchClient) FetchSearch(ctx context.Context, query SEQuery) (SEResponse, error) {
	if err := query.Validate(); err != nil {
		return SEResponse{}, err
	}
	if query.CountOnly {
		query.Limit = 0
		query.Offset = 0
		result, err := c.fetchSearchPage(ctx, query)
		if err != nil {
			return SEResponse{}, err
		}
		result.Status = "success"
		return result, nil
	}
	if query.Limit == 0 {
		return c.fetchSearchAll(ctx, query)
	}
	return c.fetchSearchPage(ctx, query)
}

func (c *SearchClient) fetchSearchAll(ctx context.Context, query SEQuery) (SEResponse, error) {
	var combined SEResponse
	seen := make(map[string]struct{})
	offset := query.Offset
	for {
		page := query
		page.Limit = sePageSize
		page.Offset = offset
		result, err := c.fetchSearchPage(ctx, page)
		if err != nil {
			return SEResponse{}, err
		}
		if offset == query.Offset {
			combined = result
			combined.Records = nil
		}
		for _, rec := range result.Records {
			key := fmt.Sprintf("%d|%s|%d|%d", rec.ID, rec.English, rec.Chapter, rec.Verse)
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			combined.Records = append(combined.Records, rec)
			if len(combined.Records) > seMaxAllRecords {
				return SEResponse{}, fmt.Errorf(
					"search matched more than %d records; narrow the query with --limit, --range, or --from-book/--to-book",
					seMaxAllRecords)
			}
		}
		if len(result.Records) < sePageSize {
			break
		}
		offset += sePageSize
	}
	combined.Status = "success"
	combined.RecordCount = len(combined.Records)
	return combined, nil
}

func (c *SearchClient) fetchSearchPage(ctx context.Context, query SEQuery) (SEResponse, error) {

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
		return SEResponse{}, httpStatusError(resp)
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
