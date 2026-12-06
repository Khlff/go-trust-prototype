package report

import (
	"errors"
	"io"
	"testing"

	"example.com/go-trust/internal/model"
)

func TestTextReportReturnsWriteError(t *testing.T) {
	r, w := io.Pipe()
	r.Close()
	defer w.Close()
	if err := Write(w, model.Report{}, "text"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v, want closed pipe", err)
	}
}
