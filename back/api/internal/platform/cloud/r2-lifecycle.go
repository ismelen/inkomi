package cloud

import (
	"context"
	"fmt"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// ExpiringPrefixes are the key prefixes the lifecycle rule expires: every job object is stored
// under a lowercase uuid, so the 16 hex digits cover them all while other keys, like the
// preview samples, are kept.
var ExpiringPrefixes = []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "a", "b", "c", "d", "e", "f"}

// EnsureLifecycle replaces the lifecycle configuration of the bucket with rules that delete
// the job objects days after they were created. It's idempotent, so it runs on every start.
func (s *CloudflareR2Storage) EnsureLifecycle(ctx context.Context, days int32) error {
	rules := make([]types.LifecycleRule, 0, len(ExpiringPrefixes))
	for _, prefix := range ExpiringPrefixes {
		rules = append(rules, types.LifecycleRule{
			ID:     aws.String("inkomi-expire-" + prefix + "-" + strconv.Itoa(int(days)) + "d"),
			Status: types.ExpirationStatusEnabled,
			Filter: &types.LifecycleRuleFilter{Prefix: aws.String(prefix)},
			Expiration: &types.LifecycleExpiration{
				Days: aws.Int32(days),
			},
			AbortIncompleteMultipartUpload: &types.AbortIncompleteMultipartUpload{
				DaysAfterInitiation: aws.Int32(days),
			},
		})
	}

	_, err := s.client.PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{
		Bucket:                 aws.String(s.bucket),
		LifecycleConfiguration: &types.BucketLifecycleConfiguration{Rules: rules},
	})
	if err != nil {
		return fmt.Errorf("put lifecycle of %s: %w", s.bucket, err)
	}
	return nil
}
