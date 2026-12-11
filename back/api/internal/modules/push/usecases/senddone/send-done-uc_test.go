package senddone_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/push/usecases/mocks"
	"github.com/ismelen/inkomi/back/api/internal/modules/push/usecases/senddone"
	"github.com/ismelen/inkomi/back/api/internal/platform/jobrun"
	"github.com/ismelen/inkomi/back/api/internal/platform/jobs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type publishedEvent struct {
	subject string
	msg     jobs.Msg
}

type fixture struct {
	queue     *mocks.MockQueue
	settings  *mocks.MockUserSettings
	notifier  *mocks.MockPushNotifier
	published []publishedEvent
	pushed    []models.PushMessage
}

func newFixture() *fixture {
	f := &fixture{}
	f.queue = &mocks.MockQueue{
		PublishFn: func(ctx context.Context, subject string, payload any) error {
			f.published = append(f.published, publishedEvent{subject, payload.(jobs.Msg)})
			return nil
		},
	}
	f.settings = &mocks.MockUserSettings{
		GetFCMTokenFn: func(ctx context.Context, userId int) (string, error) {
			return "fcm-token", nil
		},
	}
	f.notifier = &mocks.MockPushNotifier{
		SendFn: func(ctx context.Context, token string, message models.PushMessage) error {
			f.pushed = append(f.pushed, message)
			return nil
		},
	}
	return f
}

// handle runs the use case the way main wires it: through jobrun.Handle.
func (f *fixture) handle(t *testing.T, msg jobs.Msg) error {
	t.Helper()

	payload, err := json.Marshal(msg)
	require.NoError(t, err)

	uc := senddone.NewSendDoneUC(f.queue, f.settings, f.notifier)
	delivery := jobrun.Delivery{Subject: string(jobs.SubjectDone), Payload: payload}
	return jobrun.Handle(f.queue, uc.Execute)(context.Background(), delivery)
}

func job() jobs.Msg {
	return jobs.Msg{Id: "job-1", UserId: 7, Filename: "dune.epub", Title: "Dune"}
}

func TestSendDoneUC_Execute_Done_NotifiesAndPublishesSent(t *testing.T) {
	t.Parallel()

	// Arrange
	f := newFixture()

	// Act
	err := f.handle(t, job())

	// Assert
	require.NoError(t, err)
	require.Len(t, f.pushed, 1)
	assert.Equal(t, "Dune is ready", f.pushed[0].Body)
	require.Len(t, f.published, 1)
	assert.Equal(t, string(jobs.SubjectSent), f.published[0].subject)
	assert.Equal(t, job(), f.published[0].msg)
}

func TestSendDoneUC_Execute_PushFailures_StillPublishesSent(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		setup func(f *fixture)
	}{
		{"No fcm token", func(f *fixture) {
			f.settings.GetFCMTokenFn = func(ctx context.Context, userId int) (string, error) {
				return "", models.ErrFCMTokenNotFound
			}
		}},
		{"Auth service down", func(f *fixture) {
			f.settings.GetFCMTokenFn = func(ctx context.Context, userId int) (string, error) {
				return "", errors.New("connection refused")
			}
		}},
		{"Push fails", func(f *fixture) {
			f.notifier.SendFn = func(ctx context.Context, token string, message models.PushMessage) error {
				return errors.New("unregistered token")
			}
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			f := newFixture()
			tc.setup(f)

			// Act
			err := f.handle(t, job())

			// Assert
			require.NoError(t, err)
			require.Len(t, f.published, 1)
			assert.Equal(t, string(jobs.SubjectSent), f.published[0].subject)
		})
	}
}

func TestSendDoneUC_Execute_PublishFails_ReturnsError(t *testing.T) {
	t.Parallel()

	// Arrange
	f := newFixture()
	f.queue.PublishFn = func(ctx context.Context, subject string, payload any) error {
		return errors.New("nats down")
	}

	// Act
	err := f.handle(t, job())

	// Assert
	assert.Error(t, err)
}
