// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/blacktop/go-plist"
)

func gestaltRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "System/Library/CoreServices"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writePlist(filepath.Join(root, "System/Library/CoreServices/SystemVersion.plist"), map[string]any{
		"ProductVersion":      "27.2.1",
		"ProductBuildVersion": "24B156",
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeGestaltCache(t *testing.T, root string, cache map[string]any) string {
	t.Helper()
	path := filepath.Join(root, gestaltCache)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writePlist(path, cache); err != nil {
		t.Fatal(err)
	}
	return path
}

func readGestaltCache(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cache map[string]any
	if _, err := plist.Unmarshal(raw, &cache); err != nil {
		t.Fatal(err)
	}
	return cache
}

func TestGestaltVersionsAdded(t *testing.T) {
	root := gestaltRoot(t)
	path := writeGestaltCache(t, root, map[string]any{
		"CacheData":    []byte{1, 2, 3},
		"CacheUUID":    "2357632A-5C7E-45CE-8b9A-DCEA243B28FF",
		"CacheVersion": "24B156",
		"CacheExtra": map[string]any{
			"unrelated": "kept",
			"flag":      true,
			"number":    uint64(3),
			"blob":      []byte{4, 5},
		},
	})
	wrote, err := ensureGestaltVersions(root)
	if err != nil || !wrote {
		t.Fatalf("ensureGestaltVersions = %v, %v; want written", wrote, err)
	}
	cache := readGestaltCache(t, path)
	extra := cache["CacheExtra"].(map[string]any)
	if extra[gestaltProductVersion] != "27.2.1" || extra[gestaltBuildVersion] != "24B156" {
		t.Fatalf("CacheExtra = %#v", extra)
	}
	if extra["unrelated"] != "kept" || extra["flag"] != true || extra["number"] != uint64(3) ||
		!bytes.Equal(extra["blob"].([]byte), []byte{4, 5}) ||
		cache["CacheUUID"] != "2357632A-5C7E-45CE-8b9A-DCEA243B28FF" || cache["CacheVersion"] != "24B156" ||
		!bytes.Equal(cache["CacheData"].([]byte), []byte{1, 2, 3}) {
		t.Fatalf("other answers changed: %#v", cache)
	}

	raw, _ := os.ReadFile(path)
	wrote, err = ensureGestaltVersions(root)
	if err != nil || wrote {
		t.Fatalf("second ensureGestaltVersions = %v, %v; want nothing", wrote, err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(raw, after) {
		t.Fatal("a second run rewrote the cache")
	}
}

func TestGestaltVersionsKeepExisting(t *testing.T) {
	root := gestaltRoot(t)
	path := writeGestaltCache(t, root, map[string]any{
		"CacheExtra": map[string]any{
			gestaltProductVersion: "27.2.0",
			gestaltBuildVersion:   "",
		},
	})
	wrote, err := ensureGestaltVersions(root)
	if err != nil || !wrote {
		t.Fatalf("ensureGestaltVersions = %v, %v; want written", wrote, err)
	}
	extra := readGestaltCache(t, path)["CacheExtra"].(map[string]any)
	if extra[gestaltProductVersion] != "27.2.0" {
		t.Fatalf("an answer the cache has was changed: %#v", extra)
	}
	if extra[gestaltBuildVersion] != "24B156" {
		t.Fatalf("the empty answer was not filled: %#v", extra)
	}
}

func TestGestaltVersionsWithoutCache(t *testing.T) {
	root := gestaltRoot(t)
	wrote, err := ensureGestaltVersions(root)
	if err != nil || wrote {
		t.Fatalf("without a cache: %v, %v", wrote, err)
	}
	if _, err := os.Stat(filepath.Join(root, gestaltCache)); !os.IsNotExist(err) {
		t.Fatal("a cache was made where iOS makes one")
	}
}

func TestGestaltVersionsWithoutSystemVersion(t *testing.T) {
	root := t.TempDir()
	path := writeGestaltCache(t, root, map[string]any{"CacheExtra": map[string]any{}})
	wrote, err := ensureGestaltVersions(root)
	if err != nil || wrote {
		t.Fatalf("without SystemVersion.plist: %v, %v", wrote, err)
	}
	if extra := readGestaltCache(t, path)["CacheExtra"].(map[string]any); len(extra) != 0 {
		t.Fatalf("CacheExtra = %#v", extra)
	}
}
