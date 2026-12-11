package models

import (
	"fmt"

	"github.com/ismelen/inkomi/back/api/internal/platform/jobs"
)

const PushTypeSent = "sent"

type PushMessage struct {
	Title string
	Body  string
	Data  map[string]string
}

func NewSentMessage(msg jobs.Msg) PushMessage {
	name := msg.Title
	if name == "" {
		name = msg.Filename
	}

	data := map[string]string{
		"type":     PushTypeSent,
		"id":       msg.Id,
		"filename": msg.Filename,
	}
	if msg.Result != nil {
		data["parentId"] = msg.Result.ParentId
	}

	return PushMessage{Title: "Book ready", Body: fmt.Sprintf("%s is ready", name), Data: data}
}
