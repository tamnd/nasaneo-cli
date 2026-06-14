// Package nasaneo exposes the NASA NeoWs near-Earth object API as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/nasaneo-cli/nasaneo"
//
// The same Domain also builds the standalone neo binary (see cli.NewApp).
package nasaneo

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/tamnd/any-cli/kit"
)

func init() { kit.Register(Domain{}) }

// Domain is the nasaneo driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "nasaneo",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "neo",
			Short:  "NASA near-Earth object catalog",
			Long: `neo queries NASA's NeoWs API for near-Earth asteroids including diameter estimates,
close approach distances, velocity, and hazard classification.

Uses DEMO_KEY by default (30 req/hr). Set --key for higher limits (register at api.nasa.gov).`,
			Site: Host,
			Repo: "https://github.com/tamnd/nasaneo-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "feed",
		Group:   "read",
		List:    true,
		Summary: "List near-Earth objects for a date range (max 7 days)",
	}, feedOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "get",
		Group:   "read",
		Single:  true,
		Summary: "Get a single NEO by NASA asteroid ID",
		Args:    []kit.Arg{{Name: "id", Help: "NASA asteroid ID (e.g. 3542519)"}},
	}, getOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "browse",
		Group:   "read",
		List:    true,
		Summary: "Browse the full NEO catalog",
	}, browseOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "stats",
		Group:   "read",
		Single:  true,
		Summary: "Get total NEO database counts",
	}, statsOp)
}

// newClient builds the NeoWs client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type feedInput struct {
	Start  string  `kit:"flag" help:"start date (YYYY-MM-DD)"`
	End    string  `kit:"flag" help:"end date (YYYY-MM-DD)"`
	Key    string  `kit:"flag" help:"NASA API key" default:"DEMO_KEY"`
	Client *Client `kit:"inject"`
}

func (f feedInput) client() *Client {
	if f.Key != "" && f.Key != "DEMO_KEY" {
		f.Client.cfg.APIKey = f.Key
	}
	return f.Client
}

type getInput struct {
	ID     string  `kit:"arg" help:"NASA asteroid ID (e.g. 3542519)"`
	Key    string  `kit:"flag" help:"NASA API key" default:"DEMO_KEY"`
	Client *Client `kit:"inject"`
}

func (g getInput) client() *Client {
	if g.Key != "" && g.Key != "DEMO_KEY" {
		g.Client.cfg.APIKey = g.Key
	}
	return g.Client
}

type browseInput struct {
	Page   int     `kit:"flag" help:"page number (0-indexed)" default:"0"`
	Size   int     `kit:"flag" help:"page size (max 20)" default:"20"`
	Key    string  `kit:"flag" help:"NASA API key" default:"DEMO_KEY"`
	Client *Client `kit:"inject"`
}

func (b browseInput) client() *Client {
	if b.Key != "" && b.Key != "DEMO_KEY" {
		b.Client.cfg.APIKey = b.Key
	}
	return b.Client
}

type statsInput struct {
	Key    string  `kit:"flag" help:"NASA API key" default:"DEMO_KEY"`
	Client *Client `kit:"inject"`
}

func (s statsInput) client() *Client {
	if s.Key != "" && s.Key != "DEMO_KEY" {
		s.Client.cfg.APIKey = s.Key
	}
	return s.Client
}

// --- handlers ---

func feedOp(ctx context.Context, in feedInput, emit func(NEO) error) error {
	start := in.Start
	if start == "" {
		start = time.Now().Format("2006-01-02")
	}
	end := in.End
	if end == "" {
		end = time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	}
	neos, err := in.client().Feed(ctx, start, end)
	if err != nil {
		return err
	}
	for _, neo := range neos {
		if err := emit(neo); err != nil {
			return err
		}
	}
	return nil
}

func getOp(ctx context.Context, in getInput, emit func(*NEO) error) error {
	neo, err := in.client().Get(ctx, in.ID)
	if err != nil {
		return err
	}
	return emit(neo)
}

func browseOp(ctx context.Context, in browseInput, emit func(NEO) error) error {
	size := in.Size
	if size <= 0 {
		size = 20
	}
	neos, err := in.client().Browse(ctx, in.Page, size)
	if err != nil {
		return err
	}
	for _, neo := range neos {
		if err := emit(neo); err != nil {
			return err
		}
	}
	return nil
}

func statsOp(ctx context.Context, in statsInput, emit func(*Stats) error) error {
	stats, err := in.client().Stats(ctx)
	if err != nil {
		return err
	}
	return emit(stats)
}

// Classify turns any input into the canonical (type, id).
func (Domain) Classify(input string) (string, string, error) {
	// If input looks like a numeric ID, classify as neo
	if _, err := strconv.ParseInt(input, 10, 64); err == nil {
		return "neo", input, nil
	}
	return "neo", input, nil
}

// Locate returns the NASA JPL URL for a NEO by ID.
func (Domain) Locate(t, id string) (string, error) {
	return fmt.Sprintf("https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=%s", id), nil
}
