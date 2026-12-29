package vibeaha

import "testing"

func TestFindPreset(t *testing.T) {
	p, ok := FindPreset("portrait-motion")
	if !ok {
		t.Fatal("expected portrait-motion preset to exist")
	}
	if p.AspectRatio != "9:16" {
		t.Fatalf("expected 9:16, got %s", p.AspectRatio)
	}
	if _, ok := FindPreset("nonexistent"); ok {
		t.Fatal("expected nonexistent preset to return false")
	}
}

func TestValidatePrompt(t *testing.T) {
	if err := ValidatePrompt("short"); err == nil {
		t.Fatal("expected error for short prompt")
	}
	if err := ValidatePrompt("Smooth camera push-in with warm golden-hour rim light."); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateAspectRatio(t *testing.T) {
	for _, r := range []string{"9:16", "16:9", "1:1", "4:5"} {
		if !ValidateAspectRatio(r) {
			t.Fatalf("expected %s to be valid", r)
		}
	}
	if ValidateAspectRatio("21:7") {
		t.Fatal("expected 21:7 to be invalid")
	}
}
