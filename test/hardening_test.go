package testing

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	zip_streamer "github.com/scosman/zipstreamer/zip_streamer"
)

func TestUrlPrefixMatchesParsedParts(t *testing.T) {
	t.Setenv(zip_streamer.UrlPrefixEnvVar, "https://storage.example.com/bucket/ http://minio:9000/")

	cases := map[string]bool{
		"https://storage.example.com/bucket/a.svs":          true,
		"https://STORAGE.example.com/bucket/a.svs":          true,
		"http://minio:9000/x/y":                             true,
		"https://storage.example.com/other/a.svs":           false,
		"https://storage.example.com.attacker.net/bucket/a": false,
		"http://storage.example.com/bucket/a.svs":           false,
		"https://storage.example.com@attacker.net/bucket/a": false,
		"http://minio:9001/x":                               false,
		"http://169.254.169.254/latest/meta-data/":          false,
		"https://storage.example.com/bucket/../other/a":     false,
		"https://storage.example.com/bucket/%2e%2e/other/a": false,
	}
	for raw, allowed := range cases {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := zip_streamer.IsUrlAllowed(u); got != allowed {
			t.Errorf("IsUrlAllowed(%q) = %v, want %v", raw, got, allowed)
		}
	}
}

func TestZipPathCannotLeaveArchive(t *testing.T) {
	for _, zipPath := range []string{"../a.txt", "a/../../b.txt", ".."} {
		if f, err := zip_streamer.NewFileEntry("https://example.com/a", zipPath); err == nil || f != nil {
			t.Errorf("accepted zip path %q", zipPath)
		}
	}
	f, err := zip_streamer.NewFileEntry("https://example.com/a", "a/../b..txt")
	if err != nil || f.ZipPath() != "b..txt" {
		t.Errorf("rejected valid zip path: %v", err)
	}
}

func TestRedirectOutsidePrefixIsNotFollowed(t *testing.T) {
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("internal secret"))
	}))
	defer internal.Close()
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bucket/redirect" {
			http.Redirect(w, r, internal.URL+"/secret", http.StatusFound)
			return
		}
		w.Write([]byte("file content"))
	}))
	defer storage.Close()
	t.Setenv(zip_streamer.UrlPrefixEnvVar, storage.URL+"/bucket/")

	descriptor := fmt.Sprintf(`{"files":[
		{"url":"%[1]s/bucket/file","zipPath":"file.txt"},
		{"url":"%[1]s/bucket/redirect","zipPath":"redirect.txt"},
		{"url":"%[2]s/secret","zipPath":"direct.txt"}
	]}`, storage.URL, internal.URL)
	req := httptest.NewRequest("POST", "/download", strings.NewReader(descriptor))
	rr := httptest.NewRecorder()
	zip_streamer.NewServer().ServeHTTP(rr, req)
	checkHttpOk(rr, t)

	zipReader, err := zip.NewReader(bytes.NewReader(rr.Body.Bytes()), int64(rr.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zipReader.File) != 1 || zipReader.File[0].Name != "file.txt" {
		names := []string{}
		for _, f := range zipReader.File {
			names = append(names, f.Name)
		}
		t.Fatalf("expected only file.txt in the archive, got %v", names)
	}
}

func TestListfileUrlOutsidePrefixIsRejected(t *testing.T) {
	t.Setenv(zip_streamer.UrlPrefixEnvVar, "https://storage.example.com/bucket/")
	req := httptest.NewRequest("GET", "/download?zsurl=http://169.254.169.254/latest", nil)
	rr := httptest.NewRecorder()
	zip_streamer.NewServer().ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %v", rr.Code)
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	body := `{"files":[],"suggestedFilename":"` + strings.Repeat("a", 11<<20) + `"}`
	req := httptest.NewRequest("POST", "/create_download_link", strings.NewReader(body))
	rr := httptest.NewRecorder()
	zip_streamer.NewServer().ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "missing body") {
		t.Fatalf("expected 400 missing body, got %v %s", rr.Code, rr.Body.String())
	}
}

func TestHealthz(t *testing.T) {
	rr := httptest.NewRecorder()
	zip_streamer.NewServer().ServeHTTP(rr, httptest.NewRequest("GET", "/healthz", nil))
	checkHttpOk(rr, t)
}
