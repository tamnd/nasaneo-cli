// Package nasaneo is the library behind the neo command line:
// the HTTP client, request shaping, and typed data models for NASA's
// Near Earth Object Web Service (NeoWs) at api.nasa.gov/neo/rest/v1.
//
// NeoWs provides information on near-Earth asteroids: estimated diameters,
// close approach distances, velocity, and hazard classification.
// Requires an api_key (DEMO_KEY for testing; register at api.nasa.gov for 1000/hr).
package nasaneo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Host is the API host this client talks to.
const Host = "api.nasa.gov"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	APIKey    string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://api.nasa.gov/neo/rest/v1",
		APIKey:    "DEMO_KEY",
		UserAgent: "nasaneo-cli/0.1.0 (github.com/tamnd/nasaneo-cli)",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the NASA NeoWs API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Feed fetches near-Earth objects for a date range (max 7 days).
// Results are flattened and sorted by date then name.
func (c *Client) Feed(ctx context.Context, start, end string) ([]NEO, error) {
	q := url.Values{}
	q.Set("api_key", c.cfg.APIKey)
	q.Set("start_date", start)
	q.Set("end_date", end)
	body, err := c.get(ctx, c.cfg.BaseURL+"/feed?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var resp rawFeedResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode feed: %w", err)
	}
	// Flatten: collect date keys sorted, then convert each NEO.
	dates := make([]string, 0, len(resp.NearEarthObjects))
	for date := range resp.NearEarthObjects {
		dates = append(dates, date)
	}
	sort.Strings(dates)
	var out []NEO
	for _, date := range dates {
		for _, raw := range resp.NearEarthObjects[date] {
			out = append(out, convertNEO(raw))
		}
	}
	return out, nil
}

// Get fetches a single NEO by asteroid ID.
func (c *Client) Get(ctx context.Context, id string) (*NEO, error) {
	q := url.Values{}
	q.Set("api_key", c.cfg.APIKey)
	body, err := c.get(ctx, c.cfg.BaseURL+"/neo/"+id+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var raw rawNEO
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode neo: %w", err)
	}
	neo := convertNEO(raw)
	return &neo, nil
}

// Browse fetches a page of NEOs from the full catalog.
func (c *Client) Browse(ctx context.Context, page, size int) ([]NEO, error) {
	q := url.Values{}
	q.Set("api_key", c.cfg.APIKey)
	q.Set("page", strconv.Itoa(page))
	q.Set("size", strconv.Itoa(size))
	body, err := c.get(ctx, c.cfg.BaseURL+"/neo/browse?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var resp rawBrowseResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode browse: %w", err)
	}
	out := make([]NEO, 0, len(resp.NearEarthObjects))
	for _, raw := range resp.NearEarthObjects {
		out = append(out, convertNEO(raw))
	}
	return out, nil
}

// Stats fetches the total NEO database counts.
func (c *Client) Stats(ctx context.Context) (*Stats, error) {
	q := url.Values{}
	q.Set("api_key", c.cfg.APIKey)
	body, err := c.get(ctx, c.cfg.BaseURL+"/stats?"+q.Encode())
	if err != nil {
		return nil, err
	}
	var raw rawStats
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("decode stats: %w", err)
	}
	return &Stats{
		NEOCount:           raw.NearEarthObjectCount,
		CloseApproachCount: raw.CloseApproachCount,
	}, nil
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}

// --- raw API types ---

type rawFeedResponse struct {
	ElementCount     int                  `json:"element_count"`
	NearEarthObjects map[string][]rawNEO  `json:"near_earth_objects"`
}

type rawBrowseResponse struct {
	NearEarthObjects []rawNEO `json:"near_earth_objects"`
}

type rawStats struct {
	NearEarthObjectCount int `json:"near_earth_object_count"`
	CloseApproachCount   int `json:"close_approach_count"`
}

type rawNEO struct {
	ID                              string              `json:"id"`
	Name                            string              `json:"name"`
	NASAJPLURL                      string              `json:"nasa_jpl_url"`
	IsPotentiallyHazardous          bool                `json:"is_potentially_hazardous_asteroid"`
	AbsoluteMagnitudeH              float64             `json:"absolute_magnitude_h"`
	EstimatedDiameter               rawDiameter         `json:"estimated_diameter"`
	CloseApproachData               []rawCloseApproach  `json:"close_approach_data"`
}

type rawDiameter struct {
	Kilometers rawDiameterKm `json:"kilometers"`
}

type rawDiameterKm struct {
	Min float64 `json:"estimated_diameter_min"`
	Max float64 `json:"estimated_diameter_max"`
}

type rawCloseApproach struct {
	CloseApproachDate string          `json:"close_approach_date"`
	MissDistance      rawMissDistance `json:"miss_distance"`
	RelativeVelocity  rawVelocity     `json:"relative_velocity"`
}

type rawMissDistance struct {
	Astronomical string `json:"astronomical"`
	Lunar        string `json:"lunar"`
	Kilometers   string `json:"kilometers"`
}

type rawVelocity struct {
	KilometersPerSecond string `json:"kilometers_per_second"`
}

// convertNEO converts a raw API NEO into the clean NEO type.
func convertNEO(r rawNEO) NEO {
	neo := NEO{
		ID:         r.ID,
		Name:       r.Name,
		Hazardous:  r.IsPotentiallyHazardous,
		MagnitudeH: r.AbsoluteMagnitudeH,
		DiamMinKm:  r.EstimatedDiameter.Kilometers.Min,
		DiamMaxKm:  r.EstimatedDiameter.Kilometers.Max,
		URL:        r.NASAJPLURL,
	}
	if len(r.CloseApproachData) > 0 {
		ca := r.CloseApproachData[0]
		neo.CloseApproachDate = ca.CloseApproachDate
		neo.MissDistAU = ca.MissDistance.Astronomical
		neo.MissDistLunar = ca.MissDistance.Lunar
		neo.MissDistKm = ca.MissDistance.Kilometers
		neo.VelocityKPS = ca.RelativeVelocity.KilometersPerSecond
	}
	return neo
}
