package provider

import (
	"testing"

	"glitter.internal.tarwelaan.nl/biodiscus/terraform-omada-provider/internal/omada"
)

func TestRateLimitProfileWithoutLimitsLeavesBothDisabled(t *testing.T) {
	model := modelFromRateLimit(omada.RateLimitProfile{ID: "r1", Name: "Default"})

	profile := rateLimitFromModel(model)

	if profile.DownLimitEnabled || profile.UpLimitEnabled {
		t.Errorf("profile = %+v, want both limits disabled", profile)
	}
}

func TestRateLimitProfileSurvivesAModelRoundTrip(t *testing.T) {
	original := omada.RateLimitProfile{Name: "guests", DownLimitEnabled: true, DownLimit: 20480, UpLimitEnabled: true, UpLimit: 1024}

	result := rateLimitFromModel(modelFromRateLimit(original))

	if result != original {
		t.Errorf("result = %+v, want %+v", result, original)
	}
}
