"use client";

import { useState } from "react";
import {
  Search,
  Plus,
  Minus,
  Trash2,
  CreditCard,
  Banknote,
  Smartphone,
  Gift,
  User,
  Pause,
  XCircle,
  Receipt,
  RotateCcw,
} from "lucide-react";
import { cn, formatCurrency, generateId } from "@/lib/utils";
import type { TransactionItem } from "@/types";

interface CartItem extends TransactionItem {
  id: string;
}

export default function POSPage() {
  const [cart, setCart] = useState<CartItem[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [paymentMode, setPaymentMode] = useState(false);
  const [tenderedAmount, setTenderedAmount] = useState("");

  const sampleProducts = [
    { sku: "PRD-001", name: "Whole Milk 1 Gallon", price: 4.99, tax: 0 },
    { sku: "PRD-002", name: "White Bread Loaf", price: 3.49, tax: 0 },
    { sku: "PRD-003", name: "Banana (per lb)", price: 0.69, tax: 0 },
    { sku: "PRD-004", name: "Chicken Breast (per lb)", price: 6.99, tax: 0 },
    { sku: "PRD-005", name: "Coca-Cola 2L", price: 2.49, tax: 0.07 },
    { sku: "PRD-006", name: "Organic Eggs Dozen", price: 5.99, tax: 0 },
    { sku: "PRD-007", name: "Cheddar Cheese Block", price: 4.49, tax: 0 },
    { sku: "PRD-008", name: "Paper Towels 6-Pack", price: 8.99, tax: 0.07 },
    { sku: "PRD-009", name: "Ground Coffee 12oz", price: 9.99, tax: 0 },
    { sku: "PRD-010", name: "Orange Juice 64oz", price: 4.29, tax: 0 },
    { sku: "PRD-011", name: "Pasta Spaghetti 16oz", price: 1.79, tax: 0 },
    { sku: "PRD-012", name: "Tomato Sauce 24oz", price: 2.99, tax: 0 },
  ];

  const filtered = sampleProducts.filter(
    (p) =>
      p.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      p.sku.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const addToCart = (product: (typeof sampleProducts)[0]) => {
    const existing = cart.find((i) => i.sku === product.sku && !i.is_voided);
    if (existing) {
      setCart(
        cart.map((i) =>
          i.id === existing.id
            ? {
                ...i,
                quantity: i.quantity + 1,
                total: (i.quantity + 1) * i.unit_price,
                tax_amount: (i.quantity + 1) * i.unit_price * product.tax,
              }
            : i
        )
      );
    } else {
      const taxAmount = product.price * product.tax;
      setCart([
        ...cart,
        {
          id: generateId(),
          product_id: generateId(),
          sku: product.sku,
          name: product.name,
          quantity: 1,
          unit_price: product.price,
          discount_amount: 0,
          tax_amount: taxAmount,
          total: product.price + taxAmount,
          is_weighted: false,
          is_voided: false,
        },
      ]);
    }
  };

  const updateQuantity = (itemId: string, delta: number) => {
    setCart(
      cart
        .map((i) => {
          if (i.id !== itemId) return i;
          const newQty = i.quantity + delta;
          if (newQty <= 0) return { ...i, is_voided: true };
          return {
            ...i,
            quantity: newQty,
            total: newQty * i.unit_price,
          };
        })
        .filter((i) => !i.is_voided || i.quantity > 0)
    );
  };

  const removeFromCart = (itemId: string) => {
    setCart(cart.filter((i) => i.id !== itemId));
  };

  const activeItems = cart.filter((i) => !i.is_voided);
  const subtotal = activeItems.reduce(
    (sum, i) => sum + i.quantity * i.unit_price,
    0
  );
  const tax = activeItems.reduce((sum, i) => sum + i.tax_amount, 0);
  const total = subtotal + tax;
  const tendered = parseFloat(tenderedAmount) || 0;
  const change = tendered - total;

  return (
    <div className="flex h-screen bg-gray-100 dark:bg-gray-950">
      {/* Product Grid */}
      <div className="flex flex-1 flex-col">
        <div className="border-b border-gray-200 bg-white px-4 py-3 dark:border-gray-800 dark:bg-gray-900">
          <div className="flex items-center gap-4">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-600 text-white text-sm font-bold">
              P
            </div>
            <h1 className="text-lg font-bold dark:text-white">
              POS Terminal
            </h1>
            <div className="ml-auto flex items-center gap-2">
              <span className="rounded-full bg-green-100 px-3 py-1 text-xs font-medium text-green-700">
                Register 1
              </span>
              <span className="text-sm text-gray-500 dark:text-gray-400">
                Lane Active
              </span>
            </div>
          </div>
        </div>

        <div className="p-4">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-gray-400" />
            <input
              type="text"
              placeholder="Scan barcode or search products..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white py-3 pl-10 pr-4 text-sm focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200 dark:border-gray-700 dark:bg-gray-800 dark:text-white"
              autoFocus
            />
          </div>
        </div>

        <div className="flex-1 overflow-y-auto p-4 pt-0">
          <div className="grid grid-cols-3 gap-3 lg:grid-cols-4">
            {filtered.map((product) => (
              <button
                key={product.sku}
                onClick={() => addToCart(product)}
                className="rounded-lg border border-gray-200 bg-white p-4 text-left transition-all hover:border-blue-400 hover:shadow-md active:scale-95 dark:border-gray-700 dark:bg-gray-800"
              >
                <div className="mb-2 text-xs font-medium text-gray-400">
                  {product.sku}
                </div>
                <div className="text-sm font-medium text-gray-900 dark:text-white">
                  {product.name}
                </div>
                <div className="mt-2 text-lg font-bold text-blue-600">
                  {formatCurrency(product.price)}
                </div>
              </button>
            ))}
          </div>
        </div>

        {/* Quick Actions */}
        <div className="flex gap-2 border-t border-gray-200 bg-white p-3 dark:border-gray-800 dark:bg-gray-900">
          <button className="flex items-center gap-1 rounded-lg bg-gray-100 px-3 py-2 text-xs font-medium text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300">
            <User className="h-4 w-4" /> Customer
          </button>
          <button className="flex items-center gap-1 rounded-lg bg-yellow-100 px-3 py-2 text-xs font-medium text-yellow-700 hover:bg-yellow-200">
            <Pause className="h-4 w-4" /> Suspend
          </button>
          <button className="flex items-center gap-1 rounded-lg bg-red-100 px-3 py-2 text-xs font-medium text-red-700 hover:bg-red-200">
            <XCircle className="h-4 w-4" /> Void
          </button>
          <button className="flex items-center gap-1 rounded-lg bg-blue-100 px-3 py-2 text-xs font-medium text-blue-700 hover:bg-blue-200">
            <RotateCcw className="h-4 w-4" /> Return
          </button>
          <button className="flex items-center gap-1 rounded-lg bg-gray-100 px-3 py-2 text-xs font-medium text-gray-700 hover:bg-gray-200 dark:bg-gray-800 dark:text-gray-300">
            <Receipt className="h-4 w-4" /> Reprint
          </button>
        </div>
      </div>

      {/* Cart / Payment Panel */}
      <div className="flex w-[420px] flex-col border-l border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="border-b border-gray-200 px-4 py-3 dark:border-gray-800">
          <div className="flex items-center justify-between">
            <h2 className="font-semibold text-gray-900 dark:text-white">
              {paymentMode ? "Payment" : "Current Sale"}
            </h2>
            <span className="text-sm text-gray-500">
              {activeItems.length} items
            </span>
          </div>
        </div>

        {!paymentMode ? (
          <>
            <div className="flex-1 overflow-y-auto">
              {activeItems.length === 0 ? (
                <div className="flex h-full items-center justify-center text-gray-400">
                  <div className="text-center">
                    <ShoppingCartIcon className="mx-auto mb-2 h-12 w-12" />
                    <p>Scan or search to add items</p>
                  </div>
                </div>
              ) : (
                <div className="divide-y divide-gray-100 dark:divide-gray-800">
                  {activeItems.map((item) => (
                    <div
                      key={item.id}
                      className="flex items-center gap-3 px-4 py-3"
                    >
                      <div className="flex-1 min-w-0">
                        <div className="truncate text-sm font-medium text-gray-900 dark:text-white">
                          {item.name}
                        </div>
                        <div className="text-xs text-gray-500">
                          {formatCurrency(item.unit_price)} each
                        </div>
                      </div>
                      <div className="flex items-center gap-1">
                        <button
                          onClick={() => updateQuantity(item.id, -1)}
                          className="rounded p-1 hover:bg-gray-100 dark:hover:bg-gray-800"
                        >
                          <Minus className="h-4 w-4" />
                        </button>
                        <span className="w-8 text-center text-sm font-medium dark:text-white">
                          {item.quantity}
                        </span>
                        <button
                          onClick={() => updateQuantity(item.id, 1)}
                          className="rounded p-1 hover:bg-gray-100 dark:hover:bg-gray-800"
                        >
                          <Plus className="h-4 w-4" />
                        </button>
                      </div>
                      <div className="w-20 text-right text-sm font-semibold dark:text-white">
                        {formatCurrency(item.quantity * item.unit_price)}
                      </div>
                      <button
                        onClick={() => removeFromCart(item.id)}
                        className="rounded p-1 text-red-400 hover:bg-red-50 hover:text-red-600"
                      >
                        <Trash2 className="h-4 w-4" />
                      </button>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="border-t border-gray-200 p-4 dark:border-gray-800">
              <div className="space-y-1 text-sm">
                <div className="flex justify-between text-gray-600 dark:text-gray-400">
                  <span>Subtotal</span>
                  <span>{formatCurrency(subtotal)}</span>
                </div>
                <div className="flex justify-between text-gray-600 dark:text-gray-400">
                  <span>Tax</span>
                  <span>{formatCurrency(tax)}</span>
                </div>
                <div className="flex justify-between border-t border-gray-200 pt-2 text-xl font-bold text-gray-900 dark:border-gray-700 dark:text-white">
                  <span>Total</span>
                  <span>{formatCurrency(total)}</span>
                </div>
              </div>

              <button
                onClick={() => setPaymentMode(true)}
                disabled={activeItems.length === 0}
                className={cn(
                  "mt-4 w-full rounded-lg py-4 text-lg font-bold text-white transition-all",
                  activeItems.length > 0
                    ? "bg-green-600 hover:bg-green-700 active:scale-[0.98]"
                    : "bg-gray-300 cursor-not-allowed"
                )}
              >
                Pay {formatCurrency(total)}
              </button>
            </div>
          </>
        ) : (
          <div className="flex flex-1 flex-col p-4">
            <div className="mb-6 text-center">
              <div className="text-sm text-gray-500">Total Due</div>
              <div className="text-4xl font-bold text-gray-900 dark:text-white">
                {formatCurrency(total)}
              </div>
            </div>

            <div className="mb-4">
              <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
                Amount Tendered
              </label>
              <input
                type="number"
                value={tenderedAmount}
                onChange={(e) => setTenderedAmount(e.target.value)}
                className="w-full rounded-lg border border-gray-300 px-4 py-3 text-2xl text-center font-bold focus:border-blue-500 focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-white"
                placeholder="0.00"
                autoFocus
              />
              {tendered >= total && tendered > 0 && (
                <div className="mt-2 text-center text-lg font-semibold text-green-600">
                  Change: {formatCurrency(change)}
                </div>
              )}
            </div>

            <div className="grid grid-cols-2 gap-3 mb-4">
              {[20, 50, 100, total].map((amount) => (
                <button
                  key={amount}
                  onClick={() => setTenderedAmount(amount.toFixed(2))}
                  className="rounded-lg border border-gray-200 py-2 text-sm font-medium hover:bg-gray-50 dark:border-gray-700 dark:hover:bg-gray-800 dark:text-white"
                >
                  {formatCurrency(amount)}
                </button>
              ))}
            </div>

            <div className="space-y-2">
              <button className="flex w-full items-center justify-center gap-2 rounded-lg bg-green-600 py-3 font-semibold text-white hover:bg-green-700">
                <Banknote className="h-5 w-5" /> Cash
              </button>
              <button className="flex w-full items-center justify-center gap-2 rounded-lg bg-blue-600 py-3 font-semibold text-white hover:bg-blue-700">
                <CreditCard className="h-5 w-5" /> Card
              </button>
              <button className="flex w-full items-center justify-center gap-2 rounded-lg bg-purple-600 py-3 font-semibold text-white hover:bg-purple-700">
                <Smartphone className="h-5 w-5" /> NFC / Mobile
              </button>
              <button className="flex w-full items-center justify-center gap-2 rounded-lg bg-orange-600 py-3 font-semibold text-white hover:bg-orange-700">
                <Gift className="h-5 w-5" /> Gift Card
              </button>
            </div>

            <button
              onClick={() => setPaymentMode(false)}
              className="mt-auto rounded-lg border border-gray-300 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:text-gray-300"
            >
              Back to Cart
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

function ShoppingCartIcon({ className }: { className?: string }) {
  return (
    <svg
      className={className}
      fill="none"
      viewBox="0 0 24 24"
      strokeWidth="1.5"
      stroke="currentColor"
    >
      <path
        strokeLinecap="round"
        strokeLinejoin="round"
        d="M2.25 3h1.386c.51 0 .955.343 1.087.835l.383 1.437M7.5 14.25a3 3 0 0 0-3 3h15.75m-12.75-3h11.218c1.121-2.3 2.1-4.684 2.924-7.138a60.114 60.114 0 0 0-16.536-1.84M7.5 14.25 5.106 5.272M6 20.25a.75.75 0 1 1-1.5 0 .75.75 0 0 1 1.5 0Zm12.75 0a.75.75 0 1 1-1.5 0 .75.75 0 0 1 1.5 0Z"
      />
    </svg>
  );
}
