package runtime

import "github.com/teaql/teaql-golang/core"

// Model-owned storage types are checked after custom Fix, before the generated
// graph can allocate IDs or enter a provider. This does not enforce business
// ranges or positive-identity policies. Modeled Integer has a signed 32-bit
// domain even though its native value carrier is shared with Long.
func (c *UserContext) checkIntegralValues(input *CheckAndFixInput, references *deferredReferenceState) []CheckResult {
	entity := c.Entity(input.Entity)
	if entity == nil {
		return nil
	}
	var results []CheckResult
	for _, property := range entity.Properties {
		if property.DataType != core.TypeI64 && property.DataType != core.TypeU64 {
			continue
		}
		field, err := core.CanonicalLedgerField(entity, property.Name)
		if err != nil {
			results = append(results, CheckResult{RuleID: "invalid_type", EntityType: input.Entity,
				CanonicalLocation: Location(), Message: err.Error()})
			continue
		}
		value, exists := input.Values[field]
		if !exists || value.IsNull() {
			continue
		}
		var valid bool
		message := "Expected an exact signed 64-bit integer"
		checkIntegral := func() {
			if property.DataType == core.TypeU64 {
				_, valid = value.TryU64()
				if !valid {
					valid = references.allows(field, value)
				}
				message = "Expected an exact unsigned 64-bit integer"
				return
			}
			_, valid = value.TryI64()
			if property.IsInt32 {
				_, valid = value.TryI32()
				message = "Expected an exact signed 32-bit integer"
			}
		}
		checkIntegral()
		if !valid {
			results = append(results, CheckResult{RuleID: "invalid_type", EntityType: input.Entity,
				CanonicalLocation: Location().Property(field), Message: message})
		}
	}
	return results
}
