package senddone

import (
	"context"
	"errors"
	"log"

	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/push/domain/ports"
	"github.com/ismelen/inkomi/back/api/internal/platform/jobrun"
	"github.com/ismelen/inkomi/back/api/internal/platform/jobs"
	"github.com/ismelen/inkomi/back/api/internal/platform/queue"
)

type SendDoneUC struct {
	queue        queue.IQueue
	userSettings ports.IUserSettings
	notifier     ports.IPushNotifier
}

func NewSendDoneUC(queue queue.IQueue, userSettings ports.IUserSettings, notifier ports.IPushNotifier) *SendDoneUC {
	return &SendDoneUC{queue: queue, userSettings: userSettings, notifier: notifier}
}

// Execute notifies the user that the result of a job is ready to download and publishes the
// job as sent.
func (s *SendDoneUC) Execute(ctx context.Context, msg jobs.Msg, _ jobrun.Delivery) error {
	s.notify(ctx, msg)

	return s.queue.Publish(ctx, string(jobs.SubjectSent), msg)
}

// notify is best effort: a missing device or a failed push must not block the job.
func (s *SendDoneUC) notify(ctx context.Context, msg jobs.Msg) {
	token, err := s.userSettings.GetFCMToken(ctx, msg.UserId)
	if errors.Is(err, models.ErrFCMTokenNotFound) {
		return
	}
	if err != nil {
		log.Printf("send-done %s: get fcm token: %v", msg.Id, err)
		return
	}

	if err := s.notifier.Send(ctx, token, models.NewSentMessage(msg)); err != nil {
		log.Printf("send-done %s: push: %v", msg.Id, err)
	}
}
