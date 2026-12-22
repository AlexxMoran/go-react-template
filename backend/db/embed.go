// Package db embeds the SQL migrations so the migrate binary carries them and
// the production image needs no copy of the directory or a goose CLI.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
