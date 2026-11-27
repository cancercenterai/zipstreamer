package zip_streamer

import (
	"errors"
	"net/url"
	"os"
	"path"
	"strings"
)

type FileEntry struct {
	url     *url.URL
	zipPath string
}

// UrlPrefixEnvVar holds space separated URL prefixes that file and list file URLs must start with.
// An empty value allows every http(s) URL.
const UrlPrefixEnvVar = "ZS_URL_PREFIX"

// IsUrlAllowed checks the scheme and, when ZS_URL_PREFIX is set, that the URL has the scheme and the
// host of one of the prefixes and its path starts with the prefix path. Comparing parsed parts
// (not raw strings) stops "https://storage.example.com" from matching
// "https://storage.example.com.attacker.net".
func IsUrlAllowed(u *url.URL) bool {
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	prefixes := strings.Fields(os.Getenv(UrlPrefixEnvVar))
	if len(prefixes) == 0 {
		return true
	}
	// Servers resolve dot segments, so "/bucket/../other" would leave the prefix path
	for _, segment := range strings.Split(u.Path, "/") {
		if segment == ".." {
			return false
		}
	}
	for _, prefix := range prefixes {
		p, err := url.Parse(prefix)
		if err != nil {
			continue
		}
		if strings.EqualFold(u.Scheme, p.Scheme) && strings.EqualFold(u.Host, p.Host) &&
			strings.HasPrefix(u.EscapedPath(), p.EscapedPath()) {
			return true
		}
	}
	return false
}

func NewFileEntry(urlString string, zipPath string) (*FileEntry, error) {
	url, err := url.Parse(urlString)
	if err != nil {
		return nil, err
	}
	if url.Scheme != "http" && url.Scheme != "https" {
		return nil, errors.New("url must be a http url")
	}
	if !IsUrlAllowed(url) {
		return nil, errors.New("URL not allowed")
	}

	zipPath = path.Clean(zipPath)
	if path.IsAbs(zipPath) {
		return nil, errors.New("zip path must be relative")
	}
	if zipPath == ".." || strings.HasPrefix(zipPath, "../") {
		return nil, errors.New("zip path must stay inside the archive")
	}
	if filename := path.Base(zipPath); len(filename) == 0 || filename == "." {
		return nil, errors.New("zip path must have file")
	}

	f := FileEntry{
		url:     url,
		zipPath: zipPath,
	}
	return &f, nil
}

func (f *FileEntry) Url() *url.URL {
	return f.url
}

func (f *FileEntry) ZipPath() string {
	return f.zipPath
}
