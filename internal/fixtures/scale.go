package fixtures

import (
	"fmt"
	"strings"
)

// The performance gate's boundary (#19, P2-6; docs/09-acceptance.md: heat in
// under 300 ms at p95 with 10,000 controls).
//
// The owner's measure, 2026-12-09: a boundary's size is its control
// responses. A Moderate boundary is responsible for about 650 control parts
// (parents plus enhancements), a High one about 1,045. Each part is answered
// at the system level, and each component answers the controls it is
// responsible for; a small production boundary has 600-800 components (IAM,
// ECS, secrets, ECR, KMS, EC2, S3, RDS, ...). Some controls come from a
// leveraged system. Component controls times components, plus the system
// level, is about 10,000 responses.
//
// ScaleShape is that boundary: 650 parts, each answered at the system level,
// and 700 inventoried components answering 14 controls each, 10,450 responses
// in all, with the physical and media families inherited from a leveraged
// platform boundary. It is generated where it is measured and never committed.

// The scale boundary, as the gate and its tests find it.
const (
	ScaleBoundarySlug  = "scale-prod"
	ScaleBoundaryName  = "Production Platform"
	ScaleBoundaryShort = "PROD"
)

const (
	scaleProviderSlug = "scale-shared"
	// scaleComponents and scaleControlsPerComponent make the responses:
	// 650 + 700 x 14 = 10,450.
	scaleComponents           = 700
	scaleControlsPerComponent = 14
	// scaleSeed draws the components' control sets. It is not the generator's
	// Seed, so the shape is fixed before the generator draws anything.
	scaleSeed uint64 = 0x5343414c45 // "SCALE"
)

// moderateFamilies are the SP 800-53 families a Moderate boundary answers,
// with how many control parts (parents plus enhancements) each holds in this
// shape: 650 in all. The split is illustrative; the total is the owner's.
var moderateFamilies = []struct {
	id, title string
	parts     int
}{
	{"ac", "Access Control", 80},
	{"at", "Awareness and Training", 8},
	{"au", "Audit and Accountability", 40},
	{"ca", "Assessment, Authorization, and Monitoring", 20},
	{"cm", "Configuration Management", 55},
	{"cp", "Contingency Planning", 35},
	{"ia", "Identification and Authentication", 45},
	{"ir", "Incident Response", 25},
	{"ma", "Maintenance", 15},
	{"mp", "Media Protection", 15},
	{"pe", "Physical and Environmental Protection", 30},
	{"pl", "Planning", 10},
	{"ps", "Personnel Security", 15},
	{"pt", "PII Processing and Transparency", 10},
	{"ra", "Risk Assessment", 15},
	{"sa", "System and Services Acquisition", 45},
	{"sc", "System and Communications Protection", 90},
	{"si", "System and Information Integrity", 77},
	{"sr", "Supply Chain Risk Management", 20},
}

// inheritedFamilies are answered by the leveraged platform: a boundary on a
// cloud platform inherits its physical, maintenance and media controls.
var inheritedFamilies = []string{"pe", "ma", "mp"}

// serviceTypes are the kinds of component a small production boundary is made
// of, and the families each is responsible for.
var serviceTypes = []struct {
	slug, name string
	families   []string
}{
	{"iam-role", "IAM role", []string{"ac", "ia", "au"}},
	{"ecs-service", "ECS service", []string{"cm", "si", "sc", "au"}},
	{"secret", "Secrets Manager secret", []string{"ia", "sc"}},
	{"ecr-repository", "ECR repository", []string{"cm", "si", "sa", "sr"}},
	{"kms-key", "KMS key", []string{"sc", "ia"}},
	{"ec2-instance", "EC2 instance", []string{"cm", "si", "au", "sc", "ac", "pe", "ma"}},
	{"s3-bucket", "S3 bucket", []string{"sc", "ac", "au", "cp", "mp"}},
	{"rds-instance", "RDS instance", []string{"cp", "sc", "au", "ac"}},
	{"lambda-function", "Lambda function", []string{"cm", "si", "ac"}},
	{"load-balancer", "Load balancer", []string{"sc", "ac", "au"}},
	{"vpc", "VPC", []string{"sc", "ac"}},
	{"log-group", "CloudWatch log group", []string{"au", "si"}},
}

// ScaleShape is the performance gate's federation: one organization, the
// leveraged platform boundary, and the 10,000-response boundary.
func ScaleShape() Shape {
	controls, families := moderateControls()
	byFamily := map[string][]string{}
	var inherited []string
	for _, c := range controls {
		byFamily[c.Family] = append(byFamily[c.Family], c.ID)
		for _, f := range inheritedFamilies {
			if c.Family == f {
				inherited = append(inherited, c.ID)
			}
		}
	}

	rng := newPRNG(scaleSeed)
	systems := make([]System, 0, scaleComponents)
	for i := range scaleComponents {
		st := serviceTypes[i%len(serviceTypes)]
		var pool []string
		for _, f := range st.families {
			pool = append(pool, byFamily[f]...)
		}
		n := i/len(serviceTypes) + 1
		systems = append(systems, System{
			Slug:     fmt.Sprintf("%s-%03d", st.slug, n),
			Name:     fmt.Sprintf("%s %03d", st.name, n),
			Type:     "service",
			Purpose:  st.name + " in the production boundary.",
			Controls: draw(rng, pool, scaleControlsPerComponent),
		})
	}

	shared := []System{
		{Slug: "shared-facilities", Name: "Shared Facilities", Type: "service", Purpose: "Data centre facilities the platform provides.", Controls: inherited},
		{Slug: "shared-maintenance", Name: "Shared Maintenance", Type: "service", Purpose: "Hardware maintenance the platform provides.", Controls: inherited},
		{Slug: "shared-media", Name: "Shared Media Handling", Type: "service", Purpose: "Media sanitisation the platform provides.", Controls: inherited},
	}

	return Shape{
		Orgs: []Org{{ID: 1, Slug: "scale", Name: "Scale Test Organization", Short: "SCALE"}},
		Boundaries: []Boundary{
			{
				ID: 1, Slug: scaleProviderSlug, Name: "Shared Platform", Short: "SHARED", OrgSlug: "scale",
				FIPS: "moderate", NextDecision: "2027-03-01",
				Description: "The leveraged platform: facilities, maintenance and media handling.",
				Systems:     shared,
			},
			{
				ID: 2, Slug: ScaleBoundarySlug, Name: ScaleBoundaryName, Short: ScaleBoundaryShort, OrgSlug: "scale",
				FIPS: "moderate", NextDecision: "2026-11-20",
				Description: "A small production boundary: 650 control parts, 700 components.",
				Systems:     systems,
			},
		},
		Controls:       controls,
		Families:       families,
		Provider:       scaleProviderSlug,
		Inherited:      inherited,
		CatalogRemarks: "Synthetic control parts for the performance gate's boundary: identifiers and structure only, not NIST's control text.",
		PerResponse:    true,
	}
}

// moderateControls are the 650 parts: in each family, a parent, then its
// enhancements, until the family's count is reached.
func moderateControls() ([]Control, []Control) {
	var controls, families []Control
	for _, f := range moderateFamilies {
		families = append(families, Control{ID: f.id, Title: f.title})
		parent := 0
		for made := 0; made < f.parts; {
			parent++
			id := fmt.Sprintf("%s-%d", f.id, parent)
			controls = append(controls, Control{ID: id, Family: f.id, Title: "Synthetic " + strings.ToUpper(id)})
			made++
			// Zero to three enhancements, by position.
			for e := 1; e <= parent%4 && made < f.parts; e++ {
				eid := fmt.Sprintf("%s.%d", id, e)
				controls = append(controls, Control{ID: eid, Family: f.id, Title: "Synthetic " + strings.ToUpper(id) + fmt.Sprintf("(%d)", e)})
				made++
			}
		}
	}
	return controls, families
}

// draw picks n distinct entries of pool, in pool order.
func draw(rng *prng, pool []string, n int) []string {
	if n >= len(pool) {
		return append([]string(nil), pool...)
	}
	picked := make([]bool, len(pool))
	for k := 0; k < n; {
		i := rng.intn(len(pool))
		if !picked[i] {
			picked[i] = true
			k++
		}
	}
	out := make([]string, 0, n)
	for i, id := range pool {
		if picked[i] {
			out = append(out, id)
		}
	}
	return out
}
