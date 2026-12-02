package sparc

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/defenseunicorns/go-oscal/src/pkg/validation"
)

// readMapping is a mapping collection in the shape SPARC's
// OscalMappingExportService writes (sparc 668c56e0): FedRAMP's KSI crosswalk,
// named by MAPPING_NAME, with four of its real entries from FedRAMP/rules
// 2026.11.02.01.
func readMapping(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/sparc-ksi-crosswalk.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The premise of every mapping test: the fixture is OSCAL SPARC could have
// exported, not merely JSON with the right top-level key.
func TestTheMappingFixtureIsValidOSCAL(t *testing.T) {
	v, err := validation.NewValidator([]byte(readMapping(t)))
	if err != nil {
		t.Fatalf("building a validator: %v", err)
	}
	if err := v.Validate(); err != nil {
		t.Fatalf("the fixture is not valid OSCAL, so it proves nothing: %v", err)
	}
	if got := v.GetSchemaVersion(); got != "1.2.1" {
		t.Errorf("validated against OSCAL %s, want SPARC's default 1.2.1", got)
	}
}

// recorder notes every path a handler is asked for.
type recorder struct {
	mu    sync.Mutex
	paths []string
	next  http.Handler
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.paths = append(r.paths, req.URL.Path)
	r.mu.Unlock()
	r.next.ServeHTTP(w, req)
}

// The fake builds its routes with collection(), so a wrong path would agree
// with itself. The paths here are written out from SPARC's routes.rb instead.
func TestEveryKindIsReadFromSPARCsOwnRoute(t *testing.T) {
	want := map[Kind][2]string{
		SSP:     {"/api/v1/ssp_documents", "/api/v1/ssp_documents/x/export"},
		SAP:     {"/api/v1/sap_documents", "/api/v1/sap_documents/x/export"},
		SAR:     {"/api/v1/sar_documents", "/api/v1/sar_documents/x/export"},
		POAM:    {"/api/v1/poam_documents", "/api/v1/poam_documents/x/export"},
		Mapping: {"/api/v1/control_mappings", "/api/v1/control_mappings/x/export"},
	}
	if len(want) != len(Kinds) {
		t.Fatalf("Kinds has %d kinds and this test names %d", len(Kinds), len(want))
	}
	for _, k := range Kinds {
		f := newFake()
		f.add(k, "x", oscalBody(k, "u"))
		rec := &recorder{next: f}
		c, _ := start(t, rec)
		docs, err := c.List(context.Background(), k)
		if err != nil || len(docs) != 1 {
			t.Fatalf("%s: listed %d, %v", k, len(docs), err)
		}
		if _, err := c.Export(context.Background(), docs[0]); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if w := want[k]; !slices.Equal(rec.paths, w[:]) {
			t.Errorf("%s: requested %v, want %v", k, rec.paths, want[k])
		}
	}
}

func TestAMappingExportIsTheMappingModel(t *testing.T) {
	f := newFake()
	f.add(Mapping, "ksi", readMapping(t))
	f.add(Mapping, "an-ssp", oscalBody(SSP, "u"))
	f.add(Mapping, "a-catalog", `{"catalog":{"uuid":"u"}}`)
	c, _ := start(t, f)
	docs, err := c.List(context.Background(), Mapping)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Export(context.Background(), docs[0]); err != nil {
		t.Fatalf("a mapping collection was refused: %v", err)
	}
	for _, d := range docs[1:] {
		if _, err := c.Export(context.Background(), d); !errors.Is(err, ErrNotOSCAL) {
			t.Errorf("%s: got %v, want ErrNotOSCAL", d.Key(), err)
		}
	}
}

func TestAnUnchangedMappingIsServedFromTheCache(t *testing.T) {
	f := newFake()
	f.add(Mapping, "ksi", readMapping(t))
	cache, err := OpenCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := start(t, f, func(cfg *Config) { cfg.Cache = cache })
	d := Document{Kind: Mapping, Slug: "ksi"}
	first, err := c.Export(context.Background(), d)
	if err != nil || first.Unchanged {
		t.Fatalf("first export: unchanged=%v %v", first.Unchanged, err)
	}
	second, err := c.Export(context.Background(), d)
	if err != nil || !second.Unchanged || string(second.Body) != readMapping(t) {
		t.Fatalf("second export: unchanged=%v %v", second.Unchanged, err)
	}
	if f.sent != 1 || f.notMod != 1 {
		t.Fatalf("%d bodies and %d 304s, want 1 and 1", f.sent, f.notMod)
	}
}
