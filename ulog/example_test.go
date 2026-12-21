package ulog_test

import (
	"context"
	"errors"
	"time"

	"github.com/CodeLineage/tool/ulog"
)

func Example() {
	defer ulog.Sync()

	ulog.Info("service started")
	ulog.Infof("listening on %s", ":8080")
	ulog.Infow("user login", "user_id", "u-1001", "ip", "127.0.0.1")
	ulog.Infov("request done",
		ulog.String("path", "/api/users"),
		ulog.Duration("cost", 120*time.Millisecond),
		ulog.Err(errors.New("timeout")),
	)

	// Fields stored in ctx are attached to every *Ctx log.
	ctx := ulog.WithContext(context.Background(), ulog.String("trace_id", "trace-001"))
	ulog.InfoCtx(ctx, "request begin")
	ulog.ErrorCtxf(ctx, "request failed: %s", "timeout")

	// Buffer collects several steps into one entry.
	buf := ulog.NewBufferf("job %d", 1024)
	buf.AppendWithTime("step 1 done")
	buf.AppendWithTime("step 2 done")
	buf.Info().Output()
}
