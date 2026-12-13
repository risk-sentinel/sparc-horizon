// Package fixtures generates the deterministic OSCAL federation the rest of
// Horizon is developed and tested against.
//
// The phase exit criterion P0 closes on is "UUIDs identical across two
// independent regenerations", which is measurable only if the fixtures come
// from a generator anyone can re-run. Two properties make that hold:
//
//   - Nothing reads the clock, the environment or a system random source.
//     Every date is an offset from BaseDate and every choice comes from a
//     splitmix64 sequence with a constant seed, consumed in a fixed order.
//   - Every identifier is derived, not invented. Objects the key grammar
//     covers get their UUIDs from internal/keys; objects OSCAL identifies
//     natively — documents, parties, components, inventory items — get theirs
//     from the fixture-local scheme below, which is deliberately not the
//     grammar and says so in its hashed input.
//
// Every UUID in the output is provisional. The federation namespace UUID is
// not registered yet (sparc#1155), so the fixtures are regenerated when it
// lands, and freezing them is not this package's to do.
package fixtures

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/risk-sentinel/sparc-horizon/internal/canonical"
	"github.com/risk-sentinel/sparc-horizon/internal/keys"
)

// BaseDate anchors every date in the fixtures. The generator never reads the
// clock: a fixture that changes between runs is not a fixture, and the
// regeneration-stability check would measure the date rather than the
// grammar.
var BaseDate = time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)

// Seed is the constant the deterministic sequence starts from.
const Seed uint64 = 0x5041524332303236 // "SPARC2026"

// localScheme prefixes every fixture-local identifier. The key grammar's
// hashed input always begins with its version ("v1"), so nothing derived here
// can collide with a real key however the field lists change.
const localScheme = "sparc-horizon-fixture"

// Generator builds the fixture federation under one federation namespace.
type Generator struct {
	ns    uuid.UUID
	keys  keys.Deriver
	rng   *prng
	shape Shape
}

// New returns a generator of the fixture federation, deriving under ns.
func New(ns uuid.UUID) *Generator { return NewWithShape(ns, DefaultShape()) }

// NewWithShape returns a generator of shape s, deriving under ns.
func NewWithShape(ns uuid.UUID, s Shape) *Generator {
	return &Generator{ns: ns, keys: keys.New(ns), rng: newPRNG(Seed), shape: s}
}

// documentUUID identifies a fixture document. Document-level UUIDs change per
// revision, as the OSCAL spec intends — a revision is a different document —
// so DocumentVersion is part of the input here and nowhere else.
func (g *Generator) documentUUID(kind, slug string) string {
	return g.localUUID("document", kind, slug, DocumentVersion)
}

// objectUUID identifies something OSCAL models natively and the key grammar
// says nothing about: a party, a component, an inventory item, a statement.
// It is stable across revisions.
func (g *Generator) objectUUID(parts ...string) string {
	return g.localUUID(append([]string{"object"}, parts...)...)
}

func (g *Generator) localUUID(parts ...string) string {
	input := strings.Join(append([]string{localScheme}, parts...), canonical.Separator)
	return uuid.NewSHA1(g.ns, []byte(input)).String()
}

// days returns a date offset from BaseDate.
func days(n int) time.Time { return BaseDate.AddDate(0, 0, n) }

// sha256Hex is the digest of the bytes a fixture actually emits, so every
// back-matter hash in the tree is a hash of a file that is really there.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	// OSCAL values carry "&" and "<" in prose and hrefs; escaping them to
	// & would make the fixtures diff badly against anything that does
	// not.
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Tree is the generated fixture tree: repository-relative path to file bytes.
type Tree map[string][]byte

// Paths returns the tree's paths in sorted order, so every consumer walks it
// the same way.
func (t Tree) Paths() []string {
	out := make([]string, 0, len(t))
	for p := range t {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// Generate builds the whole fixture tree in memory: the OSCAL documents and
// evidence, then the SPARC API rows, the API goldens and the README derived
// from them. Only the default shape has those: they describe the committed
// federation.
func (g *Generator) Generate() (Tree, error) {
	tree, err := g.OSCAL()
	if err != nil {
		return nil, err
	}
	add := tree.adder()
	for path, doc := range g.sparcAPI() {
		if _, err := add(path, doc); err != nil {
			return nil, err
		}
	}
	if err := g.addAPIResponses(tree, add); err != nil {
		return nil, err
	}

	tree[pathREADME] = g.readme(tree)
	return tree, nil
}

// OSCAL builds the shape's OSCAL documents and the evidence they hash.
//
// The order is load-bearing: a document that references another by hash is
// built after the document it hashes, so every rlink digest is the digest of
// bytes this same run produced.
func (g *Generator) OSCAL() (Tree, error) {
	tree := Tree{}
	add := tree.adder()

	profileBytes, err := g.catalogDocuments(add)
	if err != nil {
		return nil, err
	}

	// The provider's exported responsibilities are read by every consumer, so
	// they are derived once, and the provider's SSP is built first so the
	// consumers can hash the document they leverage.
	exports, err := g.exportedResponsibilities()
	if err != nil {
		return nil, err
	}

	var providerSSPBytes []byte
	for _, b := range g.providerFirst() {
		sspBytes, err := g.boundaryDocuments(add, b, profileBytes, providerSSPBytes, exports)
		if err != nil {
			return nil, err
		}
		if b.Slug == g.shape.Provider {
			providerSSPBytes = sspBytes
		}
	}
	return tree, nil
}

// adder encodes documents into the tree.
func (t Tree) adder() adder {
	return func(path string, doc any) ([]byte, error) {
		b, err := encode(doc)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		t[path] = b
		return b, nil
	}
}

// adder writes one document into the tree and returns its bytes.
type adder func(path string, doc any) ([]byte, error)

// catalogDocuments emits the catalogs, the profile, the provider's component
// definition and the KSI crosswalk, and returns the profile's bytes, which
// every SSP hashes.
func (g *Generator) catalogDocuments(add adder) ([]byte, error) {
	catBytes, err := add(pathNISTCatalog, g.nistCatalog())
	if err != nil {
		return nil, err
	}
	securityHubBytes, err := add(pathSecurityHubCatalog, g.securityHubCatalog())
	if err != nil {
		return nil, err
	}
	profileBytes, err := add(pathProfile, g.profile(catBytes))
	if err != nil {
		return nil, err
	}
	if _, err := add(pathComponentDefinition, g.awsComponentDefinition(securityHubBytes)); err != nil {
		return nil, err
	}
	crosswalk, err := g.ksiCrosswalk()
	if err != nil {
		return nil, err
	}
	if _, err := add(pathKSICrosswalk, crosswalk); err != nil {
		return nil, err
	}
	return profileBytes, nil
}

// boundaryDocuments emits one boundary's SSP, evidence, assessment plan,
// assessment results and POA&M, and returns the SSP's bytes. The order is the
// generator's draw order, which the committed fixtures depend on.
func (g *Generator) boundaryDocuments(add adder, b Boundary, profileBytes, providerSSPBytes []byte, exports map[string]exportedHalf) ([]byte, error) {
	sspBytes, err := add(pathSSP(b), g.ssp(b, profileBytes, providerSSPBytes, exports))
	if err != nil {
		return nil, err
	}

	artifacts := g.evidenceArtifacts(b)
	for i, a := range artifacts {
		written, err := add(a.path, a.doc)
		if err != nil {
			return nil, err
		}
		// The digest the back-matter resource cites is of the bytes just
		// written, not of a string that stands for them.
		artifacts[i].digest = sha256Hex(written)
	}

	assessed, err := g.assess(b, artifacts, sspBytes)
	if err != nil {
		return nil, err
	}
	for _, doc := range []struct {
		path string
		doc  any
	}{
		{pathAssessmentPlan(b), assessed.plan},
		{pathAssessmentResults(b), assessed.results},
		{pathPOAM(b), assessed.poam},
	} {
		if _, err := add(doc.path, doc.doc); err != nil {
			return nil, err
		}
	}
	return sspBytes, nil
}

// addAPIResponses adds the API v0 mock's goldens, computed by internal/view
// from the OSCAL this run just emitted rather than from the generator's own
// state, so every number recomputes from exported documents (#61, #120).
func (g *Generator) addAPIResponses(tree Tree, add adder) error {
	responses, err := g.apiResponses(tree)
	if err != nil {
		return err
	}
	for path, doc := range responses {
		// The README is markdown, not a JSON document.
		if text, ok := doc.(string); ok {
			tree[path] = []byte(text)
			continue
		}
		if _, err := add(path, doc); err != nil {
			return err
		}
	}
	return nil
}

// providerFirst orders the boundaries so the one that exports inherited
// controls is generated before the boundaries that leverage it. A consumer
// records the hash of the provider's SSP, which has to exist first.
func (g *Generator) providerFirst() []Boundary {
	in := g.shape.Boundaries
	out := make([]Boundary, 0, len(in))
	for _, b := range in {
		if b.Slug == g.shape.Provider {
			out = append(out, b)
		}
	}
	for _, b := range in {
		if b.Slug != g.shape.Provider {
			out = append(out, b)
		}
	}
	return out
}

// Write generates the tree and writes it under dir, replacing what is there.
func (g *Generator) Write(dir string) error {
	tree, err := g.Generate()
	if err != nil {
		return err
	}
	return tree.Write(dir)
}

// Write writes the tree under dir, replacing what is there.
func (t Tree) Write(dir string) error {
	for _, p := range t.Paths() {
		full := filepath.Join(dir, filepath.FromSlash(p))
		// Tight modes: git records only the executable bit, so nothing about
		// the committed tree depends on these, and a generator that widens
		// permissions for no reason is one more thing to explain.
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(full, t[p], 0o600); err != nil {
			return err
		}
	}
	return nil
}
