package wires

import (
	"context"
	"crypto/sha256"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ismelen/inkomi/back/api/internal/config"
	"github.com/ismelen/inkomi/back/api/internal/platform/cloud"
	"github.com/ismelen/inkomi/back/api/internal/platform/storage"
	"github.com/ismelen/inkomi/back/api/samples"
)

// Storage picks where the files live: the server's disk (served on /files with signed urls,
// swept after FILES_RETENTION) or R2, whose job objects expire through a lifecycle rule.
func Storage(d *Deps, router chi.Router) {
	if config.Env.Storage == config.StorageR2 {
		r2, err := cloud.NewCloudflareR2Storage(
			d.Ctx,
			config.Env.R2AccountId,
			config.Env.R2AccessKeyId,
			config.Env.R2SecretAccessKey,
			config.Env.R2BucketName,
		)
		if err != nil {
			log.Fatal(err)
		}
		// the api enforces the 24h itself; R2 counts whole days, so 1 day is the closest rule
		if err := r2.EnsureLifecycle(d.Ctx, 1); err != nil {
			log.Printf("storage: r2 lifecycle not applied, set it on the bucket by hand: %v", err)
		}
		if id := config.Env.PreviewSamplesId; id != "" && strings.ContainsAny(id[:1], strings.Join(cloud.ExpiringPrefixes, "")) {
			log.Printf("storage: PREVIEW_SAMPLES_ID %q starts like a job id, the lifecycle rule will delete the samples", config.Env.PreviewSamplesId)
		}
		d.Cloud = r2
		log.Printf("storage: r2 bucket %s, job objects expire after 1 day", config.Env.R2BucketName)
		return
	}

	if config.Env.PublicURL == "" {
		log.Fatal("PUBLIC_URL is required with STORAGE=local: the signed upload urls point to it")
	}
	local, err := storage.NewLocalStorage(
		filepath.Join(config.Env.DataDir, "files"),
		filepath.Join(config.Env.DataDir, "tmp"),
	)
	if err != nil {
		log.Fatal(err)
	}
	signer := storage.NewURLSigner(signingKey(), config.Env.PublicURL, time.Now)
	storage.NewFilesHandler(local, signer).Setup(router)
	storage.NewJanitor(local, config.Env.FilesRetention, time.Now).Start(d.Ctx, time.Hour)
	seedSamples(d.Ctx, local)

	d.Cloud, d.Local, d.Signer = local, local, signer
	free, _ := storage.FreeBytes(local.Root())
	log.Printf("storage: local %s, %d MB free", local.Root(), free>>20)
}

// signingKey is STORAGE_SIGNING_KEY or, when unset, a key derived from TOKEN_ENCRYPTION_KEY, so
// the urls survive restarts without another secret.
func signingKey() []byte {
	if config.Env.StorageSigningKey != "" {
		return []byte(config.Env.StorageSigningKey)
	}
	sum := sha256.Sum256([]byte("inkomi-files:" + config.Env.TokenEncryptionKey))
	return sum[:]
}

// seedSamples stores the embedded preview samples when they're missing.
func seedSamples(ctx context.Context, local *storage.LocalStorage) {
	for embedded, name := range map[string]string{
		samples.Color: config.Env.PreviewColorSample,
		samples.BW:    config.Env.PreviewBWSample,
	} {
		if local.Exists(config.Env.PreviewSamplesId, name) {
			continue
		}
		file, err := samples.Files.Open(embedded)
		if err != nil {
			log.Printf("storage: sample %s: %v", embedded, err)
			continue
		}
		if err := local.Upload(ctx, config.Env.PreviewSamplesId, name, file); err != nil {
			log.Printf("storage: seed sample %s: %v", name, err)
		}
		// an embedded file has nothing to release
		_ = file.Close()
	}
}
