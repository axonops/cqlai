package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestWithBatchOutput(t *testing.T) {
	const data = "name\nalpha\n"
	run := func(w io.Writer) error {
		_, err := io.WriteString(w, data)
		return err
	}
	t.Run("default remains stdout", func(t *testing.T) {
		var stdout bytes.Buffer
		if err := withBatchOutput("", &stdout, run); err != nil || stdout.String() != data {
			t.Fatalf("stdout = %q, err = %v", stdout.String(), err)
		}
	})
	t.Run("writes selected bytes to a new file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "results.csv")
		var stdout bytes.Buffer
		if err := withBatchOutput(file, &stdout, run); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(file)
		if err != nil || string(got) != data || stdout.Len() != 0 {
			t.Fatalf("file = %q, stdout = %q, err = %v", got, stdout.String(), err)
		}
	})
	t.Run("existing file is untouched and query does not run", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "script.cql")
		if err := os.WriteFile(file, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		err := withBatchOutput(file, io.Discard, func(io.Writer) error {
			t.Fatal("query ran with an unavailable output path")
			return nil
		})
		if !errors.Is(err, os.ErrExist) {
			t.Fatalf("error = %v, want os.ErrExist", err)
		}
		got, err := os.ReadFile(file)
		if err != nil || string(got) != data {
			t.Fatalf("file = %q, err = %v", got, err)
		}
	})
	t.Run("query failure leaves partial output", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "results.csv")
		queryErr := errors.New("query failed")
		err := withBatchOutput(file, io.Discard, func(w io.Writer) error {
			if err := run(w); err != nil {
				return err
			}
			return queryErr
		})
		got, readErr := os.ReadFile(file)
		if !errors.Is(err, queryErr) || readErr != nil || string(got) != data {
			t.Fatalf("file = %q, read err = %v, query err = %v", got, readErr, err)
		}
	})
}

type shortBatchWriter struct{ writes int }

func (w *shortBatchWriter) Write(p []byte) (int, error) {
	w.writes++
	return len(p) - 1, nil
}

func TestBatchFileWriterKeepsFirstWriteError(t *testing.T) {
	dest := &shortBatchWriter{}
	writer := &batchFileWriter{file: dest}
	fmt.Fprint(writer, "data") // The formatter can ignore the returned error.
	if _, err := fmt.Fprint(writer, "more"); !errors.Is(err, io.ErrShortWrite) || dest.writes != 1 {
		t.Fatalf("error = %v, writes = %d; want short write and one attempt", err, dest.writes)
	}
}
