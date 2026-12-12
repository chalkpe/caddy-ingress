package storage

import (
	"fmt"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

func TestLeaseNameIsValidObjectName(t *testing.T) {
	keys := []string{
		"issue_cert_day.chalk.tokyo",
		"ari_uyDKRwv-1-Wc-Y8JKqOMN0WxvNg.BnHd4cS20uSigF6ITnLMf805",
		"ari_-LeadingDash_.Trailing-",
		"__",
		"",
		strings.Repeat("Ab_", 200),
	}
	for _, key := range keys {
		name := leaseName(key)
		if errs := validation.IsDNS1123Subdomain(name); len(errs) > 0 {
			t.Errorf("leaseName(%q) = %q is not a valid object name: %v", key, name, errs)
		}
		if !strings.HasPrefix(name, leasePrefix) {
			t.Errorf("leaseName(%q) = %q does not start with %q", key, name, leasePrefix)
		}
	}
}

func TestLeaseNameIsStableAndCaseSensitive(t *testing.T) {
	key := "ari_uyDKRwv-1-Wc-Y8JKqOMN0WxvNg.BnHd4cS20uSigF6ITnLMf805"
	if leaseName(key) != leaseName(key) {
		t.Fatalf("leaseName(%q) is not stable", key)
	}
	if leaseName("ari_AbC") == leaseName("ari_aBc") {
		t.Errorf("keys differing only in case share lease %q", leaseName("ari_AbC"))
	}
}

func TestIsLockContention(t *testing.T) {
	leases := schema.GroupResource{Group: "coordination.k8s.io", Resource: "leases"}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"held by another holder", fmt.Errorf("%w: held by x", errLockHeld), true},
		{"concurrent update", fmt.Errorf("failed to update lock: %w", errors.NewConflict(leases, "l", fmt.Errorf("modified"))), true},
		{"concurrent create", errors.NewAlreadyExists(leases, "l"), true},
		{"invalid name", errors.NewInvalid(schema.GroupKind{Group: "coordination.k8s.io", Kind: "Lease"}, "Bad", field.ErrorList{field.Invalid(field.NewPath("metadata", "name"), "Bad", "lowercase")}), false},
		{"forbidden", errors.NewForbidden(leases, "l", fmt.Errorf("denied")), false},
	}
	for _, tt := range tests {
		if got := isLockContention(tt.err); got != tt.want {
			t.Errorf("%s: isLockContention() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
