package iis

import "testing"

// TestProviderInternalValidate runs the SDK's own schema checks over every
// resource and data source. It catches the mistakes that are otherwise only
// visible once Terraform loads the provider - a Required attribute carrying a
// Default, a nested block whose Elem is malformed, a reserved field name -
// none of which the compiler can see.
func TestProviderInternalValidate(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("provider schema is invalid: %s", err)
	}
}
