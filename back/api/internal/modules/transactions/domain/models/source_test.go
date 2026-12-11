package models_test

import (
	"testing"
	"time"

	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/stretchr/testify/assert"
)

func TestSource_IsExpired_Now_Result(t *testing.T) {
	t.Parallel()

	completedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		source  models.Source
		now     time.Time
		expired bool
	}{
		{"Inside ttl", models.Source{Status: models.SourceStatusSent, CompletedAt: &completedAt}, completedAt.Add(23 * time.Hour), false},
		{"At ttl", models.Source{Status: models.SourceStatusSent, CompletedAt: &completedAt}, completedAt.Add(models.ResultTTL), true},
		{"Running", models.Source{Status: models.SourceStatusProcessing}, completedAt.Add(48 * time.Hour), false},
		{"Finished without completedAt", models.Source{Status: models.SourceStatusDone}, completedAt.Add(48 * time.Hour), false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act & Assert
			assert.Equal(t, tc.expired, tc.source.IsExpired(tc.now))
		})
	}
}
