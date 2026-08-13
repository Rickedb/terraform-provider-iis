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

func validateAllowedIntValues(allowedValues []int) schema.SchemaValidateDiagFunc {
	return func(val interface{}, path cty.Path) diag.Diagnostics {
		v := val.(int)
		for _, allowed := range allowedValues {
			if v == allowed {
				return nil
			}
		}

		return diag.Errorf("%q must be one of %v, got: %d", path, allowedValues, v)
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

// blockChange reports the desired blocks under the given key and whether the
// configuration used to declare any. On create the prior value is empty, so a
// block nobody mentions is neither written nor reset.
func blockChange(d *schema.ResourceData, key string) (desired []interface{}, hadPrevious bool) {
	previous, current := d.GetChange(key)

	switch typed := current.(type) {
	case *schema.Set:
		desired = typed.List()
	case []interface{}:
		desired = typed
	}

	switch typed := previous.(type) {
	case *schema.Set:
		hadPrevious = typed.Len() > 0
	case []interface{}:
		hadPrevious = len(typed) > 0
	}

	return desired, hadPrevious
}

// isManaged reports whether the configuration already carries the block under
// the given key, in which case state has to keep tracking it.
func isManaged(d *schema.ResourceData, key string) bool {
	switch typed := d.Get(key).(type) {
	case *schema.Set:
		return typed.Len() > 0
	case []interface{}:
		return len(typed) > 0
	}
	return false
}

// firstBlock unwraps a MaxItems-1 nested block, returning nil when it is absent.
func firstBlock(value interface{}) map[string]interface{} {
	list, ok := value.([]interface{})
	if !ok || len(list) == 0 || list[0] == nil {
		return nil
	}

	block, _ := list[0].(map[string]interface{})
	return block
}
