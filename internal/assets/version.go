package assets

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	versionOnce sync.Once
	version     string
)

func Versioned(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	assetVersion := currentVersion()
	if assetVersion == "" {
		return path
	}

	parsed, err := url.Parse(path)
	if err != nil {
		return path + "?v=" + url.QueryEscape(assetVersion)
	}
	query := parsed.Query()
	if query.Get("v") != "" {
		return parsed.String()
	}
	query.Set("v", assetVersion)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func currentVersion() string {
	versionOnce.Do(func() {
		version = strings.TrimSpace(os.Getenv("ASSET_VERSION"))
		if version != "" {
			return
		}

		contents, err := os.ReadFile(filepath.Join("static", ".asset-version"))
		if err == nil {
			version = strings.TrimSpace(string(contents))
		}
	})
	return version
}
