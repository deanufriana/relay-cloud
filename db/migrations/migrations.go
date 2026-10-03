// Package migrations embeds the SQL migration files so the binary can migrate itself
// on boot (PRD §3, single-artefact deploy).
package migrations

import "embed"

// FS holds every 000N_name.up.sql / .down.sql pair in this directory.
//
//go:embed *.sql
var FS embed.FS
