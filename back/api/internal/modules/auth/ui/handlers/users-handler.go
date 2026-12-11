package handlers

import (
	"net/http"

	"github.com/ismelen/inkomi/back/api/internal/modules/auth/ui/dtos"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/ui/requtil"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/getprofile"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/updatefcmtoken"
)

type UsersHandler struct {
	getProfileUC     *getprofile.GetProfileUC
	updateFCMTokenUC *updatefcmtoken.UpdateFCMTokenUC
}

func NewUsersHandler(
	getProfileUC *getprofile.GetProfileUC,
	updateFCMTokenUC *updatefcmtoken.UpdateFCMTokenUC,
) *UsersHandler {
	return &UsersHandler{
		getProfileUC:     getProfileUC,
		updateFCMTokenUC: updateFCMTokenUC,
	}
}

// HandleGetProfile serves GET /users/me.
func (u *UsersHandler) HandleGetProfile(r *http.Request) (*dtos.ProfileResponse, error) {
	id, err := userId(r)
	if err != nil {
		return nil, err
	}

	profile, err := u.getProfileUC.Execute(r.Context(), id)
	if err != nil {
		return nil, apiError(err)
	}
	return dtos.NewProfileResponse(profile), nil
}

// HandleUpdateFCMToken serves PUT /users/me/fcm-token; an empty token removes it.
func (u *UsersHandler) HandleUpdateFCMToken(r *http.Request) (*struct{}, error) {
	id, err := userId(r)
	if err != nil {
		return nil, err
	}
	req, err := requtil.DecodeJSON[dtos.FCMTokenRequest](r)
	if err != nil {
		return nil, err
	}
	return nil, apiError(u.updateFCMTokenUC.Execute(r.Context(), id, req.Token))
}
