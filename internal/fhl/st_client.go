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
	"regexp"
)

// TopicFetcher retrieves st.php topic study responses.
type TopicFetcher interface {
	FetchTopic(context.Context, STQuery) (STResponse, error)
}

// TopicClient retrieves and validates FHL st.php responses.
type TopicClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewTopicClient creates a production TopicClient using the FHL st.php
// endpoint. If httpClient is nil a default client with a safe redirect
// policy is used.
func NewTopicClient(httpClient *http.Client) *TopicClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(stEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL st endpoint constant: %v", err))
	}
	return &TopicClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchTopic retrieves, decodes, and validates an st.php response. In
// list mode the malformed upstream JSON is repaired (see
// repairSTListJSON) and each record's text field, which upstream fills
// with the book number, is cleared.
func (c *TopicClient) FetchTopic(ctx context.Context, query STQuery) (STResponse, error) {
	if err := query.Validate(); err != nil {
		return STResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return STResponse{}, fmt.Errorf("create st request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return STResponse{}, fmt.Errorf("request st API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return STResponse{}, fmt.Errorf("%w: %s", ErrUnexpectedStatus, resp.Status)
	}
	// st.php may return text/html with valid JSON body — tolerate the mismatch.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return STResponse{}, err
	}

	result, err := decodeSTResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return STResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return STResponse{}, err
	}
	if query.List {
		for i := range result.Records {
			result.Records[i].Text = ""
		}
	}
	if err := ValidateSTResponse(result, query.CountOnly); err != nil {
		return STResponse{}, err
	}
	return result, nil
}

func decodeSTResponse(body []byte) (STResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(repairSTListJSON(body)))
	var result STResponse
	if err := dec.Decode(&result); err != nil {
		return STResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return STResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return STResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}

// stListBookPattern matches one malformed list-mode record: the book
// field is empty ("book":,) and the text field carries the book number
// as a string, e.g. {"book":,"id":"T0000628","topic":"Zeal","text":"0"}.
var stListBookPattern = regexp.MustCompile(
	`("book"\s*:\s*),(\s*"id"\s*:\s*"[^"]*"\s*,\s*"topic"\s*:\s*"(?:[^"\\]|\\.)*"\s*,\s*"text"\s*:\s*")([0-3])(")`)

// repairSTListJSON fixes the malformed JSON st.php returns in list mode
// (no keyword/id): each record's empty book field is filled from the
// book number stored in its text field. This also covers N=4 (all),
// where records from different books are mixed. Well-formed responses
// never match the pattern and pass through unchanged, so the repair is
// safe to apply unconditionally and stays harmless if FHL fixes the bug.
func repairSTListJSON(body []byte) []byte {
	return stListBookPattern.ReplaceAll(body, []byte(`${1}${3},${2}${3}${4}`))
}
