package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
)

type SupplierRepository struct {
	pool *pgxpool.Pool
}

func NewSupplierRepository(pool *pgxpool.Pool) *SupplierRepository {
	return &SupplierRepository{pool: pool}
}

func (r *SupplierRepository) Create(ctx context.Context, s *models.Supplier) error {
	s.ID = uuid.New()
	s.IsActive = true
	s.CreatedAt = time.Now().UTC()
	s.UpdatedAt = s.CreatedAt

	query := `
		INSERT INTO suppliers (id, org_id, code, name, contact_name, email, phone,
			address_line1, city, state, postal_code, country_code,
			payment_terms, lead_time_days, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`

	_, err := r.pool.Exec(ctx, query,
		s.ID, s.OrgID, s.Code, s.Name, s.ContactName, s.Email, s.Phone,
		s.AddressLine1, s.City, s.State, s.PostalCode, s.CountryCode,
		s.PaymentTerms, s.LeadTimeDays, s.IsActive, s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func (r *SupplierRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Supplier, error) {
	s := &models.Supplier{}
	query := `
		SELECT id, org_id, code, name, contact_name, email, phone,
			address_line1, city, state, postal_code, country_code,
			payment_terms, lead_time_days, rating, is_active, created_at, updated_at
		FROM suppliers WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.OrgID, &s.Code, &s.Name, &s.ContactName, &s.Email, &s.Phone,
		&s.AddressLine1, &s.City, &s.State, &s.PostalCode, &s.CountryCode,
		&s.PaymentTerms, &s.LeadTimeDays, &s.Rating, &s.IsActive, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *SupplierRepository) List(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Supplier, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM suppliers WHERE org_id = $1`, orgID).Scan(&total)

	query := `
		SELECT id, org_id, code, name, contact_name, email, phone, payment_terms,
			lead_time_days, rating, is_active, created_at
		FROM suppliers WHERE org_id = $1
		ORDER BY name LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var suppliers []models.Supplier
	for rows.Next() {
		var s models.Supplier
		err := rows.Scan(&s.ID, &s.OrgID, &s.Code, &s.Name, &s.ContactName,
			&s.Email, &s.Phone, &s.PaymentTerms, &s.LeadTimeDays,
			&s.Rating, &s.IsActive, &s.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		suppliers = append(suppliers, s)
	}
	return suppliers, total, nil
}

func (r *SupplierRepository) Update(ctx context.Context, id uuid.UUID, s *models.Supplier) error {
	query := `
		UPDATE suppliers SET name = $1, contact_name = $2, email = $3, phone = $4,
			address_line1 = $5, city = $6, state = $7, postal_code = $8,
			country_code = $9, payment_terms = $10, lead_time_days = $11,
			is_active = $12, updated_at = $13
		WHERE id = $14`

	_, err := r.pool.Exec(ctx, query,
		s.Name, s.ContactName, s.Email, s.Phone, s.AddressLine1,
		s.City, s.State, s.PostalCode, s.CountryCode, s.PaymentTerms,
		s.LeadTimeDays, s.IsActive, time.Now().UTC(), id,
	)
	return err
}
