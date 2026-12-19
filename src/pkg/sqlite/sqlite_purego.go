//go:build purego

package sqlite

import (
	"strings"

	_ "modernc.org/sqlite"
)

const DriverName = "sqlite"

// FormatChatStorageURI formats the URI for chat storage using modernc pragmas.
// go-sqlite3 query params (_foreign_keys, _journal_mode, and other "_" options
// except _pragma) are stripped so cross-compiled Windows binaries are not fed
// incompatible params. SQLite URI options such as mode and cache are kept.
func FormatChatStorageURI(baseURI string, enableWAL bool, enableFK bool) string {
	clean, query := splitURIQuery(baseURI)
	kept := compatibleSQLiteQuery(query)

	pragmaParams := []string{"_busy_timeout=30000"}
	if enableWAL {
		pragmaParams = append(pragmaParams, "_pragma=journal_mode(WAL)", "_pragma=synchronous(1)")
	}
	if enableFK {
		pragmaParams = append(pragmaParams, "_pragma=foreign_keys(1)")
	}

	if kept != "" {
		return clean + "?" + kept + "&" + strings.Join(pragmaParams, "&")
	}
	return clean + "?" + strings.Join(pragmaParams, "&")
}

func splitURIQuery(uri string) (string, string) {
	if idx := strings.Index(uri, "?"); idx >= 0 {
		return uri[:idx], uri[idx+1:]
	}
	return uri, ""
}

func compatibleSQLiteQuery(raw string) string {
	if raw == "" {
		return ""
	}
	var kept []string
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		name := part
		if eq := strings.Index(part, "="); eq >= 0 {
			name = part[:eq]
		}
		// modernc rejects go-sqlite3 DSN options. _pragma is its own form.
		if strings.HasPrefix(name, "_") && name != "_pragma" {
			continue
		}
		kept = append(kept, part)
	}
	return strings.Join(kept, "&")
}
