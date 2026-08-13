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

// blockString, blockBool and blockInt read one attribute out of a nested block,
// falling back to the block schema's own default when the configuration left
// the whole block out (firstBlock then handed back nil).
//
// Every such default mirrors what IIS itself defaults the setting to, so a
// block nobody declared is written back with the values the server already has.
func blockString(block map[string]interface{}, blockSchema map[string]*schema.Schema, key string) string {
	if value, ok := block[key].(string); ok {
		return value
	}

	value, _ := blockSchema[key].Default.(string)
	return value
}

func blockBool(block map[string]interface{}, blockSchema map[string]*schema.Schema, key string) bool {
	if value, ok := block[key].(bool); ok {
		return value
	}

	value, _ := blockSchema[key].Default.(bool)
	return value
}

func blockInt(block map[string]interface{}, blockSchema map[string]*schema.Schema, key string) int {
	if value, ok := block[key].(int); ok {
		return value
	}

	value, _ := blockSchema[key].Default.(int)
	return value
}

// blockStrings reads a collection-valued attribute out of a nested block,
// whether the schema declared it as a list or as a set.
func blockStrings(block map[string]interface{}, key string) []string {
	var list []interface{}
	switch typed := block[key].(type) {
	case *schema.Set:
		list = typed.List()
	case []interface{}:
		list = typed
	}

	values := make([]string, 0, len(list))
	for _, entry := range list {
		if value, ok := entry.(string); ok {
			values = append(values, value)
		}
	}

	return values
}
