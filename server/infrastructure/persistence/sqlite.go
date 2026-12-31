package persistence

import "strings"

// sqliteSettings let concurrent writes wait for each other: SQLite has a single writer, and the others get SQLITE_BUSY.
// Each is left out when the DSN sets it itself.
var sqliteSettings = []struct{ name, param string }{
	// The driver gives up after 5 seconds by itself, which a busy slow disk can take
	{name: "busy_timeout", param: "_pragma=busy_timeout(30000)"},
	// A transaction that reads first and then writes fails at once when another one does the same, instead of waiting.
	// Taking the write lock when it starts lets it wait its turn
	{name: "_txlock", param: "_txlock=immediate"},
}

// sqliteDSN adds [sqliteSettings] to the DSN.
func sqliteDSN(dsn string) string {
	for _, setting := range sqliteSettings {
		if strings.Contains(dsn, setting.name) {
			continue
		}
		separator := "?"
		if strings.Contains(dsn, "?") {
			separator = "&"
		}
		dsn += separator + setting.param
	}

	return dsn
}
