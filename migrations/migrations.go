// Package migrations embeds the SQL files that build GoLib's schema, named
// <version>_<name>.sql.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
