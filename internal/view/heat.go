package view

import (
	"fmt"
	"sort"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/project"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// worseningWindow is how far ahead an expiry marks a passing cell as on its
// way down.
const worseningWindow = 30

// rowData is one heat row before the columns are known.
type rowData struct {
	id, name string
	byColumn map[string][]assessment
	weight   float64
}

// node resolves a node a party may see and that has rows: an organization or
// a boundary.
func (v *View) node(party, id string) (*tree.Node, []*boundary, bool) {
	n, ok := v.nodes[id]
	if !ok || !v.visible(party, id) {
		return nil, nil, false
	}
	bs := v.boundariesUnder(n)
	if len(bs) == 0 {
		return nil, nil, false
	}
	return n, bs, true
}

// Heat draws a node's heatmap at a horizon: rows are its children, columns are
// 800-53 families or KSI themes (ksi.go). Columns order by blockers
// descending, then pass ratio ascending, and nominal ones collapse:
// management by exception. An axis the set cannot draw is a refusal; the API
// asks AxisAvailable first, so it can say why.
func (v *View) Heat(party, id string, at time.Time, axis Axis) (Heat, bool) {
	n, bs, ok := v.node(party, id)
	if !ok || v.AxisAvailable(axis) != nil {
		return Heat{}, false
	}
	return v.heatOf(n, bs, id, at, axis), true
}

// heatOf draws a node's heat with no authorization check: Heat checks first,
// and HeatOf is the materialiser's (materialise.go).
func (v *View) heatOf(n *tree.Node, bs []*boundary, id string, at time.Time, axis Axis) Heat {
	data := v.rowsOf(n, bs, axis)
	columns, collapsed := orderColumns(columnAggs(data, at))
	rows := make([]Row, 0, len(data))
	for _, r := range data {
		rows = append(rows, r.render(columns, at))
	}
	h := Heat{
		Node: id, Horizon: at.Format(DateLayout), Axis: string(axis),
		Columns: columns, Collapsed: collapsed, Rows: rows,
	}
	if axis == AxisKSI {
		ref, off := v.ksi.ref, v.offAxis(axis, bs)
		h.Mapping, h.OffAxis = &ref, &off
	}
	return h
}

// rowsOf gathers a node's children as rows, in tree order: an organization's
// rows are its boundaries, a boundary's rows are its systems. Each row's
// assessments are filed under every column the axis draws them in.
func (v *View) rowsOf(n *tree.Node, bs []*boundary, axis Axis) []rowData {
	collect := func(id, name string, as []assessment, weight float64) rowData {
		byColumn := map[string][]assessment{}
		for i := range as {
			for _, col := range v.columnsOf(axis, &as[i]) {
				byColumn[col] = append(byColumn[col], as[i])
			}
		}
		return rowData{id: id, name: name, byColumn: byColumn, weight: weight}
	}

	var data []rowData
	if n.NodeType == tree.Organization {
		for _, b := range bs {
			data = append(data, collect(b.id(), b.name, v.assessed[b.id()], b.weight()))
		}
		return data
	}
	b := bs[0]
	byComponent := map[string][]assessment{}
	for _, a := range v.assessed[b.id()] {
		byComponent[a.component] = append(byComponent[a.component], a)
	}
	for _, s := range n.Children {
		data = append(data, collect(s.ID, s.Name, byComponent[s.ID], b.weight()))
	}
	return data
}

// columnAggs rolls every row into each column in one Roll call.
// Roll returns an Agg with no weight of its own, so folding a running total
// back in as a child would multiply it away (#117).
func columnAggs(data []rowData, at time.Time) map[string]project.Agg {
	kids := map[string][]project.Agg{}
	for _, r := range data {
		for col, as := range r.byColumn {
			agg, _ := aggregate(col, as, r.weight, at)
			kids[col] = append(kids[col], agg)
		}
	}
	out := make(map[string]project.Agg, len(kids))
	for col, k := range kids {
		out[col] = project.Roll(k)
	}
	return out
}

// render emits cells for the drawn columns, in column order. A column the row
// has nothing in is omitted rather than drawn as passing: they are not the
// same claim, and the HUD draws a gap.
func (r rowData) render(columns []string, at time.Time) Row {
	row := Row{ID: r.id, Name: r.name, Cells: []Cell{}}
	for _, col := range columns {
		as, ok := r.byColumn[col]
		if !ok {
			continue
		}
		_, cell := aggregate(col, as, r.weight, at)
		row.Cells = append(row.Cells, cell)
	}
	return row
}

// aggregate rolls one cell's assessments up. It is the same on every axis:
// only which assessments a column holds differs.
func aggregate(col string, as []assessment, weight float64, at time.Time) (project.Agg, Cell) {
	agg := project.Agg{Weight: weight}
	cell := Cell{Col: col}
	soon := at.AddDate(0, 0, worseningWindow)
	for _, a := range as {
		st := a.state(at)
		agg.Total++
		if !st.Down {
			agg.Pass++
		}
		if st.Blocks {
			agg.Blockers++
		}
		if st.Inherited {
			cell.Inherited = true
		}
		if !st.Down && (a.expires != nil && a.expires.Before(soon) || a.milestone != nil && a.milestone.Before(soon)) {
			cell.Worsening = true
		}
	}
	cell.Blockers = agg.Blockers
	cell.State = string(project.StateOf(agg))
	return agg, cell
}

func orderColumns(colAgg map[string]project.Agg) (columns, collapsed []string) {
	keys := make([]string, 0, len(colAgg))
	for k := range colAgg {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sort.SliceStable(keys, func(i, j int) bool {
		a, b := colAgg[keys[i]], colAgg[keys[j]]
		if a.Blockers != b.Blockers {
			return a.Blockers > b.Blockers
		}
		return ratio(a) < ratio(b)
	})
	columns, collapsed = []string{}, []string{}
	for _, k := range keys {
		if project.StateOf(colAgg[k]) == project.StateNominal {
			collapsed = append(collapsed, k)
			continue
		}
		columns = append(columns, k)
	}
	return columns, collapsed
}

func ratio(a project.Agg) float64 {
	if a.Total == 0 {
		return 1
	}
	return a.Pass / a.Total
}

// Cell is the drill-down for one drawn column: the controls down in it,
// blocking first, then by control id and component. On the KSI axis each
// control names the indicators that put it in the column.
func (v *View) Cell(party, id, col string, at time.Time, axis Axis) (CellDetail, bool) {
	heat, ok := v.Heat(party, id, at, axis)
	if !ok || !contains(heat.Columns, col) {
		return CellDetail{}, false
	}
	_, bs, _ := v.node(party, id)
	detail := CellDetail{Node: id, Col: col, Horizon: at.Format(DateLayout)}
	for _, b := range bs {
		detail.Controls = append(detail.Controls, v.downIn(v.assessed[b.id()], axis, col, at)...)
	}
	if len(detail.Controls) == 0 {
		return CellDetail{}, false
	}
	sortControls(detail.Controls)
	return detail, true
}

// downIn is the controls in a column that are down at the horizon.
func (v *View) downIn(as []assessment, axis Axis, col string, at time.Time) []Control {
	var out []Control
	for i := range as {
		a := &as[i]
		if !v.inColumn(axis, a, col) {
			continue
		}
		st := a.state(at)
		if !st.Down {
			continue
		}
		c := Control{
			ControlID: a.controlID,
			Component: a.component,
			State:     string(project.StateOf(project.Agg{Total: 1, Blockers: boolInt(st.Blocks)})),
			Reason:    reasonFor(*a, at),
			BlocksATO: a.blocksATO,
			Chain:     a.requirement,
		}
		if a.expires != nil {
			c.Expires = a.expires.Format(DateLayout)
		}
		if axis == AxisKSI {
			c.Via = v.ksi.indicators(a.controlID, col)
		}
		out = append(out, c)
	}
	return out
}

func sortControls(cs []Control) {
	sort.SliceStable(cs, func(i, j int) bool {
		x, y := cs[i], cs[j]
		if x.BlocksATO != y.BlocksATO {
			return x.BlocksATO
		}
		if x.ControlID != y.ControlID {
			return x.ControlID < y.ControlID
		}
		return x.Component < y.Component
	})
}

// reasonFor states the consequence with the item, which is the HUD's rule.
// The cases are in the order the evidence chain reads: the finding, then the
// evidence's expiry, then the POA&M, then what the control inherits.
func reasonFor(a assessment, at time.Time) string {
	switch {
	case a.failing && a.blocksATO:
		return "Not satisfied, and the open risk blocks the authorization."
	case a.failing:
		return "Not satisfied at the assessment."
	case a.expires != nil && !a.expires.After(at):
		return fmt.Sprintf("Evidence expires %s, before the %s horizon.", a.expires.Format(DateLayout), at.Format(DateLayout))
	case a.milestoneOpenBy(at):
		return fmt.Sprintf("POA&M milestone due %s is still open at the %s horizon.", a.milestone.Format(DateLayout), at.Format(DateLayout))
	}
	// The provider is not named. It may be a boundary outside the caller's
	// tree, and a reason must not disclose what a 404 would hide; the
	// leveraging SSP's own leveraged authorizations say who it is.
	if p := a.providerDown(at, maxInheritance); p != nil {
		return fmt.Sprintf("Inherited, and the provider's %s is down at the %s horizon.", p.controlID, at.Format(DateLayout))
	}
	return "Down at the horizon."
}

// NextAction is the single focal point under a node: a blocking control
// first, then the one whose evidence runs out soonest.
func (v *View) NextAction(party, id string, at time.Time) (NextAction, bool) {
	_, bs, ok := v.node(party, id)
	if !ok {
		return NextAction{}, false
	}
	return v.nextActionOf(bs, id, at), true
}

// nextActionOf ranks with no authorization check: see heatOf.
func (v *View) nextActionOf(bs []*boundary, id string, at time.Time) NextAction {
	var best *assessment
	for _, b := range bs {
		as := v.assessed[b.id()]
		for i := range as {
			a := &as[i]
			st := a.state(at)
			if !st.Down {
				continue
			}
			if best == nil || (st.Blocks && !best.blocksATO) ||
				(st.Blocks == best.blocksATO && earlier(a.expires, best.expires)) {
				best = a
			}
		}
	}
	horizon := at.Format(DateLayout)
	if best == nil {
		return NextAction{
			Node: id, Title: "Nothing is down at this horizon.",
			Consequence: "No control in view fails, expires or has an open milestone before " + horizon + ".",
			Horizon:     horizon,
		}
	}
	consequence := "The control is down at the horizon."
	if best.blocksATO {
		consequence = "An open risk on this control blocks the authorization for " + best.boundary.name + "."
	}
	return NextAction{
		Node: id, Title: "Resolve " + best.controlID + " on " + best.boundary.name,
		Consequence: consequence, ControlID: best.controlID, Chain: best.requirement, Horizon: horizon,
	}
}

// earlier orders expiries with "never expires" last.
func earlier(a, b *time.Time) bool {
	switch {
	case a == nil:
		return false
	case b == nil:
		return true
	}
	return a.Before(*b)
}

func contains(xs []string, x string) bool {
	for _, have := range xs {
		if have == x {
			return true
		}
	}
	return false
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// CellEvidence is what one drawn cell was computed from: every observation
// and POA&M item behind every control in it, passing or not, and behind what
// those controls inherit (TM-3). Sorted and without repeats, so it compares
// as a set.
//
// It is not served. A provider's evidence names documents in a boundary the
// caller may not be able to see, so exposing it through the API needs the
// provider's half filtered by the 404 rule first (P2-4, with materialisation).
func (v *View) CellEvidence(party, id, col string, at time.Time, axis Axis) ([]project.Evidence, bool) {
	heat, ok := v.Heat(party, id, at, axis)
	if !ok || !contains(heat.Columns, col) {
		return nil, false
	}
	_, bs, _ := v.node(party, id)
	seen := map[project.Evidence]bool{}
	for _, b := range bs {
		as := v.assessed[b.id()]
		for i := range as {
			if v.inColumn(axis, &as[i], col) {
				as[i].collectEvidence(seen, maxInheritance)
			}
		}
	}
	out := make([]project.Evidence, 0, len(seen))
	for e := range seen {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return evidenceLess(out[i], out[j]) })
	return out, true
}

// collectEvidence adds an assessment's evidence, and its providers', to a set.
func (a *assessment) collectEvidence(into map[project.Evidence]bool, depth int) {
	for _, e := range a.evidence {
		into[e] = true
	}
	if depth == 0 {
		return
	}
	for _, p := range a.providers {
		p.collectEvidence(into, depth-1)
	}
}

// evidenceLess orders evidence by path, then kind, then uuid.
func evidenceLess(x, y project.Evidence) bool {
	if x.Path != y.Path {
		return x.Path < y.Path
	}
	if x.Kind != y.Kind {
		return x.Kind < y.Kind
	}
	return x.UUID < y.UUID
}
