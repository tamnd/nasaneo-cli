package nasaneo

import (
	"testing"
)

// These tests are offline: they exercise the domain's metadata and pure string
// functions which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "nasaneo" {
		t.Errorf("Scheme = %q, want nasaneo", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "neo" {
		t.Errorf("Identity.Binary = %q, want neo", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	typ, id, err := Domain{}.Classify("3542519")
	if err != nil {
		t.Fatalf("Classify error: %v", err)
	}
	if typ != "neo" {
		t.Errorf("type = %q, want neo", typ)
	}
	if id != "3542519" {
		t.Errorf("id = %q, want 3542519", id)
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("neo", "3542519")
	if err != nil {
		t.Fatalf("Locate error: %v", err)
	}
	want := "https://ssd.jpl.nasa.gov/tools/sbdb_lookup.html#/?sstr=3542519"
	if got != want {
		t.Errorf("Locate = %q, want %q", got, want)
	}
}
