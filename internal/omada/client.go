package omada

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	requestTimeout = 30 * time.Second
	listPageSize   = 100
	successCode    = 0

	jsonContentType = "application/json"
	// The controller refuses the /openapi paths without it.
	requestSourceHeader = "Omada-Request-Source"
	requestSourceValue  = "web-local"
)

// ErrNotFound is returned when an object no longer exists on the controller.
var ErrNotFound = errors.New("not found on the Omada controller")

// errSessionExpired is what the controller's redirect to its login page turns into.
var errSessionExpired = errors.New("the controller session has expired")

type APIError struct {
	Code    int
	Message string
}

func (apiError *APIError) Error() string {
	return fmt.Sprintf("omada error %d: %s", apiError.Code, apiError.Message)
}

type Config struct {
	URL                string
	Username           string
	Password           string
	Site               string
	InsecureSkipVerify bool
}

type Client struct {
	httpClient *http.Client
	baseURL    string
	omadacID   string
	siteID     string
	username   string
	password   string
	csrfToken  sessionToken
	renewal    sync.Mutex
}

// sessionToken can be read while another operation renews the session.
type sessionToken struct {
	mutex sync.Mutex
	value string
}

func (token *sessionToken) get() string {
	token.mutex.Lock()
	defer token.mutex.Unlock()
	return token.value
}

func (token *sessionToken) set(value string) {
	token.mutex.Lock()
	defer token.mutex.Unlock()
	token.value = value
}

type envelope struct {
	ErrorCode int             `json:"errorCode"`
	Message   string          `json:"msg"`
	Result    json.RawMessage `json:"result"`
}

type controllerInfo struct {
	OmadacID string `json:"omadacId"`
}

type loginResult struct {
	Token string `json:"token"`
}

type site struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewClient(ctx context.Context, config Config) (*Client, error) {
	cookies, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("create cookie jar: %w", err)
	}

	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: config.InsecureSkipVerify}}
	client := &Client{
		httpClient: &http.Client{Jar: cookies, Transport: transport, Timeout: requestTimeout, CheckRedirect: doNotFollowRedirects},
		baseURL:    strings.TrimRight(config.URL, "/"),
		username:   config.Username,
		password:   config.Password,
	}

	if err := client.loadControllerInfo(ctx); err != nil {
		return nil, err
	}
	if err := client.login(ctx); err != nil {
		return nil, err
	}
	if err := client.selectSite(ctx, config.Site); err != nil {
		return nil, err
	}
	return client, nil
}

func (client *Client) loadControllerInfo(ctx context.Context) error {
	var info controllerInfo
	if err := client.send(ctx, http.MethodGet, client.baseURL+"/api/info", nil, &info); err != nil {
		return fmt.Errorf("read controller info: %w", err)
	}
	client.omadacID = info.OmadacID
	return nil
}

func (client *Client) login(ctx context.Context) error {
	credentials := map[string]string{"username": client.username, "password": client.password}

	var result loginResult
	if err := client.sendOnce(ctx, http.MethodPost, client.apiURL("login"), credentials, &result); err != nil {
		return fmt.Errorf("log in: %w", err)
	}
	client.csrfToken.set(result.Token)
	return nil
}

// renewSession logs in again, unless another operation already did since expiredToken was issued.
func (client *Client) renewSession(ctx context.Context, expiredToken string) error {
	client.renewal.Lock()
	defer client.renewal.Unlock()
	if client.csrfToken.get() != expiredToken {
		return nil
	}
	return client.login(ctx)
}

func (client *Client) selectSite(ctx context.Context, siteName string) error {
	sites, err := listAll[site](ctx, client, client.apiURL("sites"))
	if err != nil {
		return fmt.Errorf("list sites: %w", err)
	}
	for _, candidate := range sites {
		if candidate.Name == siteName {
			client.siteID = candidate.ID
			return nil
		}
	}
	return fmt.Errorf("site %q does not exist on the controller", siteName)
}

func (client *Client) apiURL(path string) string {
	return fmt.Sprintf("%s/%s/api/v2/%s", client.baseURL, client.omadacID, path)
}

func (client *Client) siteURL(path string) string {
	return client.apiURL("sites/" + client.siteID + "/" + path)
}

func (client *Client) openAPISiteURL(path string) string {
	return fmt.Sprintf("%s/openapi/v1/%s/sites/%s/%s", client.baseURL, client.omadacID, client.siteID, path)
}

func (client *Client) openAPIFilesURL(path string) string {
	return fmt.Sprintf("%s/openapi/v1/%s/files/sites/%s/%s", client.baseURL, client.omadacID, client.siteID, path)
}

// send repeats a request once after logging in again when the session has expired.
func (client *Client) send(ctx context.Context, method string, requestURL string, body any, result any) error {
	expiredToken := client.csrfToken.get()
	err := client.sendOnce(ctx, method, requestURL, body, result)
	if !errors.Is(err, errSessionExpired) {
		return err
	}
	if err := client.renewSession(ctx, expiredToken); err != nil {
		return fmt.Errorf("renew the expired session: %w", err)
	}
	return client.sendOnce(ctx, method, requestURL, body, result)
}

// sendOnce decodes the envelope. The controller reports failures as HTTP 200 with a non-zero errorCode.
func (client *Client) sendOnce(ctx context.Context, method string, requestURL string, body any, result any) error {
	response, err := client.doRequest(ctx, method, requestURL, body)
	if err != nil {
		return err
	}

	var decoded envelope
	if err := json.Unmarshal(response, &decoded); err != nil {
		return fmt.Errorf("%s %s returned a body that is not JSON: %w", method, requestURL, err)
	}
	if decoded.ErrorCode != successCode {
		return &APIError{Code: decoded.ErrorCode, Message: decoded.Message}
	}
	if result == nil || len(decoded.Result) == 0 {
		return nil
	}
	return json.Unmarshal(decoded.Result, result)
}

func (client *Client) doRequest(ctx context.Context, method string, requestURL string, body any) ([]byte, error) {
	payload, contentType, err := encodeBody(body)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, method, requestURL, payload)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	request.Header.Set("Content-Type", contentType)
	request.Header.Set(requestSourceHeader, requestSourceValue)
	if token := client.csrfToken.get(); token != "" {
		request.Header.Set("Csrf-Token", token)
	}

	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, requestURL, err)
	}
	defer response.Body.Close()

	if isRedirect(response.StatusCode) {
		return nil, errSessionExpired
	}
	return io.ReadAll(response.Body)
}

// The controller sends a client without a valid session to its login page.
func isRedirect(statusCode int) bool {
	return statusCode >= http.StatusMultipleChoices && statusCode < http.StatusBadRequest
}

func doNotFollowRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// encodeBody sends a fileUpload as multipart form data and everything else as JSON.
func encodeBody(body any) (io.Reader, string, error) {
	if body == nil {
		return nil, jsonContentType, nil
	}
	if upload, isUpload := body.(fileUpload); isUpload {
		return upload.encode()
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, "", fmt.Errorf("encode request body: %w", err)
	}
	return bytes.NewReader(encoded), jsonContentType, nil
}

type page[T any] struct {
	TotalRows int `json:"totalRows"`
	Data      []T `json:"data"`
}

// UnmarshalJSON also accepts a bare array, which a few list calls (rate limits) return instead of a page.
func (current *page[T]) UnmarshalJSON(raw []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
		if err := json.Unmarshal(raw, &current.Data); err != nil {
			return err
		}
		current.TotalRows = len(current.Data)
		return nil
	}
	type pageFields page[T]
	return json.Unmarshal(raw, (*pageFields)(current))
}

// listAll reads every page, because some lists ignore the page size and return fewer rows than asked for.
func listAll[T any](ctx context.Context, client *Client, endpoint string) ([]T, error) {
	var all []T
	for pageNumber := 1; ; pageNumber++ {
		pageURL, err := pageEndpoint(endpoint, pageNumber)
		if err != nil {
			return nil, err
		}

		var current page[T]
		if err := client.send(ctx, http.MethodGet, pageURL, nil, &current); err != nil {
			return nil, err
		}

		all = append(all, current.Data...)
		isLastPage := len(current.Data) == 0 || len(all) >= current.TotalRows
		if isLastPage {
			return all, nil
		}
	}
}

func pageEndpoint(endpoint string, pageNumber int) (string, error) {
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse list endpoint: %w", err)
	}
	query := parsed.Query()
	query.Set("currentPage", fmt.Sprint(pageNumber))
	query.Set("currentPageSize", fmt.Sprint(listPageSize))
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
