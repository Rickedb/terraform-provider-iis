package iis

import (
	"regexp"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func validateAllowedValues(allowedValues []string) schema.SchemaValidateDiagFunc {
	return func(val interface{}, path cty.Path) diag.Diagnostics {
		v := val.(string)
		for _, allowed := range allowedValues {
			if v == allowed {
				return nil
			}
		}

		return diag.Errorf("%q must be one of %v, got: %q", path, allowedValues, v)
	}
}

func greaterOrEqualThan(minValue int) schema.SchemaValidateDiagFunc {
	return func(val interface{}, path cty.Path) diag.Diagnostics {
		v := val.(int)
		if v >= minValue {
			return nil
		}

		return diag.Errorf("%q must be greater than %v", path, v)
	}
}

func isInBetweenValues(minValue int, maxValue int) schema.SchemaValidateDiagFunc {
	return func(val interface{}, path cty.Path) diag.Diagnostics {
		v := val.(int)
		if v >= minValue && v <= maxValue {
			return nil
		}

		return diag.Errorf("%q must be between %v and %v", path, minValue, maxValue)
	}
}

func isValid(regex *regexp.Regexp) schema.SchemaValidateDiagFunc {
	return func(val interface{}, path cty.Path) diag.Diagnostics {
		v := val.(string)
		if regex.MatchString(v) {
			return nil
		}

		return diag.Errorf("%q is not valid", path)
	}
}

func isValidPath(onlyBackslashOnly bool) schema.SchemaValidateDiagFunc {
	pattern := `^[a-zA-Z]:[\\|^/](?:[^/:*?"<>|\\]+[\\|/]?)*$`
	if onlyBackslashOnly {
		pattern = `^[a-zA-Z]:[\\](?:[^/:*?"<>|\\]+[\\]?)*$`
	}

	return isValid(regexp.MustCompile(pattern))
}

// computedSchema turns a resource schema into the read-only equivalent a data
// source needs: everything computed, nothing required, no defaults, and no
// validation to run against values that come from the host rather than from a
// configuration.
//
// Deriving the data source's schema from the resource's keeps the two from
// drifting apart, which is worth doing because a read that sets an attribute
// the schema forgot fails outright. Each schema is copied on the way down
// rather than edited in place: the nested block schemas are package-level
// values the resource itself is using.
func computedSchema(source map[string]*schema.Schema) map[string]*schema.Schema {
	computed := make(map[string]*schema.Schema, len(source))
	for key, attribute := range source {
		copied := *attribute
		copied.Computed = true
		copied.Required = false
		copied.Optional = false
		copied.ForceNew = false
		copied.Default = nil
		copied.DefaultFunc = nil
		copied.ValidateDiagFunc = nil
		copied.ValidateFunc = nil
		copied.MinItems = 0
		copied.MaxItems = 0

		switch elem := attribute.Elem.(type) {
		case *schema.Resource:
			copied.Elem = &schema.Resource{Schema: computedSchema(elem.Schema)}
		case *schema.Schema:
			elemCopy := *elem
			elemCopy.ValidateDiagFunc = nil
			elemCopy.ValidateFunc = nil
			copied.Elem = &elemCopy
		}

		computed[key] = &copied
	}

	return computed
}
