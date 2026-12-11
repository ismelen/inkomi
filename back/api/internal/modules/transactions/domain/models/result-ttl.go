package models

import "time"

// ResultTTL is how long the result of a job can be downloaded after it finishes. Storage keeps
// the objects a little longer (the R2 lifecycle rule works in whole days), so the api enforces it.
const ResultTTL = 24 * time.Hour
