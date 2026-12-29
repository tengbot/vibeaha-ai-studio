// Package vibeaha provides lightweight aspect-ratio presets, motion effect
// descriptors, and prompt validation helpers for short-form AI video clips.
//
// Companion guide for https://vibeaha.com/ — creative AI video maker and
// viral video effects generator.
package vibeaha

import (
	"errors"
	"strings"
)

// Preset describes a short-form social video effect preset configuration.
type Preset struct {
	ID          string
	Name        string
	AspectRatio string
	DurationSec int
	Category    string
	PromptHint  string
}

// DefaultPresets returns curated short-form AI video effect presets.
func DefaultPresets() []Preset {
	return []Preset{
		{
			ID:          "portrait-motion",
			Name:        "Portrait Motion",
			AspectRatio: "9:16",
			DurationSec: 8,
			Category:    "photo-to-video",
			PromptHint:  "Gentle head turn, natural blink, soft handheld camera push-in, warm daylight.",
		},
		{
			ID:          "dynamic-dance",
			Name:        "Dynamic Dance Loop",
			AspectRatio: "9:16",
			DurationSec: 8,
			Category:    "viral-effects",
			PromptHint:  "Full-body upbeat dance motion, steady framing, crisp studio lighting.",
		},
		{
			ID:          "cinematic-zoom",
			Name:        "Cinematic Zoom",
			AspectRatio: "16:9",
			DurationSec: 8,
			Category:    "camera-motion",
			PromptHint:  "Slow dolly zoom toward subject, subtle parallax depth, filmic contrast.",
		},
		{
			ID:          "product-spin",
			Name:        "Product Showcase",
			AspectRatio: "1:1",
			DurationSec: 6,
			Category:    "commercial",
			PromptHint:  "Smooth 180-degree orbital pan around product on clean matte pedestal.",
		},
	}
}

// FindPreset looks up a preset by its ID (case-insensitive).
func FindPreset(id string) (Preset, bool) {
	target := strings.ToLower(strings.TrimSpace(id))
	for _, p := range DefaultPresets() {
		if p.ID == target {
			return p, true
		}
	}
	return Preset{}, false
}

// ValidatePrompt checks that a video prompt is concise, non-empty, and within
// recommended character bounds for short-form clip generation.
func ValidatePrompt(prompt string) error {
	trimmed := strings.TrimSpace(prompt)
	if len(trimmed) < 8 {
		return errors.New("prompt must be at least 8 characters")
	}
	if len(trimmed) > 500 {
		return errors.New("prompt must be 500 characters or fewer")
	}
	return nil
}

// ValidateAspectRatio verifies that an aspect ratio string is supported.
func ValidateAspectRatio(ratio string) bool {
	switch strings.TrimSpace(ratio) {
	case "9:16", "16:9", "1:1", "4:5":
		return true
	default:
		return false
	}
}
