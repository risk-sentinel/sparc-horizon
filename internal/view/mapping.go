package view

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The KSI column axis reads SPARC's crosswalk from each FedRAMP 20x Key
// Security Indicator to NIST SP 800-53 Rev 5 (#19, P2-5; docs/03-data-model.md,
// "Mapping documents"). SPARC exports it as an OSCAL mapping-collection, and
// sparcpull stores it beside the other documents.

// KSICrosswalkTitle is the crosswalk's `metadata.title`: SPARC's MAPPING_NAME.
// The export names its two catalogs only by back-matter title, with uuids
// derived from the mapping's own id, so the title is what there is to select
// on. SPARC keys the crosswalk the same way: each KSI import finds it by this
// name and rebuilds its entries.
const KSICrosswalkTitle = "FedRAMP 20x KSI to NIST SP 800-53 Rev 5"

const modelMapping = "mapping-collection"

// noRelationship is OSCAL's statement that a source and target are NOT
// related; every other relationship places the target under the source.
const noRelationship = "no-relationship"

// ksiID is an indicator id as SPARC writes it (ControlId.canonical): `ksi-`,
// the theme code, then the indicator's own mnemonic.
var ksiID = regexp.MustCompile(`^ksi-([a-z]+)-[a-z0-9-]+$`)

// ErrNoCrosswalk is why the KSI axis is refused: the set holds no mapping
// collection titled KSICrosswalkTitle, or more than one.
var ErrNoCrosswalk = errors.New("the KSI axis needs exactly one crosswalk titled " + `"` + KSICrosswalkTitle + `"`)

// MappingRef names the crosswalk a KSI heat was drawn through.
type MappingRef struct {
	UUID    string `json:"uuid"`
	Title   string `json:"title"`
	Version string `json:"version"`
}

// crosswalk is the KSI crosswalk, indexed by target control.
type crosswalk struct {
	doc *Document
	ref MappingRef
	// themes are the theme codes each control (normal form) is placed
	// under, sorted.
	themes map[string][]string
	// via are the indicators that place a control under a theme, sorted.
	via map[string]map[string][]string
}

// placement is where a control goes on the KSI axis.
func (c *crosswalk) placement(controlID string) []string { return c.themes[normal(controlID)] }

// indicators are the KSI ids that place a control under a theme.
func (c *crosswalk) indicators(controlID, theme string) []string {
	return c.via[normal(controlID)][theme]
}

// mappingCollection is the part of a mapping collection the axis reads. It is
// decoded here rather than through go-oscal, whose v0.7.2 and v0.7.3 type
// `mappings` as one object where the schema allows an array, which is what
// SPARC exports (docs/dev/go-oscal-mapping-collection-mappings.md).
type mappingCollection struct {
	MappingCollection *struct {
		UUID     string `json:"uuid"`
		Metadata struct {
			Title   string `json:"title"`
			Version string `json:"version"`
		} `json:"metadata"`
		Mappings json.RawMessage `json:"mappings"`
	} `json:"mapping-collection"`
}

type mappingEntry struct {
	Maps []struct {
		Relationship string  `json:"relationship"`
		Sources      []idRef `json:"sources"`
		Targets      []idRef `json:"targets"`
	} `json:"maps"`
}

type idRef struct {
	Type  string `json:"type"`
	IDRef string `json:"id-ref"`
}

// decodeMappings reads `mappings` as the schema's array or as one object.
func decodeMappings(raw json.RawMessage) ([]mappingEntry, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '[' {
		var out []mappingEntry
		err := json.Unmarshal(raw, &out)
		return out, err
	}
	var one mappingEntry
	if err := json.Unmarshal(raw, &one); err != nil {
		return nil, err
	}
	return []mappingEntry{one}, nil
}

// readCrosswalk reads a mapping collection as the KSI crosswalk. It returns
// nil, and no error, for a mapping collection with another title. An entry
// whose source is not a KSI id is reported and skipped; it is not guessed at.
func (s *Set) readCrosswalk(d *Document) (*crosswalk, error) {
	var doc mappingCollection
	if err := json.Unmarshal(d.Bytes, &doc); err != nil {
		return nil, err
	}
	mc := doc.MappingCollection
	if mc == nil {
		return nil, errors.New("no mapping-collection")
	}
	if mc.Metadata.Title != KSICrosswalkTitle {
		return nil, nil
	}
	entries, err := decodeMappings(mc.Mappings)
	if err != nil {
		return nil, fmt.Errorf("mappings: %w", err)
	}
	c := &crosswalk{
		doc:    d,
		ref:    MappingRef{UUID: mc.UUID, Title: mc.Metadata.Title, Version: mc.Metadata.Version},
		themes: map[string][]string{},
		via:    map[string]map[string][]string{},
	}
	for _, e := range entries {
		for _, m := range e.Maps {
			if m.Relationship == noRelationship {
				continue
			}
			for _, src := range m.Sources {
				c.add(s, d, src.IDRef, m.Targets)
			}
		}
	}
	for control, byTheme := range c.via {
		for theme, ksis := range byTheme {
			slices.Sort(ksis)
			byTheme[theme] = slices.Compact(ksis)
			c.themes[control] = append(c.themes[control], theme)
		}
		slices.Sort(c.themes[control])
	}
	return c, nil
}

// add places every target under the source indicator's theme.
func (c *crosswalk) add(s *Set, d *Document, source string, targets []idRef) {
	ksi := strings.ToLower(strings.TrimSpace(source))
	m := ksiID.FindStringSubmatch(ksi)
	if m == nil {
		s.note(StageLoad, d.Path, "crosswalk source %q is not a KSI id; its entry is skipped", source)
		return
	}
	theme := strings.ToUpper(m[1])
	for _, t := range targets {
		control := normal(t.IDRef)
		if c.via[control] == nil {
			c.via[control] = map[string][]string{}
		}
		c.via[control][theme] = append(c.via[control][theme], ksi)
	}
}

// loadCrosswalk finds the KSI crosswalk among the set's mapping collections.
// None leaves the axis unavailable; more than one is reported and also leaves
// it unavailable, because choosing between them would be a guess.
func (v *View) loadCrosswalk() {
	var found []*crosswalk
	for _, d := range v.set.ofModel(modelMapping) {
		c, err := v.set.readCrosswalk(d)
		if err != nil {
			v.set.note(StageLoad, d.Path, "mapping-collection does not decode: %s", err)
			continue
		}
		if c != nil {
			found = append(found, c)
		}
	}
	switch len(found) {
	case 0:
		v.ksiRefusal = fmt.Errorf("%w: the set holds none", ErrNoCrosswalk)
	case 1:
		v.ksi = found[0]
	default:
		paths := make([]string, 0, len(found))
		for _, c := range found {
			paths = append(paths, c.doc.Path)
		}
		v.ksiRefusal = fmt.Errorf("%w: %d mapping collections carry that title (%s)", ErrNoCrosswalk, len(found), strings.Join(paths, ", "))
		for _, p := range paths {
			v.set.note(StageLoad, p, "one of %d mapping collections titled %q; the KSI axis is refused until one remains", len(found), KSICrosswalkTitle)
		}
	}
}
