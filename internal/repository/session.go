// Pemilik: Vasco — Task 4: repo session.
// Berkas ini berisi repository session login (token cookie).
package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/vaskoyudha/krsync/internal/model"
)

// SessionRepo mengelola tabel sessions.
type SessionRepo struct {
	DB *sql.DB
}

// Buat membuat session baru dengan token acak (berlaku 7 hari) dan mengembalikan token-nya.
func (r *SessionRepo) Buat(ctx context.Context, userID int64) (string, error) {
	token := rand.Text()
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES (?, ?, NOW() + INTERVAL 7 DAY)`, token, userID)
	if err != nil {
		return "", fmt.Errorf("buat session: %w", err)
	}
	return token, nil
}

// UserDariToken mengambil user aktif pemilik token yang belum kedaluwarsa.
func (r *SessionRepo) UserDariToken(ctx context.Context, token string) (model.User, error) {
	var u model.User
	err := r.DB.QueryRowContext(ctx, `
		SELECT u.id, u.nama, u.email, u.role
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > NOW() AND u.is_active = 1`, token,
	).Scan(&u.ID, &u.Nama, &u.Email, &u.Role)

	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("user dari token: %w", err)
	}
	return u, nil
}

// Hapus menghapus session (logout) berdasarkan token.
func (r *SessionRepo) Hapus(ctx context.Context, token string) error {
	_, err := r.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token = ?", token)
	return err
}
