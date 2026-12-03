package startspec

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxSpecBytes = 10 << 20

// Read reads the spec from the file or http(s) address the user gave.
func Read(ctx context.Context, source string) (Source, error) {
	return ReadUpTo(ctx, source, maxSpecBytes)
}

// ReadUpTo is Read with another size limit, for a reader that only reports on the spec and so can
// take a larger one than a workspace is made from.
func ReadUpTo(ctx context.Context, source string, limit int) (Source, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return Source{}, errors.New("choose a spec file or give its address")
	}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return fetch(ctx, source, limit)
	}
	f, err := os.Open(source)
	if errors.Is(err, fs.ErrNotExist) {
		return Source{}, fmt.Errorf("spec file not found: %s", source)
	}
	if err != nil {
		return Source{}, fmt.Errorf("the spec file cannot be read: %w", err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return Source{}, fmt.Errorf("%s is not a file", source)
	}
	data, err := readLimited(f, limit)
	if err != nil {
		return Source{}, err
	}
	format := "yaml"
	if strings.EqualFold(filepath.Ext(source), ".json") {
		format = "json"
	}
	return Source{Data: data, Format: format, Path: source}, nil
}

func fetch(ctx context.Context, address string, limit int) (Source, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Source{}, fmt.Errorf("the spec could not be fetched: %w", err)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Source{}, fmt.Errorf("the spec could not be fetched: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Source{}, fmt.Errorf("the spec could not be fetched: the server answered %d", resp.StatusCode)
	}
	data, err := readLimited(resp.Body, limit)
	if err != nil {
		return Source{}, err
	}
	format := "yaml"
	if strings.Contains(resp.Header.Get("Content-Type"), "json") || strings.HasSuffix(strings.ToLower(address), ".json") {
		format = "json"
	}
	return Source{Data: data, Format: format, URL: address}, nil
}

func readLimited(r io.Reader, limit int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	if err != nil {
		return nil, fmt.Errorf("the spec could not be read: %w", err)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("the spec is larger than %d MB", limit>>20)
	}
	return data, nil
}
