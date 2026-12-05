package skin_quiz

import (
	"testing"

	"github.com/sc-pos/backend/internal/models"
)

func TestMatchBestRule(t *testing.T) {
	rules := []models.QuizRecommendationRule{
		{
			ID:           "rule-glow",
			Name:         "Glow General",
			Priority:     10,
			RequiredTags: []string{"CONCERN_DULL"},
			IsActive:     true,
			IsFallback:   true,
		},
		{
			ID:           "rule-pigment-sensitive",
			Name:         "Pigment + Sensitive",
			Priority:     50,
			RequiredTags: []string{"CONCERN_PIGMENT", "SKIN_SENSITIVE"},
			IsActive:     true,
		},
		{
			ID:           "rule-pigment-only",
			Name:         "Pigment Only",
			Priority:     5,
			RequiredTags: []string{"CONCERN_PIGMENT"},
			IsActive:     true,
		},
	}

	// Higher match count (2) beats lower priority number (5)
	got := MatchBestRule(rules, []string{"concern_pigment", "SKIN_SENSITIVE"})
	if got == nil || got.ID != "rule-pigment-sensitive" {
		t.Fatalf("expected rule-pigment-sensitive, got %+v", got)
	}

	// Single match selects matching rule
	gotSingle := MatchBestRule(rules, []string{"CONCERN_PIGMENT"})
	if gotSingle == nil || gotSingle.ID != "rule-pigment-only" {
		t.Fatalf("expected rule-pigment-only, got %+v", gotSingle)
	}

	// No match falls back to is_fallback=true
	gotFallback := MatchBestRule(rules, []string{"UNKNOWN_TAG"})
	if gotFallback == nil || gotFallback.ID != "rule-glow" {
		t.Fatalf("expected fallback rule-glow, got %+v", gotFallback)
	}

	// Cross-area guard: secondary tags on a face rule must NOT steal a body concern
	areaRules := []models.QuizRecommendationRule{
		{
			ID:           "rule-face-multi",
			Name:         "Face Multi Tag",
			Priority:     10,
			RequiredTags: []string{"CONCERN_FACIAL_GLOW", "SKIN_SENSITIVE", "PREF_RELAX"},
			IsActive:     true,
		},
		{
			ID:           "rule-body-bekam",
			Name:         "Body Bekam",
			Priority:     20,
			RequiredTags: []string{"CONCERN_BODY_WELLNESS"},
			IsActive:     true,
		},
	}
	gotBody := MatchBestRule(areaRules, []string{"CONCERN_BODY_WELLNESS", "SKIN_SENSITIVE", "PREF_RELAX"})
	if gotBody == nil || gotBody.ID != "rule-body-bekam" {
		t.Fatalf("expected rule-body-bekam without cross-area leak, got %+v", gotBody)
	}
}
