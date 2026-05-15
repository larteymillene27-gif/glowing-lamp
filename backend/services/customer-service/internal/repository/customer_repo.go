package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/customer-service/internal/models"
)

type CustomerRepository struct {
	pool *pgxpool.Pool
}

func NewCustomerRepository(pool *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{pool: pool}
}

func (r *CustomerRepository) Create(ctx context.Context, c *models.Customer) error {
	c.ID = uuid.New()
	c.MemberNumber = fmt.Sprintf("MBR-%s", c.ID.String()[:12])
	c.LoyaltyTier = "bronze"
	c.IsActive = true
	c.CreatedAt = time.Now().UTC()
	c.UpdatedAt = c.CreatedAt

	query := `
		INSERT INTO customers (id, org_id, member_number, email, phone, first_name, last_name,
			date_of_birth, loyalty_tier, loyalty_points, cashback_balance, total_spent,
			marketing_consent, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`

	_, err := r.pool.Exec(ctx, query,
		c.ID, c.OrgID, c.MemberNumber, c.Email, c.Phone, c.FirstName, c.LastName,
		c.DateOfBirth, c.LoyaltyTier, c.LoyaltyPoints, c.CashbackBalance, c.TotalSpent,
		c.MarketingConsent, c.IsActive, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *CustomerRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Customer, error) {
	c := &models.Customer{}
	query := `
		SELECT id, org_id, member_number, email, phone, first_name, last_name,
			date_of_birth, loyalty_tier, loyalty_points, lifetime_points,
			cashback_balance, total_spent, visit_count, last_visit_at,
			marketing_consent, is_active, created_at, updated_at
		FROM customers WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.OrgID, &c.MemberNumber, &c.Email, &c.Phone, &c.FirstName,
		&c.LastName, &c.DateOfBirth, &c.LoyaltyTier, &c.LoyaltyPoints,
		&c.LifetimePoints, &c.CashbackBalance, &c.TotalSpent, &c.VisitCount,
		&c.LastVisitAt, &c.MarketingConsent, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil { return nil, err }
	return c, nil
}

func (r *CustomerRepository) GetByMemberNumber(ctx context.Context, number string) (*models.Customer, error) {
	c := &models.Customer{}
	query := `
		SELECT id, org_id, member_number, email, phone, first_name, last_name,
			loyalty_tier, loyalty_points, lifetime_points, cashback_balance,
			total_spent, visit_count, is_active, created_at
		FROM customers WHERE member_number = $1`
	err := r.pool.QueryRow(ctx, query, number).Scan(
		&c.ID, &c.OrgID, &c.MemberNumber, &c.Email, &c.Phone, &c.FirstName,
		&c.LastName, &c.LoyaltyTier, &c.LoyaltyPoints, &c.LifetimePoints,
		&c.CashbackBalance, &c.TotalSpent, &c.VisitCount, &c.IsActive, &c.CreatedAt,
	)
	if err != nil { return nil, err }
	return c, nil
}

func (r *CustomerRepository) List(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Customer, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM customers WHERE org_id = $1`, orgID).Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT id, org_id, member_number, email, phone, first_name, last_name,
			loyalty_tier, loyalty_points, total_spent, visit_count, is_active, created_at
		FROM customers WHERE org_id = $1 ORDER BY last_name LIMIT $2 OFFSET $3`,
		orgID, limit, offset,
	)
	if err != nil { return nil, 0, err }
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		rows.Scan(&c.ID, &c.OrgID, &c.MemberNumber, &c.Email, &c.Phone, &c.FirstName,
			&c.LastName, &c.LoyaltyTier, &c.LoyaltyPoints, &c.TotalSpent,
			&c.VisitCount, &c.IsActive, &c.CreatedAt)
		customers = append(customers, c)
	}
	return customers, total, nil
}

func (r *CustomerRepository) Search(ctx context.Context, orgID uuid.UUID, q string) ([]models.Customer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, member_number, email, phone, first_name, last_name, loyalty_tier, loyalty_points
		FROM customers WHERE org_id = $1 AND (
			first_name ILIKE '%' || $2 || '%' OR last_name ILIKE '%' || $2 || '%'
			OR email ILIKE '%' || $2 || '%' OR phone LIKE '%' || $2 || '%'
			OR member_number = $2
		) LIMIT 20`, orgID, q)
	if err != nil { return nil, err }
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		rows.Scan(&c.ID, &c.MemberNumber, &c.Email, &c.Phone, &c.FirstName,
			&c.LastName, &c.LoyaltyTier, &c.LoyaltyPoints)
		customers = append(customers, c)
	}
	return customers, nil
}

func (r *CustomerRepository) Update(ctx context.Context, id uuid.UUID, c *models.Customer) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE customers SET first_name=$1, last_name=$2, email=$3, phone=$4,
			marketing_consent=$5, updated_at=$6 WHERE id=$7`,
		c.FirstName, c.LastName, c.Email, c.Phone, c.MarketingConsent, time.Now().UTC(), id)
	return err
}

func (r *CustomerRepository) UpdateLoyalty(ctx context.Context, id uuid.UUID, points, lifetimePoints int, cashback float64, tier string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE customers SET loyalty_points=$1, lifetime_points=$2, cashback_balance=$3,
			loyalty_tier=$4, updated_at=$5 WHERE id=$6`,
		points, lifetimePoints, cashback, tier, time.Now().UTC(), id)
	return err
}
