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

// ApocryphaFetcher retrieves qsub.php/sesub.php apocrypha responses.
type ApocryphaFetcher interface {
	FetchApocrypha(context.Context, QSubQuery) (QSubResponse, error)
	FetchApocryphaSearch(context.Context, SESubQuery) (SESubResponse, error)
}

// ApocryphaClient retrieves and validates FHL qsub.php/sesub.php responses.
type ApocryphaClient struct {
	httpClient       *http.Client
	qsubEndpoint     *url.URL
	sesubEndpoint    *url.URL
	maxResponseBytes int64
}

// NewApocryphaClient creates a production ApocryphaClient using the FHL
// qsub.php/sesub.php endpoints. If httpClient is nil a default client with
// a safe redirect policy is used.
func NewApocryphaClient(httpClient *http.Client) *ApocryphaClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	qsub, err := url.Parse(qsubEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL qsub endpoint constant: %v", err))
	}
	sesub, err := url.Parse(sesubEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL sesub endpoint constant: %v", err))
	}
	return &ApocryphaClient{
		httpClient:       httpClient,
		qsubEndpoint:     qsub,
		sesubEndpoint:    sesub,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchApocrypha retrieves, decodes, and validates a qsub.php response.
// With version chdc the HTML markup in bible_text is stripped so both
// text and JSON output carry plain verse text.
func (c *ApocryphaClient) FetchApocrypha(ctx context.Context, query QSubQuery) (QSubResponse, error) {
	if err := query.Validate(); err != nil {
		return QSubResponse{}, err
	}
	body, contentTypeErr, err := c.get(ctx, query.urlForEndpoint(c.qsubEndpoint), "qsub")
	if err != nil {
		return QSubResponse{}, err
	}
	result, err := decodeApocryphaResponse[QSubResponse](body)
	if err != nil {
		if contentTypeErr != nil {
			return QSubResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return QSubResponse{}, err
	}
	if query.Version == ApocryphaVersionCHDC {
		for i := range result.Records {
			result.Records[i].BibleText = stripHTMLTags(result.Records[i].BibleText)
		}
	}
	if err := ValidateQSubResponse(result); err != nil {
		return QSubResponse{}, err
	}
	return result, nil
}

// FetchApocryphaSearch retrieves, decodes, and validates a sesub.php
// response. With version chdc the HTML markup in bible_text is stripped.
func (c *ApocryphaClient) FetchApocryphaSearch(ctx context.Context, query SESubQuery) (SESubResponse, error) {
	if err := query.Validate(); err != nil {
		return SESubResponse{}, err
	}
	if query.Aggregate.Mode() != AggregateNone {
		return c.fetchApocryphaAggregate(ctx, query)
	}
	return c.fetchApocryphaSearchPage(ctx, query)
}

// fetchApocryphaAggregate pages through all matches index-only and
// counts them per book or per chapter.
func (c *ApocryphaClient) fetchApocryphaAggregate(ctx context.Context, query SESubQuery) (SESubResponse, error) {
	var records []SearchRec
	for offset, pages := 0, 0; ; offset, pages = offset+sePageSize, pages+1 {
		if pages >= seMaxPages {
			return SESubResponse{}, fmt.Errorf("search pagination exceeded %d pages; narrow the query", seMaxPages)
		}
		page := query
		page.Aggregate = AggregateOptions{}
		page.CountOnly = false
		page.IndexOnly = true
		page.Limit = sePageSize
		page.Offset = offset
		result, err := c.fetchApocryphaSearchPage(ctx, page)
		if err != nil {
			return SESubResponse{}, err
		}
		records = append(records, result.Records...)
		if len(records) > seMaxAllRecords {
			return SESubResponse{}, fmt.Errorf(
				"search matched more than %d records; narrow the query with --from-book/--to-book",
				seMaxAllRecords)
		}
		if len(result.Records) < sePageSize {
			break
		}
	}
	aggregate, total, truncated := aggregateRecords(records, query.Aggregate, resolveApocryphaBook)
	return SESubResponse{
		Status:      "success",
		RecordCount: total,
		TotalCount:  total,
		CountMethod: "distinct_bible_verse",
		Truncated:   truncated,
		Aggregate:   aggregate,
	}, nil
}

func (c *ApocryphaClient) fetchApocryphaSearchPage(ctx context.Context, query SESubQuery) (SESubResponse, error) {
	body, contentTypeErr, err := c.get(ctx, query.urlForEndpoint(c.sesubEndpoint), "sesub")
	if err != nil {
		return SESubResponse{}, err
	}
	result, err := decodeApocryphaResponse[SESubResponse](body)
	if err != nil {
		if contentTypeErr != nil {
			return SESubResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SESubResponse{}, err
	}
	if query.Version == ApocryphaVersionCHDC {
		for i := range result.Records {
			result.Records[i].BibleText = stripHTMLTags(result.Records[i].BibleText)
		}
	}
	if err := ValidateSESubResponse(result, query); err != nil {
		return SESubResponse{}, err
	}
	return result, nil
}

// get performs the GET request and returns the bounded response body. The
// content-type error is reported separately because the endpoints may
// return text/html with a valid JSON body; callers only surface it when
// JSON decoding also fails.
func (c *ApocryphaClient) get(ctx context.Context, reqURL *url.URL, name string) ([]byte, error, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, nil, fmt.Errorf("create %s request: %w", name, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request %s API: %w", name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, nil, httpStatusError(resp)
	}
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return nil, nil, err
	}
	return body, contentTypeErr, nil
}

func decodeApocryphaResponse[T any](body []byte) (T, error) {
	var result T
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(&result); err != nil {
		return result, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return result, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return result, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
