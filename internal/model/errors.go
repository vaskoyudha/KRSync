// Pemilik: Bersama (tim) — model error domain lintas layer.
// Package model berisi definisi error domain yang dipakai lintas layer.
package model

import "errors"

// ErrNotFound menandakan data yang dicari tidak ada di database.
// Dipakai service/repository untuk membedakan "tidak ada" dari error lain.
var ErrNotFound = errors.New("data tidak ditemukan")
