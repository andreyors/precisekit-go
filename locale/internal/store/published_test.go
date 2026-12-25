package store

import (
	"net/http"
	"os"
	"slices"
	"testing"
)

// The published directory, the index of the binary and the download agree.
func TestPublishedData(t *testing.T) {
	const published = "../../../localedata"
	if _, err := os.Stat(published); err != nil {
		t.Skip("the module as downloaded does not hold the published data")
	}
	requests, _ := server(t, http.StripPrefix("/data/", http.FileServer(http.Dir(published))).ServeHTTP)
	SetSource(nil)
	t.Cleanup(func() { SetSource(nil) })
	downloads := map[string]bool{}
	for _, e := range index {
		if _, err := embedded.ReadFile("embedded/" + e.file); err != nil {
			downloads[e.file] = true
		}
	}

	t.Run("Given the published files, When every locale is used, Then each file is downloaded once", func(t *testing.T) {
		for _, tag := range Tags() {
			get(t, tag)
		}
		count(t, requests, int32(len(downloads)))
		entries, err := os.ReadDir(published)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range entries {
			if !slices.Contains([]string{"go.mod", "README"}, f.Name()) && !downloads[f.Name()] {
				t.Errorf("%s is published and no locale reads it", f.Name())
			}
		}
	})
	t.Run("Given what was downloaded, When offline, Then every locale is read from the cache", func(t *testing.T) {
		baseURL = "http://127.0.0.1:0/"
		SetSource(nil)
		for _, tag := range Tags() {
			get(t, tag)
		}
		count(t, requests, int32(len(downloads)))
	})
}
