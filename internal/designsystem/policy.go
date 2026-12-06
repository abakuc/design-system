package designsystem

import "github.com/abakuc/design-system/internal/pyerr"

// Families is policy.FAMILIES: the approved family of each semantic role.
var Families = map[string]string{"interface": "sans", "machine": "mono", "documentation": "text"}

// Step is policy.step, the bounded reducer of specs/typography.allium (Select) and
// specs/design-system.allium (Admit). It returns the next state and whether the
// event was accepted; a rejected event leaves the state unchanged. An unknown
// model/event pair raises ValueError('unknown policy event').
func Step(model string, state map[string]string, event string, values map[string]string) (map[string]string, bool) {
	out := make(map[string]string, len(state)+1)
	for k, v := range state {
		out[k] = v
	}
	var accepted bool
	var extra string
	switch {
	case model == "typography" && event == "Select":
		if need(values, "pinned") == "yes" {
			family, ok := Families[need(values, "role")]
			accepted = family == need(values, "family") && ok
		}
		extra = "selected"
	case model == "design-system" && event == "Admit":
		accepted = true
		for _, k := range []string{"current", "verified", "reviewed"} {
			if need(values, k) != "yes" {
				accepted = false
				break
			}
		}
		extra = "stage"
	default:
		pyerr.Raise("ValueError", "unknown policy event")
	}
	if accepted {
		if _, dup := values[extra]; dup {
			pyerr.Raisef("TypeError", "dict.update() got multiple values for keyword argument '%s'", extra)
		}
		if extra == "selected" {
			out["selected"] = "yes"
		} else {
			out["stage"] = "admitted"
		}
		for k, v := range values {
			out[k] = v
		}
	}
	return out, accepted
}

func need(values map[string]string, key string) string {
	v, ok := values[key]
	if !ok {
		pyerr.Raise("KeyError", pyerr.Repr(key))
	}
	return v
}
