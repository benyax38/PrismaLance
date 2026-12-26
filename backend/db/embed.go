package db

import "embed"

// Migrations contains the SQL schema shipped with the backend binary.
//
//go:embed migrations/*.sql
var Migrations embed.FS
