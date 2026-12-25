package limit_test

import (
	"fmt"
	"time"

	"github.com/andreyors/precisekit-go/limit"
)

func ExampleBucket_TryAcquire() {
	// One token an hour: nothing is refilled while the example runs.
	bucket, err := limit.NewBucket(limit.DefaultBucketOptions(2, 1, time.Hour))
	if err != nil {
		fmt.Println(err)
		return
	}
	for range 3 {
		fmt.Println(bucket.TryAcquire(1))
	}
	// Output:
	// true <nil>
	// true <nil>
	// false <nil>
}
