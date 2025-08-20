package sites

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/tlm/amberenergy/client"
	ambererrors "github.com/tlm/amberenergy/errors"
)

type Client struct {
	doer         Doer
	requestMaker client.RequestMaker
}

type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

func NewClient(
	doer Doer, reqMaker client.RequestMaker,
) *Client {
	return &Client{
		doer:         doer,
		requestMaker: reqMaker,
	}
}

func (c *Client) Sites(ctx context.Context) ([]Site, error) {
	req, err := c.requestMaker.NewRequestWithContext(
		ctx, http.MethodGet, "/sites", nil,
	)
	if err != nil {
		return nil, fmt.Errorf("making /sites request: %w", err)
	}

	res, err := c.doer.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing /sites request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		return nil, ambererrors.APIKeyInvalid
	}

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"api returned %q status code", res.Status,
		)
	}

	var rval []Site
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&rval)
	if err != nil {
		return nil, fmt.Errorf(
			"decoding api response for /sites request: %w", err,
		)
	}

	return rval, nil
}

func (c *Client) SiteCurrentPrices(
	ctx context.Context,
	siteID string,
	next int,
	previous int,
	resolution PriceResolution,
) ([]PriceInterval, client.RateLimitInfo, error) {
	url, err := url.Parse("/sites/" + siteID + "/prices/current")
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"parsing site prices current url: %w", err,
		)
	}

	urlVals := url.Query()
	urlVals.Add("next", strconv.Itoa(next))
	urlVals.Add("previous", strconv.Itoa(previous))
	urlVals.Add("resolution", strconv.Itoa(int(resolution)))
	url.RawQuery = urlVals.Encode()

	req, err := c.requestMaker.NewRequestWithContext(
		ctx, http.MethodGet, url.String(), nil,
	)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"making %q request: %w", url.String(), err,
		)
	}

	res, err := c.doer.Do(req)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"executing %q request: %w", url.String(), err,
		)
	}
	defer res.Body.Close()

	err = nil
	switch {
	case res.StatusCode == http.StatusNotFound:
		err = fmt.Errorf("site %q: %w", siteID, ErrorSiteNotFound)
	case res.StatusCode == http.StatusUnauthorized:
		err = ambererrors.APIKeyInvalid
	case res.StatusCode == http.StatusBadRequest:
		err = ambererrors.InvalidRequest
	case res.StatusCode == http.StatusUnprocessableEntity:
		err = ErrorRequestIntervalRange
	case res.StatusCode != http.StatusOK:
		err = fmt.Errorf(
			"api %q returned %q status code", url.String(), res.Status,
		)
	}
	if err != nil {
		return nil, client.RateLimitInfo{}, err
	}

	var rval []PriceInterval
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&rval)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"decoding api response for %q request: %w", url.String(), err,
		)
	}

	rli := client.RateLimitInfoFromHeader(res.Header)
	return rval, rli, nil
}

func (c *Client) SitePrices(
	ctx context.Context,
	siteID string,
	startDate time.Time,
	endDate time.Time,
	resolution PriceResolution,
) ([]PriceInterval, client.RateLimitInfo, error) {
	url, err := url.Parse("/sites/" + siteID + "/prices")
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"parsing site prices url: %w", err,
		)
	}

	urlVals := url.Query()
	urlVals.Add("startDate", startDate.Format(time.DateOnly))
	urlVals.Add("endDate", endDate.Format(time.DateOnly))
	urlVals.Add("resolution", strconv.Itoa(int(resolution)))
	url.RawQuery = urlVals.Encode()

	req, err := c.requestMaker.NewRequestWithContext(
		ctx, http.MethodGet, url.String(), nil,
	)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"making %q request: %w", url.String(), err,
		)
	}

	res, err := c.doer.Do(req)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"executing %q request: %w", url.String(), err,
		)
	}
	defer res.Body.Close()

	err = nil
	switch {
	case res.StatusCode == http.StatusNotFound:
		err = fmt.Errorf("site %q: %w", siteID, ErrorSiteNotFound)
	case res.StatusCode == http.StatusUnauthorized:
		err = ambererrors.APIKeyInvalid
	case res.StatusCode == http.StatusBadRequest:
		err = ambererrors.InvalidRequest
	case res.StatusCode != http.StatusOK:
		err = fmt.Errorf(
			"api %q returned %q status code", url.String(), res.Status,
		)
	}
	if err != nil {
		return nil, client.RateLimitInfo{}, err
	}

	var rval []PriceInterval
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&rval)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"decoding api response for %q request: %w", url.String(), err,
		)
	}

	rli := client.RateLimitInfoFromHeader(res.Header)
	return rval, rli, nil
}

func (c *Client) SiteUsage(
	ctx context.Context,
	siteID string,
	startDate time.Time,
	endDate time.Time,
) ([]Usage, client.RateLimitInfo, error) {
	url, err := url.Parse("/sites/" + siteID + "/usage")
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"parsing site usage url: %w", err,
		)
	}

	urlVals := url.Query()
	urlVals.Add("startDate", startDate.Format(time.DateOnly))
	urlVals.Add("endDate", endDate.Format(time.DateOnly))
	url.RawQuery = urlVals.Encode()

	req, err := c.requestMaker.NewRequestWithContext(
		ctx, http.MethodGet, url.String(), nil,
	)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"making %q request: %w", url.String(), err,
		)
	}

	res, err := c.doer.Do(req)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"executing %q request: %w", url.String(), err,
		)
	}
	defer res.Body.Close()

	err = nil
	switch {
	case res.StatusCode == http.StatusNotFound:
		err = fmt.Errorf("site %q: %w", siteID, ErrorSiteNotFound)
	case res.StatusCode == http.StatusUnauthorized:
		err = ambererrors.APIKeyInvalid
	case res.StatusCode == http.StatusBadRequest:
		err = ambererrors.InvalidRequest
	case res.StatusCode == http.StatusUnprocessableEntity:
		err = ErrorRequestDateRange
	case res.StatusCode != http.StatusOK:
		err = fmt.Errorf(
			"api %q returned %q status code", url.String(), res.Status,
		)
	}
	if err != nil {
		return nil, client.RateLimitInfo{}, err
	}

	var rval []Usage
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&rval)
	if err != nil {
		return nil, client.RateLimitInfo{}, fmt.Errorf(
			"decoding api response for %q request: %w", url.String(), err,
		)
	}

	rli := client.RateLimitInfoFromHeader(res.Header)
	return rval, rli, nil
}
