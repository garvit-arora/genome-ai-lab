package researchintake

import "testing"

func TestAutomaticProjectIDsAreStableAndScoped(t *testing.T) {
	a := automaticID("tenant-a", 1)
	if !uuidPattern.MatchString(a) {
		t.Fatalf("invalid automatic UUID: %q", a)
	}
	if a != automaticID("tenant-a", 1) {
		t.Fatal("automatic project ID changed on replay")
	}
	if a == automaticID("tenant-a", 2) || a == automaticID("tenant-b", 1) {
		t.Fatal("automatic project IDs collided across ordinal or tenant")
	}
}
