package d2audit

import "fmt"

func validateFields(fields []string) error {
	seen := map[string]bool{}
	for _, f := range fields {
		switch f {
		case "current.diagCodes", "current.admitDate", "current.dischargeDate", "current.age", "details":
		default:
			return fmt.Errorf("unsupported evidence field %q", f)
		}
		if seen[f] {
			return fmt.Errorf("duplicate evidence field %q", f)
		}
		seen[f] = true
	}
	return nil
}

// Row coordinates are zero-based in the immutable input snapshot. A legacy
// business ID is accepted only when it maps to exactly one row.
func resolveEvidence(raw any, details []Detail) ([]string, []int, error) {
	positions := map[string][]int{}
	for i, d := range details {
		positions[d.ID] = append(positions[d.ID], i)
	}
	ids := []string{}
	rows := []int{}
	seen := map[int]bool{}
	add := func(v any) error {
		var ix int
		switch x := v.(type) {
		case int:
			ix = x
		case string:
			matches := positions[x]
			if len(matches) != 1 || x == "" {
				return fmt.Errorf("ambiguous legacy evidence ID")
			}
			ix = matches[0]
		default:
			return fmt.Errorf("invalid evidence locator type")
		}
		if ix < 0 || ix >= len(details) {
			return fmt.Errorf("evidence row out of range")
		}
		if !seen[ix] {
			seen[ix] = true
			rows = append(rows, ix)
			ids = append(ids, details[ix].ID)
		}
		return nil
	}
	switch l := raw.(type) {
	case []any:
		for _, v := range l {
			if err := add(v); err != nil {
				return nil, nil, err
			}
		}
	case []int:
		for _, v := range l {
			if err := add(v); err != nil {
				return nil, nil, err
			}
		}
	case []string:
		for _, v := range l {
			if err := add(v); err != nil {
				return nil, nil, err
			}
		}
	default:
		return nil, nil, fmt.Errorf("invalid evidence list")
	}
	return ids, rows, nil
}
