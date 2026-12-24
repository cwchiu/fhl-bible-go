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

// PlacesFetcher retrieves sobj.php place/object responses.
type PlacesFetcher interface {
	FetchPlaces(context.Context, SObjQuery) (SObjResponse, error)
}

// PlacesClient retrieves and validates FHL sobj.php responses.
type PlacesClient struct {
	httpClient       *http.Client
	endpoint         *url.URL
	maxResponseBytes int64
}

// NewPlacesClient creates a production PlacesClient using the FHL
// sobj.php endpoint. If httpClient is nil a default client with a safe
// redirect policy is used.
func NewPlacesClient(httpClient *http.Client) *PlacesClient {
	if httpClient == nil {
		httpClient = &http.Client{CheckRedirect: rejectUnsafeRedirect}
	}
	endpoint, err := url.Parse(sobjEndpoint)
	if err != nil {
		panic(fmt.Sprintf("invalid FHL sobj endpoint constant: %v", err))
	}
	return &PlacesClient{
		httpClient:       httpClient,
		endpoint:         endpoint,
		maxResponseBytes: maxResponseBytes,
	}
}

// FetchPlaces retrieves, decodes, and validates a sobj.php response.
func (c *PlacesClient) FetchPlaces(ctx context.Context, query SObjQuery) (SObjResponse, error) {
	if err := query.Validate(); err != nil {
		return SObjResponse{}, err
	}

	reqURL := query.urlForEndpoint(c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return SObjResponse{}, fmt.Errorf("create sobj request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SObjResponse{}, fmt.Errorf("request sobj API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return SObjResponse{}, httpStatusError(resp)
	}
	// sobj.php may return text/html with a valid JSON body — tolerate the
	// mismatch and only surface it if decoding also fails.
	contentTypeErr := requireJSONContentType(resp.Header.Get("Content-Type"))

	body, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return SObjResponse{}, err
	}

	result, err := decodeSObjResponse(body)
	if err != nil {
		if contentTypeErr != nil {
			return SObjResponse{}, fmt.Errorf("%w; %w", contentTypeErr, err)
		}
		return SObjResponse{}, err
	}
	if result.Records == nil {
		result.Records = []PlaceRec{}
	}
	for i := range result.Records {
		result.Records[i].DetailURL = PlaceDetailURL(int(result.Records[i].ID))
	}
	if err := ValidateSObjResponse(result); err != nil {
		return SObjResponse{}, err
	}
	return result, nil
}

func decodeSObjResponse(body []byte) (SObjResponse, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var result SObjResponse
	if err := dec.Decode(&result); err != nil {
		return SObjResponse{}, fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}
	// Reject trailing JSON values. A duplicated key inside a record
	// (upstream repeats "related") is not trailing data: the decoder
	// keeps the last value.
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return SObjResponse{}, fmt.Errorf("%w: response contains multiple JSON values", ErrInvalidJSON)
		}
		return SObjResponse{}, fmt.Errorf("%w: trailing response data: %w", ErrInvalidJSON, err)
	}
	return result, nil
}
