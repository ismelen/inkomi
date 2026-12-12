package models

// UploadItem is one source of an upload request. Id and Url are filled when it is saved.
type UploadItem struct {
	Title            string
	Author           string
	Type             SourceType
	Size             *int64
	Filename         string
	ConfigKey        *string
	ReadingDirection ReadingDirection
	Kepubify         bool
	Url              string
	Id               string
}
