package dtos

import "github.com/ismelen/inkomi/back/api/internal/modules/auth/domain/models"

type ProfileResponse struct {
	Id            int                   `json:"id"`
	Email         string                `json:"email,omitempty"`
	EmailVerified bool                  `json:"emailVerified"`
	HasPassword   bool                  `json:"hasPassword"`
	Providers     []models.Provider     `json:"providers"`
	Dropbox       LegacyDropboxResponse `json:"dropbox"`
}

// LegacyDropboxResponse keeps mobile versions <= 2.4.x working: they read
// profile.dropbox.linked and profile.dropbox.folder without a null check.
// It is always unlinked.
//
// Deprecated: remove once no client older than 2.5.0 is in use.
type LegacyDropboxResponse struct {
	Linked bool   `json:"linked"`
	Folder string `json:"folder"`
}

func NewProfileResponse(profile *models.Profile) *ProfileResponse {
	providers := profile.Providers
	if providers == nil {
		providers = []models.Provider{}
	}
	return &ProfileResponse{
		Id:            profile.User.Id,
		Email:         profile.User.Email,
		EmailVerified: profile.User.EmailVerified,
		HasPassword:   profile.User.HasPassword(),
		Providers:     providers,
	}
}
