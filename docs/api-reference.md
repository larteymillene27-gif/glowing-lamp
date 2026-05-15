# RetailPOS API Reference

## Base URL
```
Production: https://api.retailpos.com/api/v1
Development: http://localhost:8000/api/v1
```

## Authentication
All protected endpoints require a JWT Bearer token:
```
Authorization: Bearer <token>
```

---

## Auth Service (port 8085)

### POST /api/v1/auth/login
Authenticate user and receive JWT token.
```json
Request:
{ "username": "cashier1", "password": "password123" }

Response:
{
  "data": {
    "token": "eyJhbGc...",
    "expires_at": 1700000000,
    "user": { "id": "uuid", "username": "cashier1", "role": "cashier" }
  }
}
```

### POST /api/v1/auth/register
Register a new user.
```json
Request:
{
  "org_id": "uuid",
  "email": "user@store.com",
  "username": "newuser",
  "password": "securepassword",
  "first_name": "John",
  "last_name": "Doe",
  "role": "cashier",
  "store_id": "uuid"
}
```

### GET /api/v1/auth/me (Protected)
Get current authenticated user profile.

### PUT /api/v1/auth/password (Protected)
Change password.
```json
Request:
{ "current_password": "old", "new_password": "new" }
```

### GET /api/v1/auth/users (Protected - Admin)
List all users with pagination.

### PUT /api/v1/auth/users/{id}/role (Protected - Admin)
Update user role.

---

## POS Service (port 8080)

### POST /api/v1/transactions
Create a new transaction.
```json
Request:
{ "store_id": "uuid", "register_id": "uuid", "shift_id": "uuid" }

Response: Transaction object with generated transaction_number
```

### GET /api/v1/transactions/{id}
Get transaction with items and payments.

### GET /api/v1/transactions?store_id=uuid&page=1&per_page=20
List transactions for a store.

### POST /api/v1/transactions/{id}/items
Add item to transaction.
```json
Request:
{
  "product_id": "uuid",
  "sku": "PRD-001",
  "name": "Whole Milk",
  "quantity": 2,
  "unit_price": 4.99,
  "tax_rate": 0.0,
  "is_weighted": false
}
```

### DELETE /api/v1/transactions/{id}/items/{itemId}
Void an item from transaction.

### POST /api/v1/transactions/{id}/payments
Add payment.
```json
Request:
{ "payment_method": "cash", "amount": 50.00, "tendered": 50.00 }
```

### POST /api/v1/transactions/{id}/complete
Complete the transaction.

### POST /api/v1/transactions/{id}/void
Void the entire transaction.

### POST /api/v1/transactions/{id}/suspend
Suspend transaction for later.

### POST /api/v1/transactions/{id}/resume
Resume a suspended transaction.

### POST /api/v1/transactions/{id}/refund
Refund a completed transaction.
```json
Request:
{ "reason": "Customer return", "items": [{ "item_id": "uuid", "quantity": 1 }] }
```

### GET /api/v1/transactions/{id}/receipt
Get formatted receipt data.

### POST /api/v1/shifts/open
Open a new cashier shift.
```json
Request:
{ "register_id": "uuid", "store_id": "uuid", "opening_amount": 200.00 }
```

### POST /api/v1/shifts/{id}/close
Close a shift.
```json
Request:
{ "closing_amount": 1500.00, "notes": "End of day" }
```

### GET /api/v1/shifts/{id}/summary
Get shift summary with all totals.

### POST /api/v1/shifts/{id}/cash-drop
Record a cash drop.
```json
Request:
{ "amount": 500.00, "notes": "Midday drop" }
```

### GET /api/v1/registers?store_id=uuid
List registers for a store.

### POST /api/v1/registers
Create a new register.

---

## Inventory Service (port 8081)

### GET /api/v1/products?page=1&per_page=20
List products with pagination.

### POST /api/v1/products
Create a new product.
```json
Request:
{
  "sku": "PRD-100",
  "barcode": "1234567890123",
  "name": "New Product",
  "unit_of_measure": "each",
  "is_taxable": true,
  "price": 9.99
}
```

### GET /api/v1/products/{id}
Get product details.

### PUT /api/v1/products/{id}
Update product.

### GET /api/v1/products/search?q=milk
Search products by name, SKU, or barcode.

### GET /api/v1/products/barcode/{barcode}
Lookup product by barcode.

### GET /api/v1/inventory?warehouse_id=uuid
Get inventory levels for a warehouse.

### POST /api/v1/inventory/adjust
Adjust stock levels.
```json
Request:
{
  "product_id": "uuid",
  "warehouse_id": "uuid",
  "quantity": 50,
  "movement_type": "received",
  "reason": "PO-12345 delivery"
}
```

### GET /api/v1/inventory/movements?warehouse_id=uuid
Get inventory movement history.

### GET /api/v1/inventory/low-stock?warehouse_id=uuid
Get products below reorder point.

### GET /api/v1/inventory/expiring?warehouse_id=uuid&days=30
Get batches expiring within N days.

### POST /api/v1/inventory/count
Submit stock count.

### POST /api/v1/purchase-orders
Create purchase order.

### GET /api/v1/purchase-orders/{id}
Get purchase order with items.

### POST /api/v1/purchase-orders/{id}/approve
Approve purchase order.

### POST /api/v1/purchase-orders/{id}/receive
Receive goods against PO.

### POST /api/v1/purchase-orders/{id}/cancel
Cancel purchase order.

---

## Customer Service (port 8082)

### GET /api/v1/customers?page=1&per_page=20
List customers.

### POST /api/v1/customers
Create customer.
```json
Request:
{
  "first_name": "Jane",
  "last_name": "Smith",
  "email": "jane@email.com",
  "phone": "555-0100",
  "marketing_consent": true
}
```

### GET /api/v1/customers/{id}
Get customer profile.

### GET /api/v1/customers/search?q=jane
Search customers.

### GET /api/v1/customers/member/{number}
Lookup by member number.

### GET /api/v1/loyalty/{customerId}/balance
Get loyalty points balance.

### POST /api/v1/loyalty/{customerId}/earn
Earn loyalty points.
```json
Request:
{ "points": 100, "cashback": 2.50, "description": "Purchase TXN-001" }
```

### POST /api/v1/loyalty/{customerId}/redeem
Redeem loyalty points.

### GET /api/v1/loyalty/{customerId}/history
Get loyalty transaction history.

---

## Pricing Service (port 8084)

### GET /api/v1/prices/product/{productId}
Get current price for a product.

### PUT /api/v1/prices/product/{productId}
Update product price.

### POST /api/v1/prices/bulk-update
Bulk update prices.

### GET /api/v1/promotions
List active promotions.

### POST /api/v1/promotions
Create promotion.

### POST /api/v1/coupons/validate
Validate a coupon code.

### GET /api/v1/tax/rates
Get tax rates.

### POST /api/v1/tax/calculate
Calculate tax for items.

---

## Financial Service (port 8083)

### GET /api/v1/accounts
List chart of accounts.

### POST /api/v1/journal-entries
Create journal entry.

### POST /api/v1/journal-entries/{id}/post
Post journal entry.

### POST /api/v1/journal-entries/{id}/reverse
Reverse journal entry.

### GET /api/v1/reconciliation/daily
Get daily reconciliation data.

### GET /api/v1/reports/pnl
Get profit & loss report.

### GET /api/v1/reports/balance-sheet
Get balance sheet.

### GET /api/v1/reports/tax-summary
Get tax summary report.

---

## Common Response Format

### Success
```json
{ "success": true, "data": { ... } }
```

### Error
```json
{ "success": false, "error": { "code": "NOT_FOUND", "message": "Resource not found" } }
```

### Paginated
```json
{
  "success": true,
  "data": [...],
  "meta": { "page": 1, "per_page": 20, "total": 150, "total_pages": 8 }
}
```

## Error Codes
| Code | Description |
|------|-------------|
| INVALID_REQUEST | Malformed request body |
| INVALID_ID | Invalid UUID format |
| NOT_FOUND | Resource not found |
| AUTH_FAILED | Authentication failed |
| FORBIDDEN | Insufficient permissions |
| INTERNAL | Internal server error |
