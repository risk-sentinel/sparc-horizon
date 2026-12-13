package view

import (
	"errors"
	"slices"
)

// Axis is a heat's column vocabulary (api/openapi.yaml, `axis`).
type Axis string

// The axes. On AxisNIST a column is an 800-53 family; on AxisKSI it is a
// FedRAMP 20x KSI theme, reached through the crosswalk (mapping.go).
const (
	AxisNIST Axis = "800-53"
	AxisKSI  Axis = "ksi"
)

// Axes are every axis, in the contract's order.
var Axes = []Axis{AxisNIST, AxisKSI}

// ParseAxis reads the contract's axis parameter; empty means 800-53.
func ParseAxis(s string) (Axis, error) {
	switch Axis(s) {
	case "", AxisNIST:
		return AxisNIST, nil
	case AxisKSI:
		return AxisKSI, nil
	}
	return "", errors.New("axis must be 800-53 or ksi")
}

// AxisAvailable reports why an axis cannot be drawn over this set, or nil.
// The 800-53 axis always can; the KSI axis needs exactly one crosswalk.
func (v *View) AxisAvailable(axis Axis) error {
	switch axis {
	case AxisNIST:
		return nil
	case AxisKSI:
		if v.ksi == nil {
			return v.ksiRefusal
		}
		return nil
	}
	return errors.New("axis must be 800-53 or ksi")
}

// columnsOf are the columns an assessment is drawn in on an axis. Only a
// control the boundary's own SSP implements is on either axis: one that
// arrives through a component definition is another authority's identifier
// (sparc#1103). On the KSI axis a control is under every theme whose
// indicators the crosswalk maps to its exact id: an enhancement the crosswalk
// does not name does not inherit its base control's themes.
func (v *View) columnsOf(axis Axis, a *assessment) []string {
	if !a.nist {
		return nil
	}
	if axis == AxisKSI {
		if v.ksi == nil {
			return nil
		}
		return v.ksi.placement(a.controlID)
	}
	return []string{a.family}
}

// inColumn reports whether an assessment is drawn in col on an axis.
func (v *View) inColumn(axis Axis, a *assessment, col string) bool {
	if axis == AxisNIST {
		return a.nist && a.family == col
	}
	return slices.Contains(v.columnsOf(axis, a), col)
}

// offAxis counts the distinct controls beneath bs that an axis draws in no
// column anywhere, whatever authority issued them.
func (v *View) offAxis(axis Axis, bs []*boundary) int {
	placed, unplaced := map[string]bool{}, map[string]bool{}
	for _, b := range bs {
		as := v.assessed[b.id()]
		for i := range as {
			id := normal(as[i].controlID)
			if len(v.columnsOf(axis, &as[i])) == 0 {
				unplaced[id] = true
			} else {
				placed[id] = true
			}
		}
	}
	n := 0
	for id := range unplaced {
		if !placed[id] {
			n++
		}
	}
	return n
}
