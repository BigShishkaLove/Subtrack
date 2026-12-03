package httperr

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"subtrack/internal/domain"
	"testing"

	"github.com/gin-gonic/gin"
)

func run(err error) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	r := gin.New()
	r.Use(Handler())
	r.GET("/", func(c *gin.Context) { Abort(c, err) })
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	return w
}

func TestAbortDomainError(t *testing.T) {
	w := run(domain.ErrSubscriptionNotFound)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
}

func TestAbortUnknownError(t *testing.T) {
	w := run(errors.New("boom"))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
}
