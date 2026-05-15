export interface Store {
  id: string;
  org_id: string;
  code: string;
  name: string;
  address_line1: string;
  city: string;
  state: string;
  status: "active" | "inactive" | "maintenance" | "closed";
}

export interface User {
  id: string;
  org_id: string;
  email: string;
  username: string;
  first_name: string;
  last_name: string;
  role: string;
  store_id?: string;
  is_active: boolean;
}

export interface Product {
  id: string;
  sku: string;
  barcode?: string;
  name: string;
  description?: string;
  category_id?: string;
  brand?: string;
  unit_of_measure: string;
  is_weighted: boolean;
  is_taxable: boolean;
  is_active: boolean;
  price?: number;
  cost?: number;
  image_url?: string;
}

export interface Transaction {
  id: string;
  store_id: string;
  register_id: string;
  shift_id: string;
  cashier_id: string;
  customer_id?: string;
  transaction_number: string;
  status: "in_progress" | "completed" | "voided" | "suspended" | "refunded";
  subtotal: number;
  tax_total: number;
  discount_total: number;
  total: number;
  items_count: number;
  items: TransactionItem[];
  payments: Payment[];
  completed_at?: string;
  created_at: string;
}

export interface TransactionItem {
  id: string;
  product_id: string;
  sku: string;
  name: string;
  quantity: number;
  unit_price: number;
  discount_amount: number;
  tax_amount: number;
  total: number;
  is_weighted: boolean;
  is_voided: boolean;
}

export interface Payment {
  id: string;
  payment_method: string;
  amount: number;
  tendered: number;
  change_amount: number;
  status: string;
  card_last_four?: string;
  card_brand?: string;
}

export interface Customer {
  id: string;
  member_number: string;
  email?: string;
  phone?: string;
  first_name: string;
  last_name: string;
  loyalty_tier: string;
  loyalty_points: number;
  cashback_balance: number;
  total_spent: number;
  visit_count: number;
}

export interface CashierShift {
  id: string;
  register_id: string;
  cashier_id: string;
  store_id: string;
  status: "open" | "closed" | "balanced";
  opening_amount: number;
  closing_amount?: number;
  cash_drops_total: number;
  opened_at: string;
  closed_at?: string;
}

export interface Inventory {
  id: string;
  product_id: string;
  warehouse_id: string;
  quantity_on_hand: number;
  quantity_reserved: number;
  quantity_on_order: number;
  reorder_point: number;
  product_name?: string;
  sku?: string;
}

export interface Supplier {
  id: string;
  code: string;
  name: string;
  contact_name?: string;
  email?: string;
  phone?: string;
  payment_terms: number;
  lead_time_days: number;
  is_active: boolean;
}

export interface PurchaseOrder {
  id: string;
  order_number: string;
  supplier_id: string;
  warehouse_id: string;
  status: string;
  total: number;
  supplier_name?: string;
  created_at: string;
}

export interface DashboardStats {
  total_sales: number;
  total_transactions: number;
  avg_basket_size: number;
  items_sold: number;
  top_products: { name: string; quantity: number; revenue: number }[];
  hourly_sales: { hour: string; amount: number }[];
  payment_breakdown: { method: string; amount: number; count: number }[];
}

export interface APIResponse<T> {
  success: boolean;
  data: T;
  error?: { code: string; message: string };
  meta?: { page: number; per_page: number; total: number; total_pages: number };
}
