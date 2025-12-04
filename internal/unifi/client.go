package unifi

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// Client represents a UniFi API client
type Client struct {
	baseURL  string
	site     string
	username string
	password string
	skipTLS  bool
	client   *http.Client
}

// NewClient creates a new UniFi API client
func NewClient(host, port, username, password, site string, skipTLS bool) *Client {
	jar, _ := cookiejar.New(nil)
	
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: skipTLS,
		},
	}

	return &Client{
		baseURL:  fmt.Sprintf("https://%s:%s", host, port),
		site:     site,
		username: username,
		password: password,
		skipTLS:  skipTLS,
		client: &http.Client{
			Jar:       jar,
			Timeout:   30 * time.Second,
			Transport: transport,
		},
	}
}

// Login authenticates with the UniFi controller
func (c *Client) Login() error {
	loginURL := fmt.Sprintf("%s/api/login", c.baseURL)
	
	credentials := map[string]string{
		"username": c.username,
		"password": c.password,
	}
	
	jsonData, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("failed to marshal credentials: %w", err)
	}

	resp, err := c.client.Post(loginURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// UniFiDevice represents a device from the UniFi API
type UniFiDevice struct {
	MAC      string `json:"mac"`
	Name     string `json:"name"`
	Model    string `json:"model"`
	Type     string `json:"type"`
	IP       string `json:"ip"`
	Version  string `json:"version"`
	Adopted  bool   `json:"adopted"`
	State    int    `json:"state"`
	Uptime   int64  `json:"uptime"`
	LastSeen int64  `json:"last_seen"`
}

// UniFiClient represents a client from the UniFi API
type UniFiClient struct {
	MAC        string  `json:"mac"`
	Hostname   string  `json:"hostname"`
	IP         string  `json:"ip"`
	Name       string  `json:"name"`
	OUI        string  `json:"oui"`
	IsWired    bool    `json:"is_wired"`
	ESSID      string  `json:"essid"`
	Channel    int     `json:"channel"`
	Signal     int     `json:"signal"`
	Noise      int     `json:"noise"`
	TxBytes    int64   `json:"tx_bytes"`
	RxBytes    int64   `json:"rx_bytes"`
	TxPackets  int64   `json:"tx_packets"`
	RxPackets  int64   `json:"rx_packets"`
	Uptime     int64   `json:"uptime"`
	LastSeen   int64   `json:"last_seen"`
	FirstSeen  int64   `json:"first_seen"`
}

// UniFiHealthData represents health/stats data from the UniFi API
type UniFiHealthData struct {
	Subsystem    string  `json:"subsystem"`
	NumUser      int     `json:"num_user"`
	TxBytesR     int64   `json:"tx_bytes-r"`
	RxBytesR     int64   `json:"rx_bytes-r"`
	Status       string  `json:"status"`
	WanIP        string  `json:"wan_ip"`
	Uptime       int64   `json:"uptime"`
	Latency      int     `json:"latency"`
	XputUp       float64 `json:"xput_up"`
	XputDown     float64 `json:"xput_down"`
	SpeedtestPing float64 `json:"speedtest_ping"`
}

// UniFiSystemStats represents system statistics
type UniFiSystemStats struct {
	CPU    float64 `json:"cpu"`
	Mem    float64 `json:"mem"`
	Uptime int64   `json:"uptime"`
}

// APIResponse wraps the UniFi API response
type APIResponse struct {
	Meta struct {
		RC string `json:"rc"`
	} `json:"meta"`
	Data json.RawMessage `json:"data"`
}

// GetDevices retrieves all devices from the controller
func (c *Client) GetDevices() ([]UniFiDevice, error) {
	url := fmt.Sprintf("%s/api/s/%s/stat/device", c.baseURL, c.site)
	
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if apiResp.Meta.RC != "ok" {
		return nil, fmt.Errorf("API returned error: %s", apiResp.Meta.RC)
	}

	var devices []UniFiDevice
	if err := json.Unmarshal(apiResp.Data, &devices); err != nil {
		return nil, fmt.Errorf("failed to unmarshal devices: %w", err)
	}

	return devices, nil
}

// GetClients retrieves all active clients from the controller
func (c *Client) GetClients() ([]UniFiClient, error) {
	url := fmt.Sprintf("%s/api/s/%s/stat/sta", c.baseURL, c.site)
	
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if apiResp.Meta.RC != "ok" {
		return nil, fmt.Errorf("API returned error: %s", apiResp.Meta.RC)
	}

	var clients []UniFiClient
	if err := json.Unmarshal(apiResp.Data, &clients); err != nil {
		return nil, fmt.Errorf("failed to unmarshal clients: %w", err)
	}

	return clients, nil
}

// GetHealth retrieves health data from the controller
func (c *Client) GetHealth() ([]UniFiHealthData, error) {
	url := fmt.Sprintf("%s/api/s/%s/stat/health", c.baseURL, c.site)
	
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to get health: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if apiResp.Meta.RC != "ok" {
		return nil, fmt.Errorf("API returned error: %s", apiResp.Meta.RC)
	}

	var health []UniFiHealthData
	if err := json.Unmarshal(apiResp.Data, &health); err != nil {
		return nil, fmt.Errorf("failed to unmarshal health data: %w", err)
	}

	return health, nil
}

// Logout logs out from the UniFi controller
func (c *Client) Logout() error {
	logoutURL := fmt.Sprintf("%s/api/logout", c.baseURL)
	
	resp, err := c.client.Post(logoutURL, "application/json", nil)
	if err != nil {
		return fmt.Errorf("logout request failed: %w", err)
	}
	defer resp.Body.Close()

	return nil
}
