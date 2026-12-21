// Package triagelevel holds the vocabulary of the triage engineer's size,
// risk and areas values and their ranking. It is shared by the close-out
// parser, the config loader and the triage gate; leaf, stdlib only.
package triagelevel

// Sizes and Risks are ordered from smallest to largest.
var (
	Sizes = []string{"S", "M", "L", "XL"}
	Risks = []string{"low", "medium", "high"}
	// Areas is the fixed vocabulary of the areas list.
	Areas = []string{"security", "privacy", "credentials", "data-loss", "protected-paths"}
)

// MaxAreas bounds the areas of one role file.
const MaxAreas = 10

func rank(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	return -1
}

// SizeRank returns the rank of a size, -1 when it is not one.
func SizeRank(v string) int { return rank(Sizes, v) }

// RiskRank returns the rank of a risk, -1 when it is not one.
func RiskRank(v string) int { return rank(Risks, v) }

// ValidArea reports whether v is in the areas vocabulary.
func ValidArea(v string) bool { return rank(Areas, v) >= 0 }

// Gate reasons of a triage.needs_human escalation, as recorded in the gate
// event's reason field.
const (
	ReasonSize       = "size"
	ReasonRisk       = "risk"
	ReasonArea       = "area"
	ReasonNoSizeRisk = "no-size-risk"
)

// IsEscalation reports whether a gate event reason is a needs_human escalation.
func IsEscalation(reason string) bool {
	switch reason {
	case ReasonSize, ReasonRisk, ReasonArea, ReasonNoSizeRisk:
		return true
	}
	return false
}
