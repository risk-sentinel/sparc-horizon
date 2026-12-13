package view

import (
	"fmt"
	"sort"
	"strings"
	"time"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"

	"github.com/risk-sentinel/sparc-horizon/internal/authz"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// DateLayout is the contract's date format.
const DateLayout = "2006-01-02"

// Options adjust how a set is read.
type Options struct {
	// RoleAliases maps a document's role-id onto a contract role. See
	// tree.Options.
	RoleAliases map[string]tree.Role
	// Issuers are the trusted OIDC issuers. See tree.Options.
	Issuers []string
}

// View answers the read endpoints over one document set.
type View struct {
	set        *Set
	links      *linker
	tree       tree.Result
	authz      *authz.Authorizer
	nodes      map[string]*tree.Node
	cdefReqs   map[string]cdefReq
	assessed   map[string][]assessment // boundary node id -> assessments
	byDocument map[string]*Document    // export href -> document
	docBound   map[string][]*boundary  // export href -> the boundaries exporting it
	// ksi is the KSI crosswalk, or nil with ksiRefusal saying why (mapping.go).
	ksi        *crosswalk
	ksiRefusal error
}

// New joins a set. It fails only when no SSP can be built into a tree; every
// lesser problem is in Problems.
func New(set *Set, opts Options) (*View, error) {
	v := &View{
		set:        set,
		nodes:      map[string]*tree.Node{},
		cdefReqs:   map[string]cdefReq{},
		assessed:   map[string][]assessment{},
		byDocument: map[string]*Document{},
		docBound:   map[string][]*boundary{},
	}
	v.links = link(set)
	if len(v.links.boundaries) == 0 {
		return nil, fmt.Errorf("view: no system-security-plan in the set")
	}

	if err := v.buildTree(opts); err != nil {
		return nil, err
	}
	v.indexComponentDefinitions()
	v.loadCrosswalk()
	for _, b := range v.links.boundaries {
		v.assessed[b.id()] = v.assess(b)
		b.cdefs = cdefsOf(v.assessed[b.id()])
		for _, d := range v.exportDocs(b) {
			v.byDocument[hrefOf(d)] = d
			v.docBound[hrefOf(d)] = append(v.docBound[hrefOf(d)], b)
		}
	}
	v.resolveProviders()
	return v, nil
}

// providedControl is one `export.provided` statement: which boundary
// provides it, for which control, on which of its components.
type providedControl struct {
	b         *boundary
	control   string // normal form
	component string
}

// resolveProviders joins every inherited control to the provider's
// assessments of what it provides: the leveraging SSP's `inherited.
// provided-uuid` to the provider SSP's `export.provided.uuid`, then the
// provider's findings on that control and component. It runs once every
// boundary is assessed, because the provider may come later in the set.
//
// An inheritance that does not resolve is reported, never dropped: the
// control is then judged on its own evidence, and the report says so.
func (v *View) resolveProviders() {
	provided := v.providedIndex()
	for _, b := range v.links.boundaries {
		as := v.assessed[b.id()]
		for i := range as {
			for _, id := range as[i].provided {
				as[i].providers = append(as[i].providers, v.resolveProvided(b, &as[i], id, provided)...)
			}
		}
	}
}

// providedIndex keys every `export.provided` statement in the set by uuid.
func (v *View) providedIndex() map[string]providedControl {
	provided := map[string]providedControl{}
	for _, b := range v.links.boundaries {
		for _, ir := range b.plan.ControlImplementation.ImplementedRequirements {
			for _, bc := range deref(ir.ByComponents) {
				if bc.Export == nil {
					continue
				}
				for _, pr := range deref(bc.Export.Provided) {
					provided[pr.UUID] = providedControl{b: b, control: normal(ir.ControlId), component: bc.ComponentUuid}
				}
			}
		}
	}
	return provided
}

// resolveProvided is the provider assessments one provided uuid resolves to,
// reporting the uuid when it resolves to none.
func (v *View) resolveProvided(b *boundary, a *assessment, id string, provided map[string]providedControl) []*assessment {
	pc, ok := provided[id]
	if !ok {
		v.set.note(StageAssess, b.ssp.Path, "%s inherits provided statement %s, which no SSP in the set exports; judged on its own evidence", a.controlID, id)
		return nil
	}
	found := v.providerAssessments(pc)
	if len(found) == 0 {
		v.set.note(StageAssess, b.ssp.Path, "%s inherits from %s, which has no assessment of %s; judged on its own evidence", a.controlID, pc.b.name, pc.control)
	}
	return found
}

// providerAssessments are the provider's assessments of a provided control:
// on its providing component when the provider assessed that one, otherwise
// every assessment of the control.
func (v *View) providerAssessments(pc providedControl) []*assessment {
	var onComponent, all []*assessment
	as := v.assessed[pc.b.id()]
	for i := range as {
		if normal(as[i].controlID) != pc.control {
			continue
		}
		all = append(all, &as[i])
		if as[i].component == pc.component {
			onComponent = append(onComponent, &as[i])
		}
	}
	if len(onComponent) > 0 {
		return onComponent
	}
	return all
}

// buildTree builds the tree and authorizer from the SSPs, reporting what did
// not join.
func (v *View) buildTree(opts Options) error {
	plans := make([]*oscal.SystemSecurityPlan, 0, len(v.links.boundaries))
	for _, b := range v.links.boundaries {
		plans = append(plans, b.plan)
	}
	res, err := tree.BuildWith(plans, tree.Options{RoleAliases: opts.RoleAliases, Issuers: opts.Issuers})
	if err != nil {
		return fmt.Errorf("view: %w", err)
	}
	// A finding's source is the SSP's first system-id, or its uuid when it
	// has none (tree.boundarySystemID). Report the file instead, so a reader
	// can open it; a system-id two SSPs share names both files.
	files := map[string][]string{}
	for _, b := range v.links.boundaries {
		src := b.plan.UUID
		if ids := b.plan.SystemCharacteristics.SystemIds; len(ids) > 0 {
			src = ids[0].ID
		}
		files[src] = append(files[src], b.ssp.Path)
	}
	for _, f := range res.Findings {
		path := f.Source
		if ps := files[f.Source]; len(ps) > 0 {
			path = strings.Join(ps, ", ")
		}
		v.set.Problems = append(v.set.Problems, Problem{Path: path, Stage: StageTree, Kind: f.Kind, Detail: f.Detail})
	}
	v.tree = res
	if v.authz, err = authz.New(res); err != nil {
		return fmt.Errorf("view: %w", err)
	}
	index(res.Root, v.nodes)
	return nil
}

// indexComponentDefinitions keys each component definition's requirements by
// control, for controls that reach a boundary only through one.
func (v *View) indexComponentDefinitions() {
	for _, d := range v.set.ofModel(modelCDef) {
		for _, c := range deref(d.Doc.ComponentDefinition.Components) {
			for _, ci := range deref(c.ControlImplementations) {
				v.indexRequirements(d, ci.ImplementedRequirements)
			}
		}
	}
}

// cdefReq is a component definition's requirement for a control, and the
// document that carries it.
type cdefReq struct {
	uuid string
	doc  *Document
}

func (v *View) indexRequirements(d *Document, irs []oscal.ImplementedRequirementControlImplementation) {
	for _, ir := range irs {
		if _, ok := v.cdefReqs[normal(ir.ControlId)]; !ok {
			v.cdefReqs[normal(ir.ControlId)] = cdefReq{uuid: ir.UUID, doc: d}
		}
	}
}

// cdefsOf are the component definitions a boundary's assessments key a
// requirement on, in path order.
func cdefsOf(as []assessment) []*Document {
	seen := map[*Document]bool{}
	var out []*Document
	for _, a := range as {
		if a.cdef != nil && !seen[a.cdef] {
			seen[a.cdef] = true
			out = append(out, a.cdef)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func index(n *tree.Node, into map[string]*tree.Node) {
	if n == nil {
		return
	}
	into[n.ID] = n
	for _, c := range n.Children {
		index(c, into)
	}
}

// Problems is everything in the set that did not read or join.
func (v *View) Problems() []Problem { return v.set.Problems }

// Tree is the whole tree, its bindings and findings.
func (v *View) Tree() tree.Result { return v.tree }

// Authorizer decides visibility for the set.
func (v *View) Authorizer() *authz.Authorizer { return v.authz }

// Subtree is the caller's tree: every node party holds a role on or beneath,
// or nil for a party that holds none.
func (v *View) Subtree(party string) *tree.Node { return v.authz.Subtree(party) }

// Summary describes what loaded, for a startup log.
func (v *View) Summary() string {
	counts := map[string]int{}
	for _, d := range v.set.Docs {
		counts[d.Model]++
	}
	placed := 0
	for _, b := range v.links.boundaries {
		placed += len(v.assessed[b.id()])
	}
	return fmt.Sprintf("%d SSP, %d assessment plan, %d assessment results, %d POA&M, %d component definition, %d mapping collection; "+
		"%d boundaries, %d assessed control-component pairs, %d other JSON files ignored, %d problems",
		counts[modelSSP], counts[modelAP], counts[modelAR],
		counts[modelPOAM], counts[modelCDef], counts[modelMapping],
		len(v.links.boundaries), placed, v.set.NotOSCAL, len(v.set.Problems))
}

// visible reports whether party may see node.
func (v *View) visible(party, node string) bool { return v.authz.Visible(party, node) }

// boundariesUnder is the boundaries beneath a node, in tree order, or nil for
// a node that is neither an organization nor a boundary.
func (v *View) boundariesUnder(n *tree.Node) []*boundary {
	switch n.NodeType {
	case tree.Boundary:
		if b := v.links.byNode[n.ID]; b != nil {
			return []*boundary{b}
		}
		return nil
	case tree.Organization:
		var out []*boundary
		for _, c := range n.Children {
			if b := v.links.byNode[c.ID]; b != nil {
				out = append(out, b)
			}
		}
		return out
	}
	return nil
}

// Chain is the evidence chain for an implemented requirement.
func (v *View) Chain(party, requirement string) (Chain, bool) {
	for _, b := range v.links.boundaries {
		for _, a := range v.assessed[b.id()] {
			if a.requirement != requirement {
				continue
			}
			// A requirement is visible when its component is; one about no
			// node in the tree (an uninventoried component, or none) is
			// visible with its boundary.
			subject := a.component
			if _, isNode := v.nodes[subject]; !isNode {
				subject = b.id()
			}
			// A requirement from a shared component definition recurs in
			// every boundary that inherits it; the caller gets the first
			// one they can see.
			if v.visible(party, subject) {
				return chainOf(a), true
			}
		}
	}
	return Chain{}, false
}

func chainOf(a assessment) Chain {
	c := Chain{
		Requirement: a.requirement,
		ControlID:   a.controlID,
		Component:   a.component,
		Resource:    a.resource,
		Observation: a.observation,
		Finding:     a.finding,
		Risk:        a.risk,
		BlocksATO:   a.blocksATO,
		PoamItem:    a.poamItem,
	}
	if a.expires != nil {
		c.Expires = a.expires.Format(DateLayout)
	}
	return c
}

// exportDocs are a boundary's SSP, assessment results, POA&Ms, the
// component definitions its requirements come from and the KSI crosswalk, in
// that order. Together with the exports of the boundaries it inherits from,
// they are everything its answers are computed from: the recompute audit
// (internal/audit) fails on anything else. The crosswalk is in every export
// because it is in every answer on the KSI axis, and so in every node's
// dependencies.
func (v *View) exportDocs(b *boundary) []*Document {
	out := []*Document{b.ssp}
	out = append(out, b.ars...)
	out = append(out, b.poams...)
	out = append(out, b.cdefs...)
	if v.ksi != nil {
		out = append(out, v.ksi.doc)
	}
	return out
}

// hrefOf is where the mock serves a document: under /oscal/, with a leading
// "oscal/" directory folded in so the fixtures keep their paths.
func hrefOf(d *Document) string {
	return "/oscal/" + strings.TrimPrefix(d.Path, "oscal/")
}

// Export lists a visible boundary's documents, named by slug or SSP UUID.
func (v *View) Export(party, ref string) (Export, bool) {
	b := v.boundaryByRef(ref)
	if b == nil || !v.visible(party, b.id()) {
		return Export{}, false
	}
	out := Export{Boundary: b.slug, Documents: []ExportDocument{}}
	for _, d := range v.exportDocs(b) {
		out.Documents = append(out.Documents, ExportDocument{Model: d.Model, Href: hrefOf(d), SHA256: d.SHA256()})
	}
	return out, true
}

func (v *View) boundaryByRef(ref string) *boundary {
	for _, b := range v.links.boundaries {
		if b.slug == ref || strings.EqualFold(b.id(), ref) || strings.EqualFold(b.plan.UUID, ref) {
			return b
		}
	}
	return nil
}

// Document returns an exported document's bytes, unchanged, when its boundary
// is visible. href is the path an Export listed.
func (v *View) Document(party, href string) ([]byte, bool) {
	d, ok := v.byDocument[href]
	if !ok {
		return nil, false
	}
	for _, b := range v.docBound[href] {
		if v.visible(party, b.id()) {
			return d.Bytes, true
		}
	}
	return nil, false
}

// ParseHorizon reads the contract's horizon parameter; empty means def.
func ParseHorizon(s string, def time.Time) (time.Time, error) {
	if s == "" {
		return def, nil
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("horizon must be YYYY-MM-DD: %w", err)
	}
	return t, nil
}

// Chains is every assessment's chain, unscoped, for the fixture generator's
// goldens. The mock answers through Chain, which applies visibility.
func (v *View) Chains() []Chain {
	var out []Chain
	for _, b := range v.links.boundaries {
		for _, a := range v.assessed[b.id()] {
			out = append(out, chainOf(a))
		}
	}
	return out
}
