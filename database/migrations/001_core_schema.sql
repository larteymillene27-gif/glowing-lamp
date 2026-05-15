-- RetailPOS Enterprise Platform - Core Database Schema
-- PostgreSQL 15+
-- Supports: Multi-store, multi-warehouse, multi-currency operations

-- ============================================================
-- EXTENSIONS
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "btree_gist";

-- ============================================================
-- ENUMS
-- ============================================================
CREATE TYPE store_status AS ENUM ('active', 'inactive', 'maintenance', 'closed');
CREATE TYPE user_role AS ENUM ('super_admin', 'regional_manager', 'store_manager', 'assistant_manager', 'cashier', 'inventory_clerk', 'warehouse_staff', 'accountant', 'auditor');
CREATE TYPE transaction_status AS ENUM ('in_progress', 'completed', 'voided', 'suspended', 'refunded', 'partially_refunded');
CREATE TYPE payment_method AS ENUM ('cash', 'credit_card', 'debit_card', 'nfc', 'gift_card', 'loyalty_points', 'store_credit', 'check', 'ebt');
CREATE TYPE payment_status AS ENUM ('pending', 'authorized', 'captured', 'declined', 'refunded', 'voided');
CREATE TYPE inventory_movement_type AS ENUM ('purchase_receive', 'sale', 'return', 'transfer_in', 'transfer_out', 'adjustment_add', 'adjustment_remove', 'damaged', 'expired', 'shrinkage');
CREATE TYPE order_status AS ENUM ('draft', 'submitted', 'approved', 'partially_received', 'received', 'cancelled');
CREATE TYPE promotion_type AS ENUM ('percentage_off', 'fixed_amount_off', 'buy_x_get_y', 'bundle', 'happy_hour', 'loyalty_multiplier', 'coupon', 'markdown');
CREATE TYPE loyalty_tier AS ENUM ('bronze', 'silver', 'gold', 'platinum', 'diamond');
CREATE TYPE account_type AS ENUM ('asset', 'liability', 'equity', 'revenue', 'expense');
CREATE TYPE journal_status AS ENUM ('draft', 'posted', 'reversed');
CREATE TYPE shift_status AS ENUM ('open', 'closed', 'balanced', 'discrepancy');
CREATE TYPE warehouse_type AS ENUM ('central', 'regional', 'store', 'distribution_center');
CREATE TYPE transfer_status AS ENUM ('requested', 'approved', 'in_transit', 'received', 'cancelled');

-- ============================================================
-- ORGANIZATIONS & STORES
-- ============================================================
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    legal_name VARCHAR(255),
    tax_id VARCHAR(100),
    currency_code CHAR(3) DEFAULT 'USD',
    country_code CHAR(2) DEFAULT 'US',
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE regions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    name VARCHAR(255) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    timezone VARCHAR(100) DEFAULT 'UTC',
    currency_code CHAR(3) DEFAULT 'USD',
    tax_config JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE stores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    region_id UUID REFERENCES regions(id),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    address_line1 VARCHAR(255),
    address_line2 VARCHAR(255),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country_code CHAR(2) DEFAULT 'US',
    phone VARCHAR(50),
    email VARCHAR(255),
    timezone VARCHAR(100) DEFAULT 'UTC',
    status store_status DEFAULT 'active',
    settings JSONB DEFAULT '{}',
    latitude DECIMAL(10, 7),
    longitude DECIMAL(10, 7),
    opened_at DATE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_stores_org ON stores(org_id);
CREATE INDEX idx_stores_region ON stores(region_id);
CREATE INDEX idx_stores_status ON stores(status);

-- ============================================================
-- USERS & AUTHENTICATION
-- ============================================================
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    employee_id VARCHAR(50),
    email VARCHAR(255) UNIQUE,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    role user_role NOT NULL,
    store_id UUID REFERENCES stores(id),
    phone VARCHAR(50),
    is_active BOOLEAN DEFAULT TRUE,
    mfa_enabled BOOLEAN DEFAULT FALSE,
    mfa_secret VARCHAR(255),
    last_login_at TIMESTAMPTZ,
    password_changed_at TIMESTAMPTZ DEFAULT NOW(),
    failed_login_attempts INT DEFAULT 0,
    locked_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_users_org ON users(org_id);
CREATE INDEX idx_users_store ON users(store_id);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_email ON users(email);

CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    module VARCHAR(100) NOT NULL
);

CREATE TABLE role_permissions (
    role user_role NOT NULL,
    permission_id UUID NOT NULL REFERENCES permissions(id),
    PRIMARY KEY (role, permission_id)
);

CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    token_hash VARCHAR(255) NOT NULL,
    device_info JSONB,
    ip_address INET,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_user_sessions_user ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_expires ON user_sessions(expires_at);

-- ============================================================
-- PRODUCT CATALOG
-- ============================================================
CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    parent_id UUID REFERENCES categories(id),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    description TEXT,
    image_url VARCHAR(500),
    sort_order INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(org_id, slug)
);

CREATE INDEX idx_categories_parent ON categories(parent_id);
CREATE INDEX idx_categories_org ON categories(org_id);

CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    sku VARCHAR(100) NOT NULL,
    barcode VARCHAR(100),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    category_id UUID REFERENCES categories(id),
    brand VARCHAR(255),
    manufacturer VARCHAR(255),
    unit_of_measure VARCHAR(50) DEFAULT 'each',
    weight_grams DECIMAL(10, 2),
    is_weighted BOOLEAN DEFAULT FALSE,
    is_taxable BOOLEAN DEFAULT TRUE,
    tax_category VARCHAR(100) DEFAULT 'standard',
    is_active BOOLEAN DEFAULT TRUE,
    is_age_restricted BOOLEAN DEFAULT FALSE,
    min_age INT,
    image_url VARCHAR(500),
    attributes JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(org_id, sku)
);

CREATE INDEX idx_products_org ON products(org_id);
CREATE INDEX idx_products_barcode ON products(barcode);
CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_sku ON products(org_id, sku);
CREATE INDEX idx_products_name_trgm ON products USING gin(name gin_trgm_ops);

CREATE TABLE product_prices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    store_id UUID REFERENCES stores(id),
    region_id UUID REFERENCES regions(id),
    price DECIMAL(12, 4) NOT NULL,
    cost DECIMAL(12, 4),
    compare_at_price DECIMAL(12, 4),
    currency_code CHAR(3) DEFAULT 'USD',
    tax_inclusive BOOLEAN DEFAULT FALSE,
    effective_from TIMESTAMPTZ DEFAULT NOW(),
    effective_to TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT chk_price_scope CHECK (
        (store_id IS NOT NULL AND region_id IS NULL) OR
        (store_id IS NULL AND region_id IS NOT NULL) OR
        (store_id IS NULL AND region_id IS NULL)
    )
);

CREATE INDEX idx_product_prices_product ON product_prices(product_id);
CREATE INDEX idx_product_prices_store ON product_prices(store_id);
CREATE INDEX idx_product_prices_effective ON product_prices(effective_from, effective_to);

-- ============================================================
-- INVENTORY
-- ============================================================
CREATE TABLE warehouses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    store_id UUID REFERENCES stores(id),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    warehouse_type warehouse_type NOT NULL,
    address_line1 VARCHAR(255),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country_code CHAR(2) DEFAULT 'US',
    capacity_pallets INT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE inventory (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    quantity_on_hand DECIMAL(12, 3) DEFAULT 0,
    quantity_reserved DECIMAL(12, 3) DEFAULT 0,
    quantity_on_order DECIMAL(12, 3) DEFAULT 0,
    reorder_point DECIMAL(12, 3),
    reorder_quantity DECIMAL(12, 3),
    max_stock_level DECIMAL(12, 3),
    last_counted_at TIMESTAMPTZ,
    last_received_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(product_id, warehouse_id)
);

CREATE INDEX idx_inventory_product ON inventory(product_id);
CREATE INDEX idx_inventory_warehouse ON inventory(warehouse_id);
CREATE INDEX idx_inventory_low_stock ON inventory(quantity_on_hand) WHERE quantity_on_hand <= reorder_point;

CREATE TABLE inventory_batches (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    batch_number VARCHAR(100) NOT NULL,
    lot_number VARCHAR(100),
    quantity DECIMAL(12, 3) NOT NULL,
    manufactured_at DATE,
    expires_at DATE,
    received_at TIMESTAMPTZ DEFAULT NOW(),
    cost_per_unit DECIMAL(12, 4),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_inventory_batches_product ON inventory_batches(product_id);
CREATE INDEX idx_inventory_batches_expiry ON inventory_batches(expires_at);
CREATE INDEX idx_inventory_batches_warehouse ON inventory_batches(warehouse_id);

CREATE TABLE inventory_movements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id UUID NOT NULL REFERENCES products(id),
    warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    movement_type inventory_movement_type NOT NULL,
    quantity DECIMAL(12, 3) NOT NULL,
    reference_type VARCHAR(50),
    reference_id UUID,
    batch_id UUID REFERENCES inventory_batches(id),
    notes TEXT,
    performed_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_inv_movements_product ON inventory_movements(product_id);
CREATE INDEX idx_inv_movements_warehouse ON inventory_movements(warehouse_id);
CREATE INDEX idx_inv_movements_created ON inventory_movements(created_at);
CREATE INDEX idx_inv_movements_type ON inventory_movements(movement_type);

-- ============================================================
-- SUPPLIERS & PURCHASE ORDERS
-- ============================================================
CREATE TABLE suppliers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255),
    email VARCHAR(255),
    phone VARCHAR(50),
    address_line1 VARCHAR(255),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country_code CHAR(2),
    payment_terms INT DEFAULT 30,
    lead_time_days INT DEFAULT 7,
    rating DECIMAL(3, 2),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE purchase_orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    order_number VARCHAR(50) UNIQUE NOT NULL,
    supplier_id UUID NOT NULL REFERENCES suppliers(id),
    warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    status order_status DEFAULT 'draft',
    subtotal DECIMAL(14, 4) DEFAULT 0,
    tax_amount DECIMAL(14, 4) DEFAULT 0,
    shipping_cost DECIMAL(14, 4) DEFAULT 0,
    total DECIMAL(14, 4) DEFAULT 0,
    currency_code CHAR(3) DEFAULT 'USD',
    expected_delivery DATE,
    notes TEXT,
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE purchase_order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    purchase_order_id UUID NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id),
    quantity_ordered DECIMAL(12, 3) NOT NULL,
    quantity_received DECIMAL(12, 3) DEFAULT 0,
    unit_cost DECIMAL(12, 4) NOT NULL,
    total_cost DECIMAL(14, 4) NOT NULL,
    notes TEXT
);

CREATE INDEX idx_po_items_order ON purchase_order_items(purchase_order_id);

-- ============================================================
-- STOCK TRANSFERS
-- ============================================================
CREATE TABLE stock_transfers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    transfer_number VARCHAR(50) UNIQUE NOT NULL,
    from_warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    to_warehouse_id UUID NOT NULL REFERENCES warehouses(id),
    status transfer_status DEFAULT 'requested',
    notes TEXT,
    requested_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    shipped_at TIMESTAMPTZ,
    received_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE stock_transfer_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transfer_id UUID NOT NULL REFERENCES stock_transfers(id) ON DELETE CASCADE,
    product_id UUID NOT NULL REFERENCES products(id),
    quantity_requested DECIMAL(12, 3) NOT NULL,
    quantity_shipped DECIMAL(12, 3) DEFAULT 0,
    quantity_received DECIMAL(12, 3) DEFAULT 0,
    batch_id UUID REFERENCES inventory_batches(id)
);

-- ============================================================
-- POS TRANSACTIONS
-- ============================================================
CREATE TABLE pos_registers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    store_id UUID NOT NULL REFERENCES stores(id),
    register_number INT NOT NULL,
    name VARCHAR(100),
    is_self_checkout BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    hardware_config JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(store_id, register_number)
);

CREATE TABLE cashier_shifts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    register_id UUID NOT NULL REFERENCES pos_registers(id),
    cashier_id UUID NOT NULL REFERENCES users(id),
    store_id UUID NOT NULL REFERENCES stores(id),
    status shift_status DEFAULT 'open',
    opening_amount DECIMAL(12, 2) NOT NULL,
    closing_amount DECIMAL(12, 2),
    expected_amount DECIMAL(12, 2),
    cash_drops_total DECIMAL(12, 2) DEFAULT 0,
    discrepancy DECIMAL(12, 2),
    opened_at TIMESTAMPTZ DEFAULT NOW(),
    closed_at TIMESTAMPTZ,
    notes TEXT
);

CREATE INDEX idx_cashier_shifts_register ON cashier_shifts(register_id);
CREATE INDEX idx_cashier_shifts_cashier ON cashier_shifts(cashier_id);
CREATE INDEX idx_cashier_shifts_store ON cashier_shifts(store_id);

CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    store_id UUID NOT NULL REFERENCES stores(id),
    register_id UUID NOT NULL REFERENCES pos_registers(id),
    shift_id UUID NOT NULL REFERENCES cashier_shifts(id),
    cashier_id UUID NOT NULL REFERENCES users(id),
    customer_id UUID,
    transaction_number VARCHAR(50) UNIQUE NOT NULL,
    status transaction_status DEFAULT 'in_progress',
    subtotal DECIMAL(14, 4) DEFAULT 0,
    tax_total DECIMAL(14, 4) DEFAULT 0,
    discount_total DECIMAL(14, 4) DEFAULT 0,
    total DECIMAL(14, 4) DEFAULT 0,
    currency_code CHAR(3) DEFAULT 'USD',
    items_count INT DEFAULT 0,
    loyalty_points_earned INT DEFAULT 0,
    loyalty_points_redeemed INT DEFAULT 0,
    is_return BOOLEAN DEFAULT FALSE,
    original_transaction_id UUID REFERENCES transactions(id),
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
) PARTITION BY RANGE (created_at);

CREATE TABLE transactions_current PARTITION OF transactions
    FOR VALUES FROM ('2024-01-01') TO ('2030-01-01');

CREATE INDEX idx_transactions_store ON transactions(store_id);
CREATE INDEX idx_transactions_register ON transactions(register_id);
CREATE INDEX idx_transactions_cashier ON transactions(cashier_id);
CREATE INDEX idx_transactions_customer ON transactions(customer_id);
CREATE INDEX idx_transactions_number ON transactions(transaction_number);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created ON transactions(created_at);

CREATE TABLE transaction_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL,
    product_id UUID NOT NULL REFERENCES products(id),
    sku VARCHAR(100) NOT NULL,
    name VARCHAR(255) NOT NULL,
    quantity DECIMAL(12, 3) NOT NULL,
    unit_price DECIMAL(12, 4) NOT NULL,
    discount_amount DECIMAL(12, 4) DEFAULT 0,
    tax_amount DECIMAL(12, 4) DEFAULT 0,
    tax_rate DECIMAL(6, 4) DEFAULT 0,
    total DECIMAL(14, 4) NOT NULL,
    is_weighted BOOLEAN DEFAULT FALSE,
    is_voided BOOLEAN DEFAULT FALSE,
    voided_by UUID REFERENCES users(id),
    voided_reason TEXT,
    promotion_id UUID,
    batch_id UUID REFERENCES inventory_batches(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_trans_items_transaction ON transaction_items(transaction_id);
CREATE INDEX idx_trans_items_product ON transaction_items(product_id);

CREATE TABLE transaction_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL,
    payment_method payment_method NOT NULL,
    amount DECIMAL(14, 4) NOT NULL,
    tendered DECIMAL(14, 4),
    change_amount DECIMAL(14, 4) DEFAULT 0,
    status payment_status DEFAULT 'pending',
    reference_number VARCHAR(255),
    card_last_four VARCHAR(4),
    card_brand VARCHAR(50),
    authorization_code VARCHAR(100),
    processor_response JSONB,
    gift_card_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_trans_payments_transaction ON transaction_payments(transaction_id);

CREATE TABLE cash_drops (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    shift_id UUID NOT NULL REFERENCES cashier_shifts(id),
    amount DECIMAL(12, 2) NOT NULL,
    performed_by UUID NOT NULL REFERENCES users(id),
    verified_by UUID REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- PROMOTIONS & PRICING
-- ============================================================
CREATE TABLE promotions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    promotion_type promotion_type NOT NULL,
    rules JSONB NOT NULL,
    discount_value DECIMAL(12, 4),
    max_discount DECIMAL(12, 4),
    min_purchase DECIMAL(12, 4),
    max_uses INT,
    current_uses INT DEFAULT 0,
    max_uses_per_customer INT,
    store_ids UUID[],
    region_ids UUID[],
    product_ids UUID[],
    category_ids UUID[],
    is_active BOOLEAN DEFAULT TRUE,
    is_combinable BOOLEAN DEFAULT FALSE,
    priority INT DEFAULT 0,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_promotions_org ON promotions(org_id);
CREATE INDEX idx_promotions_active ON promotions(is_active, starts_at, ends_at);
CREATE INDEX idx_promotions_type ON promotions(promotion_type);

CREATE TABLE coupons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    promotion_id UUID NOT NULL REFERENCES promotions(id),
    code VARCHAR(50) UNIQUE NOT NULL,
    max_uses INT DEFAULT 1,
    current_uses INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_coupons_code ON coupons(code);

-- ============================================================
-- CUSTOMERS & LOYALTY
-- ============================================================
CREATE TABLE customers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    member_number VARCHAR(50) UNIQUE,
    email VARCHAR(255),
    phone VARCHAR(50),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    date_of_birth DATE,
    gender VARCHAR(20),
    address_line1 VARCHAR(255),
    city VARCHAR(100),
    state VARCHAR(100),
    postal_code VARCHAR(20),
    country_code CHAR(2),
    loyalty_tier loyalty_tier DEFAULT 'bronze',
    loyalty_points INT DEFAULT 0,
    lifetime_points INT DEFAULT 0,
    cashback_balance DECIMAL(12, 2) DEFAULT 0,
    total_spent DECIMAL(14, 2) DEFAULT 0,
    visit_count INT DEFAULT 0,
    last_visit_at TIMESTAMPTZ,
    preferences JSONB DEFAULT '{}',
    marketing_consent BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_customers_org ON customers(org_id);
CREATE INDEX idx_customers_member ON customers(member_number);
CREATE INDEX idx_customers_email ON customers(email);
CREATE INDEX idx_customers_phone ON customers(phone);
CREATE INDEX idx_customers_tier ON customers(loyalty_tier);

CREATE TABLE loyalty_transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_id UUID NOT NULL REFERENCES customers(id),
    transaction_id UUID,
    points_earned INT DEFAULT 0,
    points_redeemed INT DEFAULT 0,
    cashback_earned DECIMAL(12, 2) DEFAULT 0,
    cashback_redeemed DECIMAL(12, 2) DEFAULT 0,
    description VARCHAR(255),
    reference_type VARCHAR(50),
    reference_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_loyalty_trans_customer ON loyalty_transactions(customer_id);
CREATE INDEX idx_loyalty_trans_created ON loyalty_transactions(created_at);

-- ============================================================
-- FINANCIAL & ACCOUNTING
-- ============================================================
CREATE TABLE chart_of_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    account_number VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    account_type account_type NOT NULL,
    parent_id UUID REFERENCES chart_of_accounts(id),
    is_active BOOLEAN DEFAULT TRUE,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE journal_entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    entry_number VARCHAR(50) UNIQUE NOT NULL,
    store_id UUID REFERENCES stores(id),
    status journal_status DEFAULT 'draft',
    description TEXT NOT NULL,
    reference_type VARCHAR(50),
    reference_id UUID,
    total_debit DECIMAL(14, 4) NOT NULL,
    total_credit DECIMAL(14, 4) NOT NULL,
    currency_code CHAR(3) DEFAULT 'USD',
    posted_by UUID REFERENCES users(id),
    posted_at TIMESTAMPTZ,
    reversed_by UUID REFERENCES users(id),
    reversed_at TIMESTAMPTZ,
    reversal_of UUID REFERENCES journal_entries(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT chk_balanced CHECK (total_debit = total_credit)
);

CREATE INDEX idx_journal_entries_org ON journal_entries(org_id);
CREATE INDEX idx_journal_entries_store ON journal_entries(store_id);
CREATE INDEX idx_journal_entries_posted ON journal_entries(posted_at);

CREATE TABLE journal_entry_lines (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    journal_entry_id UUID NOT NULL REFERENCES journal_entries(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES chart_of_accounts(id),
    debit_amount DECIMAL(14, 4) DEFAULT 0,
    credit_amount DECIMAL(14, 4) DEFAULT 0,
    description TEXT,
    CONSTRAINT chk_single_sided CHECK (
        (debit_amount > 0 AND credit_amount = 0) OR
        (debit_amount = 0 AND credit_amount > 0)
    )
);

CREATE INDEX idx_jel_journal ON journal_entry_lines(journal_entry_id);
CREATE INDEX idx_jel_account ON journal_entry_lines(account_id);

CREATE TABLE daily_reconciliation (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    store_id UUID NOT NULL REFERENCES stores(id),
    reconciliation_date DATE NOT NULL,
    total_sales DECIMAL(14, 4) DEFAULT 0,
    total_refunds DECIMAL(14, 4) DEFAULT 0,
    total_cash DECIMAL(14, 4) DEFAULT 0,
    total_card DECIMAL(14, 4) DEFAULT 0,
    total_other DECIMAL(14, 4) DEFAULT 0,
    expected_cash DECIMAL(14, 4) DEFAULT 0,
    actual_cash DECIMAL(14, 4),
    discrepancy DECIMAL(14, 4),
    transaction_count INT DEFAULT 0,
    is_balanced BOOLEAN,
    balanced_by UUID REFERENCES users(id),
    balanced_at TIMESTAMPTZ,
    notes TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(store_id, reconciliation_date)
);

-- ============================================================
-- TAX CONFIGURATION
-- ============================================================
CREATE TABLE tax_rates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID NOT NULL REFERENCES organizations(id),
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) NOT NULL,
    rate DECIMAL(6, 4) NOT NULL,
    tax_category VARCHAR(100) DEFAULT 'standard',
    country_code CHAR(2),
    state VARCHAR(100),
    city VARCHAR(100),
    postal_code VARCHAR(20),
    is_compound BOOLEAN DEFAULT FALSE,
    priority INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    effective_from DATE NOT NULL,
    effective_to DATE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_tax_rates_org ON tax_rates(org_id);
CREATE INDEX idx_tax_rates_location ON tax_rates(country_code, state, city);

-- ============================================================
-- AUDIT LOG (IMMUTABLE)
-- ============================================================
CREATE TABLE audit_log (
    id BIGSERIAL PRIMARY KEY,
    org_id UUID NOT NULL,
    user_id UUID,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(100) NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    store_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
) PARTITION BY RANGE (created_at);

CREATE TABLE audit_log_current PARTITION OF audit_log
    FOR VALUES FROM ('2024-01-01') TO ('2030-01-01');

CREATE INDEX idx_audit_log_org ON audit_log(org_id);
CREATE INDEX idx_audit_log_user ON audit_log(user_id);
CREATE INDEX idx_audit_log_entity ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_log_created ON audit_log(created_at);
CREATE INDEX idx_audit_log_action ON audit_log(action);

-- Prevent deletion/updates on audit log
CREATE OR REPLACE FUNCTION prevent_audit_modification()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Audit log entries cannot be modified or deleted';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_log_immutable
    BEFORE UPDATE OR DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_modification();

-- ============================================================
-- UPDATED_AT TRIGGER
-- ============================================================
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_organizations_updated AT BEFORE UPDATE ON organizations FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_stores_updated_at BEFORE UPDATE ON stores FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_products_updated_at BEFORE UPDATE ON products FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_inventory_updated_at BEFORE UPDATE ON inventory FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_suppliers_updated_at BEFORE UPDATE ON suppliers FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_customers_updated_at BEFORE UPDATE ON customers FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_purchase_orders_updated_at BEFORE UPDATE ON purchase_orders FOR EACH ROW EXECUTE FUNCTION update_updated_at();
CREATE TRIGGER trg_promotions_updated_at BEFORE UPDATE ON promotions FOR EACH ROW EXECUTE FUNCTION update_updated_at();
