package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/larteymillene27-gif/glowing-lamp/backend/services/inventory-service/internal/models"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, p *models.Product) error {
	p.ID = uuid.New()
	p.IsActive = true
	p.CreatedAt = time.Now().UTC()
	p.UpdatedAt = p.CreatedAt

	query := `
		INSERT INTO products (
			id, org_id, sku, barcode, name, description, category_id, brand,
			manufacturer, unit_of_measure, weight_grams, is_weighted, is_taxable,
			tax_category, is_active, is_age_restricted, min_age, image_url, attributes,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`

	_, err := r.pool.Exec(ctx, query,
		p.ID, p.OrgID, p.SKU, p.Barcode, p.Name, p.Description, p.CategoryID,
		p.Brand, p.Manufacturer, p.UnitOfMeasure, p.WeightGrams, p.IsWeighted,
		p.IsTaxable, p.TaxCategory, p.IsActive, p.IsAgeRestricted, p.MinAge,
		p.ImageURL, p.Attributes, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Product, error) {
	p := &models.Product{}
	query := `
		SELECT id, org_id, sku, barcode, name, description, category_id, brand,
			manufacturer, unit_of_measure, weight_grams, is_weighted, is_taxable,
			tax_category, is_active, is_age_restricted, min_age, image_url,
			created_at, updated_at
		FROM products WHERE id = $1`

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.OrgID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.CategoryID,
		&p.Brand, &p.Manufacturer, &p.UnitOfMeasure, &p.WeightGrams, &p.IsWeighted,
		&p.IsTaxable, &p.TaxCategory, &p.IsActive, &p.IsAgeRestricted, &p.MinAge,
		&p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ProductRepository) GetByBarcode(ctx context.Context, barcode string) (*models.Product, error) {
	p := &models.Product{}
	query := `
		SELECT id, org_id, sku, barcode, name, description, category_id, brand,
			unit_of_measure, weight_grams, is_weighted, is_taxable, tax_category,
			is_active, is_age_restricted, min_age, image_url, created_at, updated_at
		FROM products WHERE barcode = $1 AND is_active = true`

	err := r.pool.QueryRow(ctx, query, barcode).Scan(
		&p.ID, &p.OrgID, &p.SKU, &p.Barcode, &p.Name, &p.Description, &p.CategoryID,
		&p.Brand, &p.UnitOfMeasure, &p.WeightGrams, &p.IsWeighted, &p.IsTaxable,
		&p.TaxCategory, &p.IsActive, &p.IsAgeRestricted, &p.MinAge, &p.ImageURL,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ProductRepository) List(ctx context.Context, orgID uuid.UUID, limit, offset int) ([]models.Product, int64, error) {
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM products WHERE org_id = $1`, orgID).Scan(&total)

	query := `
		SELECT id, org_id, sku, barcode, name, description, category_id, brand,
			unit_of_measure, is_weighted, is_taxable, is_active, created_at, updated_at
		FROM products WHERE org_id = $1
		ORDER BY name LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, orgID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID, &p.OrgID, &p.SKU, &p.Barcode, &p.Name, &p.Description,
			&p.CategoryID, &p.Brand, &p.UnitOfMeasure, &p.IsWeighted,
			&p.IsTaxable, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *ProductRepository) Search(ctx context.Context, orgID uuid.UUID, q string, limit int) ([]models.Product, error) {
	query := `
		SELECT id, org_id, sku, barcode, name, brand, unit_of_measure, is_active, created_at
		FROM products
		WHERE org_id = $1 AND is_active = true
			AND (name ILIKE '%' || $2 || '%' OR sku ILIKE '%' || $2 || '%' OR barcode = $2)
		ORDER BY name LIMIT $3`

	rows, err := r.pool.Query(ctx, query, orgID, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.OrgID, &p.SKU, &p.Barcode, &p.Name, &p.Brand,
			&p.UnitOfMeasure, &p.IsActive, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) Update(ctx context.Context, id uuid.UUID, p *models.Product) error {
	query := `
		UPDATE products SET
			name = $1, description = $2, barcode = $3, brand = $4, manufacturer = $5,
			unit_of_measure = $6, weight_grams = $7, is_weighted = $8, is_taxable = $9,
			tax_category = $10, is_active = $11, is_age_restricted = $12, min_age = $13,
			image_url = $14, updated_at = $15
		WHERE id = $16`

	_, err := r.pool.Exec(ctx, query,
		p.Name, p.Description, p.Barcode, p.Brand, p.Manufacturer,
		p.UnitOfMeasure, p.WeightGrams, p.IsWeighted, p.IsTaxable,
		p.TaxCategory, p.IsActive, p.IsAgeRestricted, p.MinAge,
		p.ImageURL, time.Now().UTC(), id,
	)
	return err
}
