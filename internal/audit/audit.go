// Package audit is the recompute-from-OSCAL audit (docs/09-acceptance.md):
// every cell at every tier must recompute identically from exported OSCAL
// alone.
//
// It audits a running server the way an outside auditor would, over HTTP. For
// every persona the server offers it reads the tree, exports every boundary it
// can see, downloads every document each export lists and checks it against
// the SHA-256 the export gave. Then it builds the engine from **those bytes
// alone**, and asks it every question the server answered: the tree, every
// node's heat and every drawn cell on both axes (800-53 families and KSI
// themes), every next action and every chain, at today,
// +7, +14, +30 days and every decision date the SSPs declare. Each answer must
// match the server's byte for byte, and a refusal must be a refusal on both
// sides.
//
// # What it proves, and what it does not
//
// It proves that nothing a caller is shown depends on anything the exports do
// not carry: no held state, no document read and not exported, no default.
// That is the property that makes a projection auditable, and TM-3's
// strongest control: a projection that has been tampered with stops agreeing
// with its own inputs.
//
// It recomputes with the same engine, internal/view, so it does not prove the
// engine right. That is what the engine's table tests are for. It also
// recomputes from the union of every export it can reach, not from one
// boundary's export: an inherited control is down when its provider's is, so
// a leveraging boundary's cells depend on its provider's documents, and a
// boundary's own export cannot carry a provider the caller may not see (the
// 404 rule). Owner decision, 2026-12-04 (#19, P2-2).
//
// NIST SP 800-53: CA-7, on Run.
package audit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// PersonaHeader selects the caller on the mock (docs/04-api.md).
const PersonaHeader = "X-Horizon-Persona"

// The contract's node-scoped and export paths.
const (
	nodesPath  = "/v1/nodes/"
	exportPath = "/v1/export/oscal/"
)

// Offsets are the horizon buckets docs/05-projection-engine.md materialises,
// in days from today. Decision dates are added from the documents.
var Offsets = []int{0, 7, 14, 30}

// maxBody caps one response. A document is capped at view.MaxDocumentBytes.
const maxBody = view.MaxDocumentBytes

// Options configure a run.
type Options struct {
	// Base is the server's root URL, without a trailing slash.
	Base string
	// Today is the first horizon; the others are offsets from it.
	Today time.Time
	// RoleAliases must match the server's -role-alias flags, or the
	// recomputed tree binds roles differently and every answer disagrees.
	RoleAliases map[string]tree.Role
	// HTTP is the client; http.DefaultClient when nil.
	HTTP *http.Client
}

// Report is what a run compared, and what disagreed.
type Report struct {
	Personas   int
	Boundaries int
	Documents  int
	Dates      int
	Nodes      int
	Cells      int
	Chains     int
	Compared   int
	// Heads is the distinct ledger heads the exports stated, `id seq hash`,
	// for a server with a ledger (#19, P2-4). The head is provenance, not a
	// projection, so it is checked for shape and set aside before an export
	// is compared, never recomputed. More than one means the ledger moved
	// during the run.
	Heads      []string
	Mismatches []Mismatch
}

// Mismatch is one answer the server gave that its exports do not reproduce.
type Mismatch struct {
	Persona string
	Path    string
	Detail  string
}

func (m Mismatch) String() string { return m.Persona + " " + m.Path + ": " + m.Detail }

// Empty reports a run that compared nothing in some dimension, which must
// fail: an audit that read no cells says nothing about cells.
func (r Report) Empty() []string {
	var out []string
	for name, n := range map[string]int{
		"personas": r.Personas, "boundaries": r.Boundaries, "documents": r.Documents,
		"dates": r.Dates, "nodes": r.Nodes, "comparisons": r.Compared,
	} {
		if n == 0 {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

type auditor struct {
	opts   Options
	client *http.Client
	report Report
	local  *view.View
}

// NIST: CA-7
// Continuous monitoring is only as good as its answers are reproducible: Run
// shows every answer the server gives follows from the evidence it exports,
// and fails on one that does not.
//
// Run audits the server at opts.Base. An error is a run that could not be
// carried out; a disagreement is a Mismatch in the report.
func Run(ctx context.Context, opts Options) (Report, error) {
	a := &auditor{opts: opts, client: opts.HTTP}
	if a.client == nil {
		a.client = http.DefaultClient
	}
	var personas []view.Persona
	if _, err := a.getJSON(ctx, "", "/mock/personas", &personas); err != nil {
		return a.report, fmt.Errorf("personas: %w", err)
	}
	a.report.Personas = len(personas)

	trees := map[string]*tree.Node{}
	for _, p := range personas {
		var n tree.Node
		code, err := a.getJSON(ctx, p.ID, "/v1/tree", &n)
		if err != nil {
			return a.report, fmt.Errorf("%s: tree: %w", p.ID, err)
		}
		if code == http.StatusOK {
			trees[p.ID] = &n
		}
	}

	files, err := a.collect(ctx, personas, trees)
	if err != nil {
		return a.report, err
	}
	set := view.LoadFiles(files)
	if a.local, err = view.New(set, view.Options{RoleAliases: opts.RoleAliases}); err != nil {
		return a.report, fmt.Errorf("recomputing from the exports: %w", err)
	}

	dates := horizons(opts.Today, files)
	a.report.Dates = len(dates)
	for _, p := range personas {
		a.persona(ctx, p, trees[p.ID], dates)
	}
	return a.report, nil
}

// collect exports every boundary every persona can see and downloads each
// document, checking it against the export's digest. The same href must
// carry the same bytes for every caller.
func (a *auditor) collect(ctx context.Context, personas []view.Persona, trees map[string]*tree.Node) (map[string][]byte, error) {
	files := map[string][]byte{}
	boundaries := map[string]bool{}
	for _, p := range personas {
		for _, b := range nodesOf(trees[p.ID], tree.Boundary) {
			var e view.Export
			code, err := a.getJSON(ctx, p.ID, exportPath+url.PathEscape(b), &e)
			if err != nil {
				return nil, fmt.Errorf("%s: export %s: %w", p.ID, b, err)
			}
			if code != http.StatusOK {
				a.mismatch(p.ID, exportPath+b, fmt.Sprintf("a boundary in the caller's tree is not exportable (%d)", code))
				continue
			}
			boundaries[b] = true
			for _, d := range e.Documents {
				if err := a.download(ctx, p.ID, d, files); err != nil {
					return nil, err
				}
			}
		}
	}
	a.report.Boundaries = len(boundaries)
	a.report.Documents = len(files)
	return files, nil
}

func (a *auditor) download(ctx context.Context, persona string, d view.ExportDocument, files map[string][]byte) error {
	code, body, err := a.get(ctx, persona, d.Href)
	if err != nil {
		return fmt.Errorf("%s: %s: %w", persona, d.Href, err)
	}
	if code != http.StatusOK {
		a.mismatch(persona, d.Href, fmt.Sprintf("the export lists it, and fetching it answered %d", code))
		return nil
	}
	sum := sha256.Sum256(body)
	if got := hex.EncodeToString(sum[:]); got != d.SHA256 {
		a.mismatch(persona, d.Href, "bytes hash to "+got+", the export lists "+d.SHA256)
		return nil
	}
	key := strings.TrimPrefix(d.Href, "/")
	if prev, ok := files[key]; ok && !bytes.Equal(prev, body) {
		a.mismatch(persona, d.Href, "different bytes for different callers")
		return nil
	}
	files[key] = body
	return nil
}

// persona asks every question this persona can ask, of both sides.
func (a *auditor) persona(ctx context.Context, p view.Persona, root *tree.Node, dates []time.Time) {
	a.compare(ctx, p.ID, "/v1/tree", localOf(a.local.Authorizer().Subtree(p.PartyUUID)))
	chains := map[string]bool{}
	for _, id := range nodesOf(root, "") {
		a.report.Nodes++
		for _, at := range dates {
			a.node(ctx, p, id, at, chains)
		}
		if nodeType(root, id) == tree.Boundary {
			e, ok := a.local.Export(p.PartyUUID, id)
			a.compare(ctx, p.ID, exportPath+id, local(e, ok))
		}
	}
	for _, id := range sortedKeys(chains) {
		c, ok := a.local.Chain(p.PartyUUID, id)
		a.compare(ctx, p.ID, "/v1/controls/"+id+"/chain", local(c, ok))
		a.report.Chains++
	}
}

// node compares one node's heat and drawn cells on every axis, and its next
// action, at one date, collecting the chains they name.
func (a *auditor) node(ctx context.Context, p view.Persona, id string, at time.Time, chains map[string]bool) {
	party, q := p.PartyUUID, "?horizon="+at.Format(view.DateLayout)
	for _, axis := range view.Axes {
		a.axis(ctx, p, id, at, q, axis, chains)
	}
	n, ok := a.local.NextAction(party, id, at)
	a.compare(ctx, p.ID, nodesPath+id+"/next-action"+q, local(n, ok))
	if n.Chain != "" {
		chains[n.Chain] = true
	}
}

// axis compares one node's heat and drawn cells on one axis. The 800-53 axis
// is asked for as the default, the way a caller who names no axis asks. An
// axis the exports cannot draw (the KSI axis without exactly one crosswalk
// among them) must be refused by the server too: a server that draws it is
// answering from a crosswalk it did not export.
func (a *auditor) axis(ctx context.Context, p view.Persona, id string, at time.Time, q string, axis view.Axis, chains map[string]bool) {
	party := p.PartyUUID
	if axis != view.AxisNIST {
		q += "&axis=" + url.QueryEscape(string(axis))
	}
	if a.local.AxisAvailable(axis) != nil {
		a.compare(ctx, p.ID, nodesPath+id+"/heat"+q, expected{refusal: http.StatusConflict})
		return
	}
	heat, ok := a.local.Heat(party, id, at, axis)
	a.compare(ctx, p.ID, nodesPath+id+"/heat"+q, local(heat, ok))
	for _, col := range heat.Columns {
		c, ok := a.local.Cell(party, id, col, at, axis)
		a.compare(ctx, p.ID, nodesPath+id+"/cell"+q+"&col="+url.QueryEscape(col), local(c, ok))
		a.report.Cells++
		for _, ctl := range c.Controls {
			chains[ctl.Chain] = true
		}
	}
}

// expected is the recomputed answer: a body, or a refusal with its status
// (404 when refusal is 0: the node is not the caller's).
type expected struct {
	ok      bool
	body    []byte
	refusal int
}

func (e expected) refusedWith() int {
	if e.refusal == 0 {
		return http.StatusNotFound
	}
	return e.refusal
}

// local encodes a recomputed answer exactly as the server encodes one.
func local(v any, ok bool) expected {
	if !ok {
		return expected{}
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(v)
	return expected{ok: true, body: buf.Bytes()}
}

func localOf(n *tree.Node) expected { return local(n, n != nil) }

// compare asks the server and checks it against the recomputed answer. A
// refusal is its status, 404 or 409: its body is the shared error shape, not
// an answer.
func (a *auditor) compare(ctx context.Context, persona, path string, want expected) {
	a.report.Compared++
	code, body, err := a.get(ctx, persona, path)
	if err == nil && code == http.StatusOK && strings.HasPrefix(path, exportPath) {
		if body, err = a.setHeadAside(body); err != nil {
			a.mismatch(persona, path, err.Error())
			return
		}
	}
	switch {
	case err != nil:
		a.mismatch(persona, path, err.Error())
	case !want.ok && code != want.refusedWith():
		a.mismatch(persona, path, fmt.Sprintf("served %d; the exports recompute to a %d refusal", code, want.refusedWith()))
	case want.ok && code != http.StatusOK:
		a.mismatch(persona, path, fmt.Sprintf("served %d; the exports recompute to an answer", code))
	case want.ok && !bytes.Equal(body, want.body):
		a.mismatch(persona, path, "served "+clip(body)+"; the exports recompute "+clip(want.body))
	}
}

// setHeadAside takes an export's `ledger` member out of body, after checking
// it is a well-formed head, and records it. The rest must be exactly an
// export, re-encoded as the server encodes one, so anything else the server
// added still fails the comparison.
func (a *auditor) setHeadAside(body []byte) ([]byte, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil {
		return body, nil // not JSON: the comparison reports it
	}
	raw, ok := members["ledger"]
	if !ok {
		return body, nil
	}
	var h struct {
		ID   string `json:"ledger-id"`
		Seq  int64  `json:"seq"`
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal(raw, &h); err != nil || h.ID == "" || h.Seq < 0 || !hexHash.MatchString(h.Hash) {
		return nil, fmt.Errorf("the export's ledger head is malformed: %s", clip(raw))
	}
	head := fmt.Sprintf("%s %d %s", h.ID, h.Seq, h.Hash)
	if !slices.Contains(a.report.Heads, head) {
		a.report.Heads = append(a.report.Heads, head)
	}
	delete(members, "ledger")
	for k := range members {
		if k != "boundary" && k != "documents" {
			return body, nil // an unexpected member: the comparison reports it
		}
	}
	var e view.Export
	if err := json.Unmarshal(body, &e); err != nil {
		return body, nil
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(e)
	return buf.Bytes(), nil
}

var hexHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (a *auditor) mismatch(persona, path, detail string) {
	a.report.Mismatches = append(a.report.Mismatches, Mismatch{Persona: persona, Path: path, Detail: detail})
}

func (a *auditor) get(ctx context.Context, persona, path string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.opts.Base+path, nil)
	if err != nil {
		return 0, nil, err
	}
	if persona != "" {
		req.Header.Set(PersonaHeader, persona)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return 0, nil, err
	}
	if len(body) > maxBody {
		return 0, nil, fmt.Errorf("response over %d bytes", maxBody)
	}
	return resp.StatusCode, body, nil
}

func (a *auditor) getJSON(ctx context.Context, persona, path string, into any) (int, error) {
	code, body, err := a.get(ctx, persona, path)
	if err != nil || code != http.StatusOK {
		return code, err
	}
	if err := json.Unmarshal(body, into); err != nil {
		return code, fmt.Errorf("%s: %w", path, err)
	}
	return code, nil
}

// horizons are the buckets from today plus every decision date an exported
// SSP declares, sorted and without repeats.
func horizons(today time.Time, files map[string][]byte) []time.Time {
	seen := map[time.Time]bool{}
	for _, d := range Offsets {
		seen[today.AddDate(0, 0, d)] = true
	}
	for _, b := range files {
		for _, d := range decisionDates(b) {
			seen[d] = true
		}
	}
	out := make([]time.Time, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// decisionDates reads the `next-decision-date` props on an SSP's metadata.
func decisionDates(b []byte) []time.Time {
	var doc struct {
		SSP *struct {
			Metadata struct {
				Props []struct {
					Name  string `json:"name"`
					NS    string `json:"ns"`
					Value string `json:"value"`
				} `json:"props"`
			} `json:"metadata"`
		} `json:"system-security-plan"`
	}
	if json.Unmarshal(b, &doc) != nil || doc.SSP == nil {
		return nil
	}
	var out []time.Time
	for _, p := range doc.SSP.Metadata.Props {
		if p.Name != "next-decision-date" || !strings.HasPrefix(p.NS, "https://sparc.risk-sentinel.org/ns") {
			continue
		}
		if t, err := time.Parse(view.DateLayout, p.Value); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// nodesOf lists a tree's node ids, of one type or of every type when kind is
// empty, in tree order.
func nodesOf(n *tree.Node, kind tree.NodeType) []string {
	if n == nil {
		return nil
	}
	var out []string
	if kind == "" || n.NodeType == kind {
		out = append(out, n.ID)
	}
	for _, c := range n.Children {
		out = append(out, nodesOf(c, kind)...)
	}
	return out
}

func nodeType(n *tree.Node, id string) tree.NodeType {
	if n == nil {
		return ""
	}
	if n.ID == id {
		return n.NodeType
	}
	for _, c := range n.Children {
		if t := nodeType(c, id); t != "" {
			return t
		}
	}
	return ""
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// clip shortens a body for a message.
func clip(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		return s[:300] + "…"
	}
	return s
}
