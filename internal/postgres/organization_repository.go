// Package postgres implements feature-owned repositories using explicit parameterized SQL.
package postgres

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/aogallo/attendance-api/internal/organization"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrganizationRepository struct{ pool *pgxpool.Pool }

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{pool: pool}
}

func (r *OrganizationRepository) Create(ctx context.Context, identity organization.Identity, name, email string) (organization.Organization, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return organization.Organization{}, fmt.Errorf("%w: %v", organization.ErrUnavailable, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var creator string
	// Lock the assignment until commit so a concurrent deletion cannot overtake this creation.
	err = tx.QueryRow(ctx, `SELECT i.id FROM administrative_identities i
 JOIN platform_administrators p ON p.identity_id=i.id
 WHERE i.issuer=$1 AND i.subject=$2 FOR SHARE OF p`, identity.Issuer, identity.Subject).Scan(&creator)
	if errors.Is(err, pgx.ErrNoRows) {
		return organization.Organization{}, organization.ErrForbidden
	}
	if err != nil {
		return organization.Organization{}, fmt.Errorf("%w: %v", organization.ErrUnavailable, err)
	}
	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return organization.Organization{}, errors.New("generate organization id")
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	id := fmt.Sprintf("%x-%x-%x-%x-%x", raw[:4], raw[4:6], raw[6:8], raw[8:10], raw[10:])
	var result organization.Organization
	err = tx.QueryRow(ctx, `INSERT INTO organizations(id,name,initial_administrator_email,created_by)
 VALUES($1,$2,$3,$4) RETURNING id,name,initial_administrator_email,created_at`, id, name, email, creator).
		Scan(&result.ID, &result.Name, &result.InitialAdministratorEmail, &result.CreatedAt)
	if err != nil {
		return organization.Organization{}, errors.New("insert organization failed")
	}
	if err = tx.Commit(ctx); err != nil {
		return organization.Organization{}, errors.New("organization commit outcome unknown")
	}
	result.CreatedAt = result.CreatedAt.In(time.UTC)
	return result, nil
}
