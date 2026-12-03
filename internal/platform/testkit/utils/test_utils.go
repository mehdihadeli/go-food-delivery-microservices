package testUtils

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
)

const (
	defaultWaitTimeout    = 20 * time.Second
	conditionPollInterval = 2 * time.Second
)

func SkipCI(t *testing.T) {
	t.Helper()

	if os.Getenv("CI") != "" {
		t.Skip("Skipping testing in CI environment")

		return
	}
}

func WaitUntilConditionMet(conditionToMet func() bool, timeout ...time.Duration) error {
	timeOutTime := defaultWaitTimeout
	if len(timeout) > 0 {
		timeOutTime = timeout[0]
	}

	startTime := time.Now()
	timeOutExpired := false

	meet := conditionToMet()
	for !meet {
		if timeOutExpired {
			return errors.New("Condition not met for the test, timeout exceeded")
		}

		time.Sleep(conditionPollInterval)

		meet = conditionToMet()
		timeOutExpired = time.Since(startTime) > timeOutTime
	}

	return nil
}

func HTTPRecorder(t *testing.T, e *echo.Echo, req *http.Request, f func(w *httptest.ResponseRecorder) bool) {
	t.Helper()

	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)

	if !f(w) {
		t.Fail()
	}
}
