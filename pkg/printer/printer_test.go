package printer

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCopyJobDoesNotExposeReadFrom(t *testing.T) {
	if _, ok := any(writerOnly{os.Stdout}).(io.ReaderFrom); ok {
		t.Fatal("writerOnly must not expose ReadFrom, or io.Copy tries splice")
	}
}

func TestCopyJobHonorsLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "job.bin")
	fd, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fd.Close()

	input := []byte("0123456789")
	n, err := copyJob(writerOnly{fd}, bytes.NewReader(input), 5)
	if err != nil {
		t.Fatal(err)
	}
	if n != 5 {
		t.Fatalf("copied %d bytes, want 5", n)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "01234" {
		t.Fatalf("content = %q, want %q", got, "01234")
	}
}
