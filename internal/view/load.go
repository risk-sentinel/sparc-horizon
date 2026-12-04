// Package view computes API v0's read responses from a set of OSCAL documents.
//
// It is what lets Horizon show documents it did not write: an SSP, assessment
// plan, assessment results and POA&M from SPARC or any other OSCAL producer,
// joined through the relationships the OSCAL standard defines rather than
// through conventions only Horizon's fixture generator follows (#120).
//
// The joins, in the evidence chain's order (docs/03-data-model.md):
//
//   - assessment results → SSP: import-ap to the assessment plan, then its
//     import-ssp;
//   - POA&M → SSP: import-ssp, then system-id;
//   - finding → control: target.target-id, an objective or statement id;
//   - finding → observation → component: related-observations, then the
//     observation's subjects;
//   - finding → risk → POA&M item: related-risks, then the item's related
//     findings, risks or observations.
//
// A link that does not resolve is reported as a Problem and the document is
// still used where it can be. Nothing is dropped silently: a missing row looks
// identical to a clean one.
//
// This is not the projection engine. There is no ledger and nothing persists;
// state is computed from the documents at the horizon a request asks for. P2
// builds the rest.
package view

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"sort"
	"strings"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"

	hoscal "github.com/risk-sentinel/sparc-horizon/internal/oscal"
)

// The OSCAL model roots this package reads.
const (
	modelSSP  = "system-security-plan"
	modelAP   = "assessment-plan"
	modelAR   = "assessment-results"
	modelPOAM = "plan-of-action-and-milestones"
	modelCDef = "component-definition"
)

// readModels are the models decoded into go-oscal's types.
var readModels = []string{modelSSP, modelAP, modelAR, modelPOAM, modelCDef}

// MaxDocumentBytes caps one file. A larger one is reported and skipped rather
// than read, because the mock reads documents a tester supplies.
const MaxDocumentBytes = 64 << 20

// Document is one OSCAL file, read and decoded.
type Document struct {
	// Path is relative to the root of the set, with forward slashes.
	Path    string
	Model   string
	Version string
	Bytes   []byte
	Doc     oscal.OscalCompleteSchema

	digest string
}

// SHA256 is the hex digest of the document's bytes as received: what an
// export lists, and what a cell's evidence names (TM-3, TM-9). It is computed
// once, when the document is read, because a View is then shared by
// concurrent requests and must not write to itself.
func (d *Document) SHA256() string {
	if d.digest == "" {
		return digestOf(d.Bytes)
	}
	return d.digest
}

func digestOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// UUID is the document's own UUID, whatever its model.
func (d *Document) UUID() string {
	switch {
	case d.Doc.SystemSecurityPlan != nil:
		return d.Doc.SystemSecurityPlan.UUID
	case d.Doc.AssessmentPlan != nil:
		return d.Doc.AssessmentPlan.UUID
	case d.Doc.AssessmentResults != nil:
		return d.Doc.AssessmentResults.UUID
	case d.Doc.PlanOfActionAndMilestones != nil:
		return d.Doc.PlanOfActionAndMilestones.UUID
	case d.Doc.ComponentDefinition != nil:
		return d.Doc.ComponentDefinition.UUID
	}
	return ""
}

// stem is the file name without directory or extension.
func (d *Document) stem() string {
	base := path.Base(d.Path)
	return strings.TrimSuffix(base, path.Ext(base))
}

// Problem is something in the set that could not be read or joined.
type Problem struct {
	Path string `json:"path"`
	// Stage is where it surfaced: StageLoad, StageLink, StageAssess or
	// StageTree.
	Stage string `json:"stage"`
	// Kind is the tree.Finding kind for a StageTree problem, so a caller can
	// filter on it without matching prose (#149). Empty for other stages.
	Kind   string `json:"kind,omitempty"`
	Detail string `json:"detail"`
}

// Problem stages, in the order a set is read.
const (
	// StageLoad: the file could not be read as a supported OSCAL document.
	StageLoad = "load"
	// StageLink: a document could not be placed, or was placed by a fallback.
	StageLink = "link"
	// StageAssess: part of an assessment result could not be read.
	StageAssess = "assess"
	// StageTree: the tree builder reported a join failure (tree.Finding).
	StageTree = "tree"
)

// Set is every OSCAL document under one root.
type Set struct {
	Docs []*Document
	// NotOSCAL counts JSON files that are not an OSCAL model root (API
	// goldens, evidence files). They are counted, not listed: a fixtures
	// directory has a hundred of them and none is a problem.
	NotOSCAL int
	Problems []Problem
}

// LoadFS reads every *.json file under fsys.
func LoadFS(fsys fs.FS) (*Set, error) {
	files := map[string][]byte{}
	set := &Set{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > MaxDocumentBytes {
			set.note(StageLoad, p, "%d bytes, over the %d cap; skipped", info.Size(), MaxDocumentBytes)
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		files[p] = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	loaded := LoadFiles(files)
	loaded.Problems = append(set.Problems, loaded.Problems...)
	return loaded, nil
}

// LoadFiles reads a set from file contents keyed by path.
func LoadFiles(files map[string][]byte) *Set {
	set := &Set{}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if !strings.HasSuffix(p, ".json") {
			continue
		}
		set.add(p, files[p])
	}
	return set
}

func (s *Set) add(p string, b []byte) {
	model, err := hoscal.Model(b)
	if err != nil {
		s.NotOSCAL++
		return
	}
	version, err := hoscal.Version(b)
	if err != nil {
		s.note(StageLoad, p, "%s", err)
		return
	}
	if !slices.Contains(hoscal.SupportedVersions, version) {
		s.note(StageLoad, p, "OSCAL %s is not one of %v; skipped", version, hoscal.SupportedVersions)
		return
	}
	doc := &Document{Path: p, Model: model, Version: version, Bytes: b, digest: digestOf(b)}
	// Only the models this package reads are decoded; any other OSCAL model is
	// kept as bytes. Decoding one would only test go-oscal's types, and they
	// refuse valid documents: v0.7.2 and v0.7.3 type mapping-collection's
	// `mappings` as one object where the schema also allows an array, which is
	// what SPARC exports (#127, docs/dev/go-oscal-mapping-collection-mappings.md).
	if !slices.Contains(readModels, model) {
		s.Docs = append(s.Docs, doc)
		return
	}
	// Decoded into the 1.2.3 types whatever the version declared. The fields
	// this package reads are unchanged across 1.1.2–1.2.3;
	// docs/dev/go-oscal-local-definitions.md records what the types drop.
	if err := json.Unmarshal(b, &doc.Doc); err != nil {
		s.note(StageLoad, p, "does not decode: %s", err)
		return
	}
	s.Docs = append(s.Docs, doc)
}

func (s *Set) ofModel(model string) []*Document {
	var out []*Document
	for _, d := range s.Docs {
		if d.Model == model {
			out = append(out, d)
		}
	}
	return out
}

func (s *Set) note(stage, p, format string, args ...any) {
	s.Problems = append(s.Problems, Problem{Path: p, Stage: stage, Detail: fmt.Sprintf(format, args...)})
}
