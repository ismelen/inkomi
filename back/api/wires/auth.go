package wires

import (
	"log"
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"github.com/ismelen/inkomi/back/api/internal/config"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/infra/datasources"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/infra/google"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/infra/repositories"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/infra/security"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/ui/handlers"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/ui/routes"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/getfcmtoken"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/getprofile"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/googlelogin"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/login"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/logout"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/refreshsession"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/register"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/socialsignin"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/startsession"
	"github.com/ismelen/inkomi/back/api/internal/modules/auth/usecases/updatefcmtoken"
	"github.com/ismelen/inkomi/back/api/migrations"
)

// AuthAPI are the auth use cases other modules call in-process.
type AuthAPI struct {
	getFCMToken *getfcmtoken.GetFCMTokenUC
}

func Auth(d *Deps, r chi.Router) (func(), *AuthAPI) {
	db, err := datasources.NewSQLiteDatasource(filepath.Join(config.Env.DataDir, "users.db"), migrations.Users)
	if err != nil {
		log.Fatal(err)
	}

	issuer, err := security.NewJWTTokenIssuer(config.Env.TokenIssuer, config.Env.JwtPrivateKey, config.Env.AccessTokenTTL)
	if err != nil {
		log.Fatal(err)
	}
	hasher := security.NewArgon2PasswordHasher()

	externalClient := &http.Client{Timeout: config.Env.ExternalTimeout}
	googleVerifier, err := google.NewIdTokenGoogleVerifier(d.Ctx, externalClient, config.Env.GoogleClientIds)
	if err != nil {
		log.Fatal(err)
	}

	users := repositories.NewSQLiteUserRepository(db.DB)
	identities := repositories.NewSQLiteIdentityRepository(db.DB)
	sessions := repositories.NewSQLiteSessionRepository(db.DB)

	startSessionUC := startsession.NewStartSessionUC(sessions, issuer, config.Env.RefreshTokenTTL)
	socialSignInUC := socialsignin.NewSocialSignInUC(db, users, identities)
	authHandler := handlers.NewAuthHandler(
		register.NewRegisterUC(users, hasher, startSessionUC),
		login.NewLoginUC(users, hasher, startSessionUC),
		googlelogin.NewGoogleLoginUC(googleVerifier, socialSignInUC, startSessionUC),
		refreshsession.NewRefreshSessionUC(sessions, users, issuer, config.Env.RefreshTokenTTL),
		logout.NewLogoutUC(sessions, issuer),
	)
	usersHandler := handlers.NewUsersHandler(
		getprofile.NewGetProfileUC(users, identities),
		updatefcmtoken.NewUpdateFCMTokenUC(users),
	)

	routes.SetupAuthRoutes(r, authHandler)
	routes.SetupUserRoutes(r, usersHandler, d.AuthMiddleware)

	api := &AuthAPI{getFCMToken: getfcmtoken.NewGetFCMTokenUC(users)}
	return CloseLogged("users.db", db.Close), api
}
