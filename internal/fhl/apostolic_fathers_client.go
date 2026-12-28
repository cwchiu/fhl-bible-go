package fhl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// ApostolicFathersFetcher retrieves qaf.php/seaf.php responses.
type ApostolicFathersFetcher interface {
	FetchApostolicFathers(context.Context, QAFQuery) (QAFResponse, error)
	FetchApostolicFathersSearch(context.Context, SEAFQuery) (SEAFResponse, error)
}

// ApostolicFathersClient retrieves and validates FHL qaf.php/seaf.php
// responses.
type ApostolicFathersClient struct {
	httpClient       *http.Client
	qafEndpoint      *url.URL
	seafEndpoint     *url.URL
	maxResponseBytes int64
}

// NewApostolicFathersClient creates a production ApostolicFathersClient.
// If httpClient is nil a default client with a safe redirect policy is
// used.
func NewApostolicFathersClient(httpClient *http.Client) *ApostolicFathersClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	qaf, err := url.Parse(qafEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL qaf endpoint constant: %v", err))
	}
	seaf, err := url.Parse(seafEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL seaf endpoint constant: %v", err))
	}
	return &ApostolicFathersClient{
		httpClient:       httpClient,
		qafEndpoint:      qaf,
		seafEndpoint:     seaf,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchApostolicFathers retrieves, decodes, and validates a qaf.php
// response. HTML markup and BOMs in bible_text are stripped.
func (c *ApostolicFathersClient) FetchApostolicFathers(ctx context.Context, query QAFQuery) (QAFResponse, error) {
	if err := query.Validate(); err != nil {
		return QAFResponse{}, err
	}
	helper := &ApocryphaClient{httpClient: c.httpClient, maxResponseBytes: c.maxResponseBytes}
	body, contentTypeErr, err := helper.get(ctx, query.urlForEndpoint(c.qafEndpoint), "qaf")
	if err != nil {
		return QAFResponse{}, err
	}
	result, err := decodeApocryphaResponse[QAFResponse](body)
	if err != nil {
		if contentTypeErr != nil {
			return QAFResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return QAFResponse{}, err
	}
	for i := range result.Records {
		result.Records[i].BibleText = cleanAFText(result.Records[i].BibleText)
	}
	if err := ValidateQAFResponse(result); err != nil {
		return QAFResponse{}, err
	}
	return result, nil
}

// FetchApostolicFathersSearch retrieves, decodes, and validates a
// seaf.php response. HTML markup and BOMs in bible_text are stripped.
func (c *ApostolicFathersClient) FetchApostolicFathersSearch(ctx context.Context, query SEAFQuery) (SEAFResponse, error) {
	if err := query.Validate(); err != nil {
		return SEAFResponse{}, err
	}
	if query.Aggregate.Mode() != AggregateNone {
		return c.fetchApostolicFathersAggregate(ctx, query)
	}
	return c.fetchApostolicFathersSearchPage(ctx, query)
}

// fetchApostolicFathersAggregate pages through all matches index-only
// and counts them per work or per chapter. Whole-work introductions
// (chap=0) form their own chapter group.
func (c *ApostolicFathersClient) fetchApostolicFathersAggregate(ctx context.Context, query SEAFQuery) (SEAFResponse, error) {
	var records []SearchRec
	for offset, pages := 0, 0; ; offset, pages = offset+sePageSize, pages+1 {
		if pages >= seMaxPages {
			return SEAFResponse{}, fmt.Errorf("search pagination exceeded %d pages; narrow the query", seMaxPages)
		}
		page := query
		page.Aggregate = AggregateOptions{}
		page.CountOnly = false
		page.IndexOnly = true
		page.Limit = sePageSize
		page.Offset = offset
		result, err := c.fetchApostolicFathersSearchPage(ctx, page)
		if err != nil {
			return SEAFResponse{}, err
		}
		records = append(records, result.Records...)
		if len(records) > seMaxAllRecords {
			return SEAFResponse{}, fmt.Errorf(
				"search matched more than %d records; narrow the query with --from-book/--to-book",
				seMaxAllRecords)
		}
		if len(result.Records) < sePageSize {
			break
		}
	}
	aggregate, total, truncated := aggregateRecords(records, query.Aggregate, resolveApostolicFathersBook)
	return SEAFResponse{
		Status:      "success",
		RecordCount: total,
		TotalCount:  total,
		CountMethod: "distinct_bible_verse",
		Truncated:   truncated,
		Aggregate:   aggregate,
	}, nil
}

func (c *ApostolicFathersClient) fetchApostolicFathersSearchPage(ctx context.Context, query SEAFQuery) (SEAFResponse, error) {
	helper := &ApocryphaClient{httpClient: c.httpClient, maxResponseBytes: c.maxResponseBytes}
	body, contentTypeErr, err := helper.get(ctx, query.urlForEndpoint(c.seafEndpoint), "seaf")
	if err != nil {
		return SEAFResponse{}, err
	}
	result, err := decodeApocryphaResponse[SEAFResponse](body)
	if err != nil {
		if contentTypeErr != nil {
			return SEAFResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SEAFResponse{}, err
	}
	for i := range result.Records {
		result.Records[i].BibleText = cleanAFText(result.Records[i].BibleText)
	}
	if err := ValidateSEAFResponse(result, query); err != nil {
		return SEAFResponse{}, err
	}
	return result, nil
}

// cleanAFText strips HTML markup and leading BOMs from verse text.
func cleanAFText(text string) string {
	return stripHTMLTags(strings.TrimPrefix(text, "\ufeff"))
}
