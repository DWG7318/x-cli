package ownership

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryPreparesCompletesAndRejectsDuplicateOwnershipRef(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	registry := NewRegistry(path)
	if err := registry.Prepare("case-001", strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if err := registry.Prepare("case-001", strings.Repeat("a", 64)); err == nil {
		t.Fatal("duplicate ownership_ref must fail")
	}
	if err := registry.Complete("case-001", strings.Repeat("b", 64), 12); err != nil {
		t.Fatal(err)
	}
	got, err := registry.Find("case-001")
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "completed" || got.OutputBytes != 12 || got.OutputSHA256 != strings.Repeat("b", 64) {
		t.Fatalf("record = %#v", got)
	}
}

func TestRegistryContainsOnlyHashesAndSafeOwnershipMetadata(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	registry := NewRegistry(path)
	if err := registry.Prepare("safe-ref", strings.Repeat("c", 64)); err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"private prompt", "private answer", "account@example.com"} {
		if strings.Contains(string(bytes), forbidden) {
			t.Fatalf("registry contains private text %q", forbidden)
		}
	}
	for _, required := range []string{"ownership_ref", "state", "prompt_sha256"} {
		if !strings.Contains(string(bytes), required) {
			t.Fatalf("registry missing %q: %s", required, bytes)
		}
	}
}

func TestRegistryRejectsUnsafeOwnershipRef(t *testing.T) {
	registry := NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	for _, ref := range []string{"", "../escape", "has space", strings.Repeat("a", 129)} {
		if err := registry.Prepare(ref, strings.Repeat("d", 64)); err == nil {
			t.Fatalf("ownership_ref %q accepted", ref)
		}
	}
}
