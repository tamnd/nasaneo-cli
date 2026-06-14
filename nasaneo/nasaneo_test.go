package nasaneo_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/nasaneo-cli/nasaneo"
)

const feedJSON = `{
  "element_count": 2,
  "near_earth_objects": {
    "2024-01-02": [
      {
        "id": "9999999",
        "name": "(2024 BX1)",
        "nasa_jpl_url": "https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=9999999",
        "is_potentially_hazardous_asteroid": false,
        "absolute_magnitude_h": 19.5,
        "estimated_diameter": {
          "kilometers": {
            "estimated_diameter_min": 0.05,
            "estimated_diameter_max": 0.11
          }
        },
        "close_approach_data": [
          {
            "close_approach_date": "2024-01-02",
            "miss_distance": {
              "astronomical": "0.3200",
              "lunar": "124.5",
              "kilometers": "47872000"
            },
            "relative_velocity": {
              "kilometers_per_second": "8.75"
            }
          }
        ]
      }
    ],
    "2024-01-01": [
      {
        "id": "3542519",
        "name": "(2010 BL21)",
        "nasa_jpl_url": "https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=3542519",
        "is_potentially_hazardous_asteroid": false,
        "absolute_magnitude_h": 18.0,
        "estimated_diameter": {
          "kilometers": {
            "estimated_diameter_min": 0.123,
            "estimated_diameter_max": 0.275
          }
        },
        "close_approach_data": [
          {
            "close_approach_date": "2024-01-01",
            "miss_distance": {
              "astronomical": "0.4512",
              "lunar": "175.5",
              "kilometers": "67496320"
            },
            "relative_velocity": {
              "kilometers_per_second": "12.34"
            }
          }
        ]
      }
    ]
  }
}`

const singleNEOJSON = `{
  "id": "3542519",
  "name": "(2010 BL21)",
  "nasa_jpl_url": "https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=3542519",
  "is_potentially_hazardous_asteroid": false,
  "absolute_magnitude_h": 18.0,
  "estimated_diameter": {
    "kilometers": {
      "estimated_diameter_min": 0.123,
      "estimated_diameter_max": 0.275
    }
  },
  "close_approach_data": [
    {
      "close_approach_date": "2024-01-01",
      "miss_distance": {
        "astronomical": "0.4512",
        "lunar": "175.5",
        "kilometers": "67496320"
      },
      "relative_velocity": {
        "kilometers_per_second": "12.34"
      }
    }
  ]
}`

const browseJSON = `{
  "page": {"size": 2, "total_elements": 31521, "total_pages": 15761, "number": 0},
  "near_earth_objects": [
    {
      "id": "2000433",
      "name": "433 Eros (A898 PA)",
      "nasa_jpl_url": "https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=2000433",
      "is_potentially_hazardous_asteroid": false,
      "absolute_magnitude_h": 11.16,
      "estimated_diameter": {"kilometers": {"estimated_diameter_min": 22.5, "estimated_diameter_max": 50.4}},
      "close_approach_data": []
    }
  ]
}`

const statsJSON = `{
  "near_earth_object_count": 31521,
  "close_approach_count": 393437
}`

func newTestClient(ts *httptest.Server) *nasaneo.Client {
	cfg := nasaneo.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return nasaneo.NewClient(cfg)
}

func TestFeedParsesFlattenedResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, feedJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	neos, err := c.Feed(context.Background(), "2024-01-01", "2024-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if len(neos) != 2 {
		t.Fatalf("len(neos) = %d, want 2", len(neos))
	}
	// Should be sorted by date: 2024-01-01 first, 2024-01-02 second
	if neos[0].CloseApproachDate != "2024-01-01" {
		t.Errorf("neos[0].CloseApproachDate = %q, want 2024-01-01 (sorted by date)", neos[0].CloseApproachDate)
	}
	first := neos[0]
	if first.ID != "3542519" {
		t.Errorf("first.ID = %q, want 3542519", first.ID)
	}
	if first.MagnitudeH != 18.0 {
		t.Errorf("MagnitudeH = %v, want 18.0", first.MagnitudeH)
	}
	if first.DiamMinKm != 0.123 {
		t.Errorf("DiamMinKm = %v, want 0.123", first.DiamMinKm)
	}
	if first.MissDistAU != "0.4512" {
		t.Errorf("MissDistAU = %q, want 0.4512", first.MissDistAU)
	}
	if first.VelocityKPS != "12.34" {
		t.Errorf("VelocityKPS = %q, want 12.34", first.VelocityKPS)
	}
}

func TestFeedSendsAPIKey(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = fmt.Fprint(w, feedJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Feed(context.Background(), "2024-01-01", "2024-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotQuery, "api_key=") {
		t.Errorf("api_key not in query: %s", gotQuery)
	}
}

func TestGetNEOByID(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = fmt.Fprint(w, singleNEOJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	neo, err := c.Get(context.Background(), "3542519")
	if err != nil {
		t.Fatal(err)
	}
	if neo.ID != "3542519" {
		t.Errorf("ID = %q, want 3542519", neo.ID)
	}
	if neo.Name != "(2010 BL21)" {
		t.Errorf("Name = %q", neo.Name)
	}
	if !strings.Contains(gotPath, "3542519") {
		t.Errorf("path %q does not contain asteroid ID", gotPath)
	}
}

func TestBrowseParsesPagedResponse(t *testing.T) {
	var gotQuery string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_, _ = fmt.Fprint(w, browseJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	neos, err := c.Browse(context.Background(), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(neos) != 1 {
		t.Fatalf("len(neos) = %d, want 1", len(neos))
	}
	if !strings.Contains(gotQuery, "page=0") {
		t.Errorf("page param missing in query: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "size=2") {
		t.Errorf("size param missing in query: %s", gotQuery)
	}
}

func TestStatsParsesResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, statsJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	stats, err := c.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.NEOCount != 31521 {
		t.Errorf("NEOCount = %d, want 31521", stats.NEOCount)
	}
	if stats.CloseApproachCount != 393437 {
		t.Errorf("CloseApproachCount = %d, want 393437", stats.CloseApproachCount)
	}
}

func TestFeedEmptyReturnsEmpty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"element_count":0,"near_earth_objects":{}}`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	neos, err := c.Feed(context.Background(), "2024-01-01", "2024-01-01")
	if err != nil {
		t.Fatal(err)
	}
	if len(neos) != 0 {
		t.Errorf("len(neos) = %d, want 0", len(neos))
	}
}

func TestRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, feedJSON)
	}))
	defer ts.Close()

	cfg := nasaneo.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := nasaneo.NewClient(cfg)

	_, err := c.Feed(context.Background(), "2024-01-01", "2024-01-02")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}
