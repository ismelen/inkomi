package models_test

import (
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/platform/jobs"
	"github.com/stretchr/testify/assert"
)

func TestNewSentMessage_Msg_Body(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		msg  jobs.Msg
		body string
	}{
		{"Title", jobs.Msg{Title: "Dune", Filename: "dune.epub"}, "Dune is ready"},
		{"Filename fallback", jobs.Msg{Filename: "dune.epub"}, "dune.epub is ready"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			message := models.NewSentMessage(tc.msg)

			// Assert
			assert.Equal(t, tc.body, message.Body)
			assert.Equal(t, models.PushTypeSent, message.Data["type"])
		})
	}
}

func TestNewSentMessage_Result_IncludesParentId(t *testing.T) {
	t.Parallel()

	// Act
	message := models.NewSentMessage(jobs.Msg{Id: "r1", Result: &jobs.Result{ParentId: "p1"}})

	// Assert
	assert.Equal(t, "r1", message.Data["id"])
	assert.Equal(t, "p1", message.Data["parentId"])
}
