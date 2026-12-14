// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/blacktop/go-plist"
)

// The system's version answers in MobileGestalt's cache. libMobileGestalt reads the cache
// before it computes an answer, and UIKit's -[UIDevice systemVersion] is MGCopyAnswer
// ("ProductVersion"). A cache written without these answers makes the queries nil, which
// third-party SDKs that do not check for nil (NetEase's UniSDK in Minecraft) treat as an
// error and abort on. The cache is iOS's own: written at a Data volume's first boot, and
// this only adds an answer that is missing or empty, never changes one it has.
const (
	gestaltCache = "private/var/containers/Shared/SystemGroup/" +
		"systemgroup.com.apple.mobilegestaltcache/Library/Caches/com.apple.MobileGestalt.plist"

	// The obfuscated keys (Base64 of MD5("MGCopyAnswer" + name), without its last two
	// characters), as libMobileGestalt stores them in CacheExtra (PoomSmart/MGKeys).
	gestaltProductVersion = "qNNddlUK+B/YlooNoymwgA" // ProductVersion
	gestaltBuildVersion   = "mZfUC7qo4pURNhyMHZ62RQ" // BuildVersion
)

// ensureGestaltVersions adds the root's SystemVersion.plist answers to its MobileGestalt
// cache where the cache has none. It changes nothing when the cache does not exist (a Data
// volume before its first boot) or has no CacheExtra dictionary (not a cache this knows),
// and returns whether it wrote the cache.
func ensureGestaltVersions(root string) (bool, error) {
	version, err := readSystemVersion(root)
	if err != nil {
		return false, err
	}
	if version.product == "" || version.build == "" {
		return false, nil
	}
	path := filepath.Join(root, gestaltCache)
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var cache map[string]any
	if _, err := plist.Unmarshal(raw, &cache); err != nil {
		return false, fmt.Errorf("%s: %w", gestaltCache, err)
	}
	extra, ok := cache["CacheExtra"].(map[string]any)
	if !ok || extra == nil {
		return false, nil
	}
	changed := false
	for key, want := range map[string]string{
		gestaltProductVersion: version.product,
		gestaltBuildVersion:   version.build,
	} {
		if have, _ := extra[key].(string); have != "" {
			continue
		}
		extra[key] = want
		changed = true
	}
	if !changed {
		return false, nil
	}
	out, err := plist.Marshal(cache, plist.BinaryFormat)
	if err != nil {
		return false, fmt.Errorf("%s: %w", gestaltCache, err)
	}
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil && st.Mode().Perm() != 0 {
		mode = st.Mode().Perm()
	}
	if err := writeFileAtomicMode(path, out, mode); err != nil {
		return false, err
	}
	return true, nil
}

type systemVersion struct {
	product string
	build   string
}

func readSystemVersion(root string) (systemVersion, error) {
	path := filepath.Join(root, "System/Library/CoreServices/SystemVersion.plist")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return systemVersion{}, nil
	}
	if err != nil {
		return systemVersion{}, err
	}
	var values map[string]any
	if _, err := plist.Unmarshal(raw, &values); err != nil {
		return systemVersion{}, fmt.Errorf("%s: %w", path, err)
	}
	version := systemVersion{}
	version.product, _ = values["ProductVersion"].(string)
	version.build, _ = values["ProductBuildVersion"].(string)
	return version, nil
}
