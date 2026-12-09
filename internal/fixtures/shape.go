package fixtures

// Shape is what the generator builds: the organizations, the boundaries and
// their systems, the controls the profile resolves, and which of them the
// provider boundary exports.
//
// There is one generator and two shapes. DefaultShape is the committed fixture
// federation, which TestCommittedFixturesMatch holds byte for byte. ScaleShape
// is the performance gate's boundary (#19, P2-6), generated where it is
// measured and never committed. Both go through the same builders, so the
// scale set has exactly the OSCAL shape the engine is developed against.
type Shape struct {
	Orgs       []Org
	Boundaries []Boundary
	// Controls are the profile's controls, in catalog order.
	Controls []Control
	// Families title the catalog's groups, in the order they group it.
	Families []Control
	// Provider is the slug of the boundary that exports Inherited.
	Provider  string
	Inherited []string
	// CatalogRemarks describes the generated catalog.
	CatalogRemarks string
	// PerResponse selects how controls reach components.
	//
	// false is the fixture rule: control i is answered on two systems chosen
	// by position, and assessed on the first.
	//
	// true is a production boundary's shape: every control is answered at
	// the system level, on the boundary's this-system component, and again on
	// every system whose Controls lists it; every one of those responses is
	// assessed. The owner's measure of a boundary's size is this count of
	// control responses (#19, 2026-12-09).
	PerResponse bool
}

// DefaultShape is the committed fixture federation.
func DefaultShape() Shape {
	return Shape{
		Orgs:           Orgs,
		Boundaries:     Boundaries,
		Controls:       NISTControls,
		Families:       NISTFamilies,
		Provider:       ProviderBoundarySlug,
		Inherited:      InheritedControls,
		CatalogRemarks: "Twelve controls across six families, for the SPARC Horizon fixture federation. Not a substitute for the published catalog.",
	}
}

// thisSystemSlug names a per-response boundary's system-level component. It is
// OSCAL's `this-system` component type: the boundary as a whole, which answers
// a control where no single component does. It has no inventory record, so it
// is not a system node.
const thisSystemSlug = "this-system"

// org is the organization a boundary belongs to in this shape.
func (s Shape) org(b Boundary) Org {
	for _, o := range s.Orgs {
		if o.Slug == b.OrgSlug {
			return o
		}
	}
	return Org{}
}

// provider is the boundary that exports the inherited controls.
func (s Shape) provider() Boundary {
	for _, b := range s.Boundaries {
		if b.Slug == s.Provider {
			return b
		}
	}
	return Boundary{}
}
