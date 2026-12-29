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
	// seMaxPages caps auto-pagination requests even if upstream keeps
	// returning full pages of duplicates (issue #55).
	seMaxPages = seMaxAllRecords/sePageSize + 2
)

// FetchSearch retrieves, decodes, and validates an se.php response, and
// fills the pagination metadata (total_count/offset/limit/has_more/
// truncated). Count-only queries ignore Limit/Offset so the total is
// never truncated. Limit=0 returns all matches by paging upstream in
// sePageSize batches. A bounded page that may not be the last one costs
// one extra count-only upstream request to learn the exact total.
func (c *SearchClient) FetchSearch(ctx context.Context, query SEQuery) (SEResponse, error) {
	if err := query.Validate(); err != nil {
		return SEResponse{}, err
	}
	if query.Aggregate.Mode() != AggregateNone {
		return c.fetchSearchAggregate(ctx, query)
	}
	if query.CountOnly {
		countQuery := query
		countQuery.Limit = 0
		countQuery.Offset = 0
		result, err := c.fetchSearchPage(ctx, countQuery)
		if err != nil {
			return SEResponse{}, err
		}
		result.Status = "success"
		result.TotalCount = result.RecordCount
		result.Offset = 0
		result.Limit = 0
		result.HasMore = false
		result.Truncated = false
		result.CountMethod = "distinct_bible_verse"
		return result, nil
	}
	if query.Limit == 0 {
		return c.fetchSearchAll(ctx, query)
	}
	result, err := c.fetchSearchPage(ctx, query)
	if err != nil {
		return SEResponse{}, err
	}
	result.Offset = query.Offset
	result.Limit = query.Limit
	// A short non-empty page (or an empty first page) is provably the
	// last one, so the total is known without another request.
	if len(result.Records) < query.Limit && (len(result.Records) > 0 || query.Offset == 0) {
		result.TotalCount = query.Offset + len(result.Records)
	} else {
		total, err := c.fetchSearchTotal(ctx, query)
		if err != nil {
			return SEResponse{}, err
		}
		result.TotalCount = total
	}
	result.HasMore = query.Offset+len(result.Records) < result.TotalCount
	result.Truncated = result.HasMore
	return result, nil
}

// fetchSearchAggregate pages through all matches index-only and counts
// them per book or per chapter, returning a small aggregate response
// instead of every matching verse.
func (c *SearchClient) fetchSearchAggregate(ctx context.Context, query SEQuery) (SEResponse, error) {
	var records []SearchRec
	var first SEResponse
	for offset, pages := 0, 0; ; offset, pages = offset+sePageSize, pages+1 {
		if pages >= seMaxPages {
			return SEResponse{}, fmt.Errorf("search pagination exceeded %d pages; narrow the query", seMaxPages)
		}
		page := query
		page.Aggregate = AggregateOptions{}
		page.CountOnly = false
		page.IndexOnly = true
		page.Limit = sePageSize
		page.Offset = offset
		result, err := c.fetchSearchPage(ctx, page)
		if err != nil {
			return SEResponse{}, err
		}
		if offset == 0 {
			first = result
		}
		records = append(records, result.Records...)
		if len(records) > seMaxAllRecords {
			return SEResponse{}, fmt.Errorf(
				"search matched more than %d records; narrow the query with --range or --from-book/--to-book",
				seMaxAllRecords)
		}
		if len(result.Records) < sePageSize {
			break
		}
	}
	aggregate, total, truncated := aggregateRecords(records, query.Aggregate, resolveCanonicalBook)
	return SEResponse{
		Status:      "success",
		Orig:        first.Orig,
		Key:         first.Key,
		RecordCount: total,
		TotalCount:  total,
		Truncated:   truncated,
		CountMethod: "distinct_bible_verse",
		Aggregate:   aggregate,
	}, nil
}

// fetchSearchTotal returns the exact match count via a count-only request
// with the same search parameters.
func (c *SearchClient) fetchSearchTotal(ctx context.Context, query SEQuery) (int, error) {
	countQuery := query
	countQuery.CountOnly = true
	countQuery.IndexOnly = false
	countQuery.Limit = 0
	countQuery.Offset = 0
	result, err := c.fetchSearchPage(ctx, countQuery)
	if err != nil {
		return 0, fmt.Errorf("fetch search total count: %w", err)
	}
	return result.RecordCount, nil
}

func (c *SearchClient) fetchSearchAll(ctx context.Context, query SEQuery) (SEResponse, error) {
	var combined SEResponse
	seen := make(map[string]struct{})
	duplicates := 0
	offset := query.Offset
	for pages := 0; ; pages++ {
		if pages >= seMaxPages {
			return SEResponse{}, fmt.Errorf("search pagination exceeded %d pages; narrow the query with --limit, --range, or --from-book/--to-book", seMaxPages)
		}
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
		added := 0
		for _, rec := range result.Records {
			key := fmt.Sprintf("%d|%s|%d|%d", rec.ID, rec.English, rec.Chapter, rec.Verse)
			if _, dup := seen[key]; dup {
				duplicates++
				continue
			}
			seen[key] = struct{}{}
			added++
			combined.Records = append(combined.Records, rec)
			if len(combined.Records) > seMaxAllRecords {
				return SEResponse{}, fmt.Errorf(
					"search matched more than %d records; narrow the query with --limit, --range, or --from-book/--to-book",
					seMaxAllRecords)
			}
		}
		// A full page adding nothing new means upstream is repeating
		// itself; stop instead of paging forever.
		if len(result.Records) < sePageSize || added == 0 {
			break
		}
		offset += sePageSize
	}
	combined.Status = "success"
	combined.RecordCount = len(combined.Records)
	combined.Offset = query.Offset
	combined.Limit = 0
	// Paging ran to the end, so nothing is truncated. Without duplicate
	// records the total is exact; otherwise ask upstream for it.
	if duplicates == 0 {
		combined.TotalCount = query.Offset + len(combined.Records)
	} else {
		total, err := c.fetchSearchTotal(ctx, query)
		if err != nil {
			return SEResponse{}, err
		}
		combined.TotalCount = total
	}
	combined.HasMore = false
	combined.Truncated = false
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
