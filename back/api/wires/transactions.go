package wires

import (
	"log"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ismelen/inkomi/back/api/internal/config"
	"github.com/ismelen/inkomi/back/api/internal/modules/manga/ui/middlewares"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/models"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/domain/ports"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/cloud"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/datasources"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/kobocodec"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/queue"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/repositories"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/sockethub"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/infra/storagequota"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/handlers"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/ui/routes"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/canceltransaction"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/forwardevents"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getdownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobodownload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/getkobolink"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/listkobofiles"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/listuploads"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/newupload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/resolvekobouser"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/retryupload"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/rotatekobolink"
	"github.com/ismelen/inkomi/back/api/internal/modules/transactions/usecases/uploaddone"
	"github.com/ismelen/inkomi/back/api/internal/platform/storage"
	"github.com/ismelen/inkomi/back/api/migrations"
)

func Transactions(d *Deps, router chi.Router) func() {
	db, err := datasources.NewSQLiteDatasource(filepath.Join(config.Env.DataDir, "transactions.db"), migrations.Transactions)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AddMissingColumns(migrations.TransactionsColumns); err != nil {
		log.Fatal(err)
	}

	eventQueue, err := queue.NewNatsQueue(d.NC)
	if err != nil {
		log.Fatal(err)
	}

	cloudStorage, quota := transactionsStorage(d, db)

	sourceRepo := repositories.NewSQLiteSourceRepository(db.DB)
	configRepo := repositories.NewSQLiteConfigRepository(db.DB)
	hub := sockethub.NewSocketHub()

	getDownloadUC := getdownload.NewGetDownloadUC(sourceRepo, cloudStorage, time.Now)
	uploadsHandler := handlers.NewUploadsHandler(
		newupload.NewNewUploadRequestUC(db, sourceRepo, configRepo, cloudStorage, quota, models.StorageEstimateOptions{
			EpubRatio:       config.Env.StorageEpubRatio,
			LibraryEstimate: config.Env.LibraryEstimate,
			Concurrency:     d.MangaConcurrency,
			MaxJoinBlock:    config.Env.JoinMaxBlockSize,
		}),
		uploaddone.NewUploadDoneUC(sourceRepo, cloudStorage, eventQueue),
		listuploads.NewListUploadsUC(sourceRepo),
		getDownloadUC,
		retryupload.NewRetryUploadUC(sourceRepo, cloudStorage),
		canceltransaction.NewCancelTransactionUC(
			db, sourceRepo, repositories.NewSQLiteStorageReservationRepository(db.DB),
			d.Cancels, fileCleaner(d), d.JoinStore, hub,
		),
	)

	koboHandler := newKoboHandler(db, sourceRepo, getDownloadUC)

	if err := forwardevents.NewForwardEventsUC(hub, eventQueue, sourceRepo, quota).Execute(); err != nil {
		log.Fatal(err)
	}

	router.Group(func(r chi.Router) {
		r.Use(d.AuthMiddleware)
		routes.SetupWsRoutes(r, handlers.NewWSHandler(hub))
		r.Group(func(r chi.Router) {
			r.Use(TimeoutMiddleware)
			routes.SetupUploadRoutes(r, uploadsHandler, koboHandler)
		})
	})

	// public: the Kobo browser opens it without signing in
	koboLimiter := middlewares.NewIPRateLimiter(koboRatePerMinute, koboBurst, config.Env.PreviewTrustProxy)
	koboLimiter.Start(d.Ctx, time.Minute)
	routes.SetupKoboRoutes(router, koboHandler, koboLimiter.Middleware, TimeoutMiddleware)

	return func() {
		CloseLogged("event queue", eventQueue.Close)()
		CloseLogged("transactions.db", db.Close)()
	}
}

const (
	koboRatePerMinute = 30
	koboBurst         = 10
)

func newKoboHandler(db *datasources.SQLiteDatasource, sourceRepo ports.ISourceRepository, getDownloadUC *getdownload.GetDownloadUC) *handlers.KoboHandler {
	codec, err := kobocodec.NewAESKoboCodec(config.Env.TokenEncryptionKey)
	if err != nil {
		log.Fatal(err)
	}
	links := repositories.NewSQLiteKoboLinkRepository(db.DB)
	resolveUser := resolvekobouser.NewResolveKoboUserUC(links, codec)

	return handlers.NewKoboHandler(
		getkobolink.NewGetKoboLinkUC(links, codec),
		rotatekobolink.NewRotateKoboLinkUC(links, codec),
		listkobofiles.NewListKoboFilesUC(resolveUser, sourceRepo, time.Now),
		getkobodownload.NewGetKoboDownloadUC(resolveUser, getDownloadUC, sourceRepo),
		config.Env.PublicURL,
		time.Now,
	)
}

// transactionsStorage returns the signed urls and the space quota of the storage in use: urls of
// /files with a disk quota for the local storage, presigned urls without quota for R2.
func transactionsStorage(d *Deps, db *datasources.SQLiteDatasource) (ports.ICloudStorage, ports.IStorageQuota) {
	if d.Local == nil {
		r2, err := cloud.NewCloudflareR2Storage(
			config.Env.R2AccountId,
			config.Env.R2AccessKeyId,
			config.Env.R2SecretAccessKey,
			config.Env.R2BucketName,
		)
		if err != nil {
			log.Fatal(err)
		}
		return r2, storagequota.NoQuota{}
	}

	quota := storagequota.NewDiskQuota(
		repositories.NewSQLiteStorageReservationRepository(db.DB),
		d.Local,
		func() (uint64, bool) { return storage.FreeBytes(d.Local.Root()) },
		int64(config.Env.DiskReserve),
		time.Now,
	)
	quota.Start(d.Ctx, 5*time.Minute)
	return cloud.NewLocalSignedStorage(d.Local, d.Signer), quota
}

// noFiles cleans nothing: R2 objects expire through the bucket's lifecycle.
type noFiles struct{}

func (noFiles) DeleteAll(string) error { return nil }

func fileCleaner(d *Deps) ports.IFileCleaner {
	if d.Local == nil {
		return noFiles{}
	}
	return d.Local
}
