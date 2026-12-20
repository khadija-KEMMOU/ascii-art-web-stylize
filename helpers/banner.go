package helpers

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
)

// the expected fingerprint of each banner file (after the \r\n fix)
var expectedHashes = map[string]string{
	"banner/standard.txt":   "e194f1033442617ab8a78e1ca63a2061f5cc07a3f05ac226ed32eb9dfd22a6bf",
	"banner/shadow.txt":     "26b94d0b134b77e9fd23e0360bfd81740f80fb7f6541d1d8c5d85e73ee550f73",
	"banner/thinkertoy.txt": "092d0cde973bfbb02522f18e00e8612e269f53bac358bb06f060a44abd0dbc52",
}

// reads the banner file and converts it to a slice of strings with no newlines
func LoadBanner(path string) ([]string, error) {
	banner, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	bannerFile := string(banner)
	bannerFile = strings.ReplaceAll(bannerFile, "\r\n", "\n")

	// the file must be exactly the one we tested with
	sum := sha256.Sum256([]byte(bannerFile))
	if fmt.Sprintf("%x", sum) != expectedHashes[path] {
		return nil, fmt.Errorf("banner file %s was modified", path)
	}

	lines := strings.Split(bannerFile, "\n")
	return lines, nil
}
