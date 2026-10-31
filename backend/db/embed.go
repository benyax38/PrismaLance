// Package db expone las migraciones SQL embebidas en el binario.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
