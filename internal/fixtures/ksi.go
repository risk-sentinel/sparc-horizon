package fixtures

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The KSI crosswalk both fixture sets carry (#19, P2-5): FedRAMP's own entries
// from each FedRAMP 20x Key Security Indicator to NIST SP 800-53 Rev 5, written
// as SPARC exports them, so the KSI axis is drawn from what production will
// read. The entries are copied, with their provenance, into
// ksi-crosswalk.json; the rules file is not vendored. The owner chose real
// entries over invented ones, 2026-12-12.

//go:embed ksi-crosswalk.json
var ksiCrosswalkJSON []byte

const pathKSICrosswalk = "oscal/mapping-fedramp-20x-ksi.json"

// ksiCrosswalkSource is ksi-crosswalk.json.
type ksiCrosswalkSource struct {
	About            string `json:"about"`
	SourceRepository string `json:"source_repository"`
	SourceCommit     string `json:"source_commit"`
	ReleaseTag       string `json:"release_tag"`
	File             string `json:"file"`
	SHA256           string `json:"sha256"`
	Entries          []struct {
		KSI     string `json:"ksi"`
		Control string `json:"control"`
	} `json:"entries"`
}

func readKSICrosswalk() (ksiCrosswalkSource, error) {
	var s ksiCrosswalkSource
	if err := json.Unmarshal(ksiCrosswalkJSON, &s); err != nil {
		return s, fmt.Errorf("ksi-crosswalk.json: %w", err)
	}
	if len(s.Entries) == 0 || s.ReleaseTag == "" || s.SHA256 == "" {
		return s, fmt.Errorf("ksi-crosswalk.json: no entries, or no provenance")
	}
	return s, nil
}

// The mapping collection, in the field order SPARC's
// OscalMappingExportService writes. go-oscal's MappingCollection is not used:
// it types `mappings` as one object, and SPARC writes the schema's array
// (docs/dev/go-oscal-mapping-collection-mappings.md).
type (
	mappingCollectionDoc struct {
		MappingCollection mappingCollection `json:"mapping-collection"`
	}
	mappingCollection struct {
		UUID       string            `json:"uuid"`
		Metadata   mappingMetadata   `json:"metadata"`
		Provenance mappingProvenance `json:"provenance"`
		Mappings   []mappingSet      `json:"mappings"`
		BackMatter mappingBackMatter `json:"back-matter"`
	}
	mappingMetadata struct {
		Title        string         `json:"title"`
		LastModified time.Time      `json:"last-modified"`
		Version      string         `json:"version"`
		OscalVersion string         `json:"oscal-version"`
		Roles        []mappingRole  `json:"roles"`
		Parties      []mappingParty `json:"parties"`
	}
	mappingRole struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	mappingParty struct {
		UUID string `json:"uuid"`
		Type string `json:"type"`
		Name string `json:"name"`
	}
	mappingProvenance struct {
		Method             string `json:"method"`
		MatchingRationale  string `json:"matching-rationale"`
		Status             string `json:"status"`
		MappingDescription string `json:"mapping-description"`
	}
	mappingSet struct {
		UUID           string          `json:"uuid"`
		SourceResource mappingResource `json:"source-resource"`
		TargetResource mappingResource `json:"target-resource"`
		Maps           []mappingMap    `json:"maps"`
	}
	mappingResource struct {
		Type string `json:"type"`
		Href string `json:"href"`
	}
	mappingMap struct {
		UUID         string         `json:"uuid"`
		Relationship string         `json:"relationship"`
		Sources      []mappingIDRef `json:"sources"`
		Targets      []mappingIDRef `json:"targets"`
	}
	mappingIDRef struct {
		Type  string `json:"type"`
		IDRef string `json:"id-ref"`
	}
	mappingBackMatter struct {
		Resources []mappingCatalog `json:"resources"`
	}
	mappingCatalog struct {
		UUID  string        `json:"uuid"`
		Title string        `json:"title"`
		Props []mappingProp `json:"props"`
	}
	mappingProp struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
)

// ksiCrosswalk is the crosswalk as SPARC's KSI import builds and exports it
// (FedrampKsiImportService#rebuild_crosswalk): one map per indicator and
// target, relationship `intersects`, versioned by the FedRAMP release.
func (g *Generator) ksiCrosswalk() (mappingCollectionDoc, error) {
	src, err := readKSICrosswalk()
	if err != nil {
		return mappingCollectionDoc{}, err
	}
	const slug = "fedramp-20x-ksi"
	source, target := g.objectUUID("mapping", slug, "source-resource"), g.objectUUID("mapping", slug, "target-resource")
	maps := make([]mappingMap, 0, len(src.Entries))
	for _, e := range src.Entries {
		maps = append(maps, mappingMap{
			UUID:         g.objectUUID("mapping", slug, "map", e.KSI, e.Control),
			Relationship: "intersects",
			Sources:      []mappingIDRef{{Type: "control", IDRef: e.KSI}},
			Targets:      []mappingIDRef{{Type: "control", IDRef: e.Control}},
		})
	}
	catalog := func(uuid, title string) mappingCatalog {
		return mappingCatalog{UUID: uuid, Title: title, Props: []mappingProp{{Name: "type", Value: "catalog"}}}
	}
	return mappingCollectionDoc{MappingCollection: mappingCollection{
		UUID: g.documentUUID("mapping", slug),
		Metadata: mappingMetadata{
			Title: view.KSICrosswalkTitle, LastModified: BaseDate, Version: src.ReleaseTag, OscalVersion: OSCALVersion,
			Roles:   []mappingRole{{ID: "creator", Title: "Document Creator"}},
			Parties: []mappingParty{{UUID: g.objectUUID("mapping", slug, "party"), Type: "organization", Name: "SPARC Horizon fixture federation"}},
		},
		Provenance: mappingProvenance{
			Method: "human", MatchingRationale: "functional", Status: "complete",
			MappingDescription: "FedRAMP's own crosswalk from each Key Security Indicator to NIST SP 800-53 Rev 5, from the controls[] of FedRAMP/rules " +
				src.ReleaseTag + " (commit " + src.SourceCommit + ", " + src.File + " sha256 " + src.SHA256 + "). FedRAMP authors it; SPARC does not.",
		},
		Mappings: []mappingSet{{
			UUID:           g.objectUUID("mapping", slug, "set"),
			SourceResource: mappingResource{Type: "catalog", Href: "#" + source},
			TargetResource: mappingResource{Type: "catalog", Href: "#" + target},
			Maps:           maps,
		}},
		BackMatter: mappingBackMatter{Resources: []mappingCatalog{
			catalog(source, "FedRAMP 20x Key Security Indicators"),
			catalog(target, "NIST SP 800-53 Rev 5"),
		}},
	}}, nil
}
