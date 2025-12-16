package eneoalerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const (
	BaseURL               = "https://alert.eneo.cm"
	EndpointGetAlertsPath = "/ajaxOutage.php"

	RegionIDAdamaoua    RegionID = "1"
	RegionIDCentre      RegionID = "2"
	RegionIDEst         RegionID = "3"
	RegionIDExtremeNord RegionID = "4"
	RegionIDLittoral    RegionID = "5"
	RegionIDOuest       RegionID = "6"
	RegionIDNord        RegionID = "7"
	RegionIDNorthWest   RegionID = "8"
	RegionIDSud         RegionID = "9"
	RegionIDSuthWest    RegionID = "10"
)

// GetAlertsRequest is used to request alerts for a specific region OR locality.
// It's recommended to use either `RegionID` or `Locality`, but not both at the same time. The API
// will not return an error if both are provided, but it will return unexpected results.
type GetAlertsRequest struct {
	RegionID RegionID `form:"region"`
	Locality string   `form:"localite"`
}

// RegionID is a integer used to request alerts for a specific region.
type RegionID string

// Alert represents an alert returned by the API.
type Alert struct {
	Observations       string `json:"observations"`
	ScheduledDate      string `json:"prog_date"`
	ScheduledStartTime string `json:"prog_heure_debut"`
	ScheduledEndTime   string `json:"prog_heure_fin"`
	Region             string `json:"region"`
	City               string `json:"ville"`
	Neighborhood       string `json:"quartier"`
}

// GetAlertsResponse is the response returned by the API when requesting alerts.
type GetAlertsResponse struct {
	Status int     `json:"status"`
	Data   []Alert `json:"data"`
}

// AlertsAPIClient is the interface for the Eneo Alerts API client.
type AlertsAPIClient interface {
	GetAlerts(ctx context.Context, req GetAlertsRequest) (*GetAlertsResponse, error)
}

// HTTPDoer is an interface that is implemented by the http.Client.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client is the Eneo Alerts API client that implements the AlertsAPIClient interface.
type Client struct {
	httpClient HTTPDoer
	baseURL    string
}

var _ AlertsAPIClient = (*Client)(nil)

// DefaultClient returns a new Client with the default HTTP client and base URL.
func DefaultClient() *Client {
	return NewAPIClient(BaseURL, http.DefaultClient)
}

// NewAPIClient returns a new Client with the specified base URL and HTTP client.
func NewAPIClient(baseURL string, httpClient HTTPDoer) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

// GetAlerts implements AlertsAPIClient.
func (c *Client) GetAlerts(ctx context.Context, req GetAlertsRequest) (*GetAlertsResponse, error) {
	formData := getFormData(req)
	body := bytes.NewBufferString(formData.Encode())

	httpReq, err := http.NewRequest(http.MethodPost, c.baseURL+EndpointGetAlertsPath, body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := c.do(httpReq.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer httpResp.Body.Close()

	resp, err := getAlertsResponseFromHTTPResponse(httpResp)
	if err != nil {
		return nil, fmt.Errorf("failed to get alerts response: %w", err)
	}

	return resp, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	if c.httpClient == nil {
		c.httpClient = http.DefaultClient
	}

	return c.httpClient.Do(req)
}

func getFormData(req GetAlertsRequest) url.Values {
	formData := url.Values{}
	if req.RegionID != "" {
		formData.Set("region", string(req.RegionID))
	}
	if req.Locality != "" {
		formData.Set("localite", req.Locality)
	}
	return formData
}

func getAlertsResponseFromHTTPResponse(resp *http.Response) (*GetAlertsResponse, error) {
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var response GetAlertsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &response, nil
}
