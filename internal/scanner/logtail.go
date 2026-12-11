package scanner

import (
	"context"
	"time"

	"github.com/albertcbrown/ard/internal/logtail"
)

// TailSuffix names the host-local tail file beside a running scanner's log;
// see package logtail.
const TailSuffix = logtail.Suffix

// startTail keeps the tail file of src fresh until the returned stop is called.
func startTail(ctx context.Context, src string, every time.Duration) (stop func()) {
	return logtail.Start(ctx, src, every)
}
