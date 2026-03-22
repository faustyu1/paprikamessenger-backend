package monitoring

import (
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

func InitSentry() error {
	dsn := os.Getenv("SENTRY_DSN")
	if dsn == "" {
		return nil
	}

	return sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		TracesSampleRate: 0.2,
		Environment:      os.Getenv("ENVIRONMENT"),
	})
}

func FlushSentry() {
	sentry.Flush(2 * time.Second)
}

func TestSentry() {
	sentry.CaptureMessage("Paprika Backend: Sentry подключён успешно")
	sentry.Flush(2 * time.Second)
}
