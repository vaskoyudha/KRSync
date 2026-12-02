// Pemilik: Bersama (tim) — helper repository.
// Berkas ini berisi helper bersama untuk repository.
package repository

import (
	"database/sql"

	"github.com/vaskoyudha/krsync/internal/model"
)

// pastikanAdaBaris mengubah "0 baris terpengaruh" menjadi model.ErrNotFound.
func pastikanAdaBaris(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}
