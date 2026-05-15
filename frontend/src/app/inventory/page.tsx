"use client";

import { useState } from "react";
import Link from "next/link";
import {
  Package,
  Search,
  Plus,
  AlertTriangle,
  ArrowUpDown,
  Filter,
  Download,
  BarChart3,
  Settings,
  Bell,
} from "lucide-react";
import { formatCurrency, formatNumber, cn } from "@/lib/utils";

const inventoryData = [
  { sku: "PRD-001", name: "Whole Milk 1 Gallon", qty: 245, reorder: 100, cost: 2.99, price: 4.99, category: "Dairy", status: "in_stock" },
  { sku: "PRD-002", name: "White Bread Loaf", qty: 89, reorder: 50, cost: 1.49, price: 3.49, category: "Bakery", status: "in_stock" },
  { sku: "PRD-003", name: "Organic Eggs Dozen", qty: 12, reorder: 30, cost: 3.29, price: 5.99, category: "Dairy", status: "low_stock" },
  { sku: "PRD-004", name: "Chicken Breast (lb)", qty: 156, reorder: 50, cost: 3.99, price: 6.99, category: "Meat", status: "in_stock" },
  { sku: "PRD-005", name: "Ground Coffee 12oz", qty: 8, reorder: 25, cost: 5.99, price: 9.99, category: "Beverages", status: "low_stock" },
  { sku: "PRD-006", name: "Paper Towels 6-Pack", qty: 324, reorder: 80, cost: 4.99, price: 8.99, category: "Household", status: "in_stock" },
  { sku: "PRD-007", name: "Fresh Salmon Fillet", qty: 0, reorder: 20, cost: 8.99, price: 14.99, category: "Seafood", status: "out_of_stock" },
  { sku: "PRD-008", name: "Avocados (each)", qty: 67, reorder: 40, cost: 0.79, price: 1.49, category: "Produce", status: "in_stock" },
  { sku: "PRD-009", name: "Greek Yogurt 32oz", qty: 45, reorder: 30, cost: 2.49, price: 4.49, category: "Dairy", status: "in_stock" },
  { sku: "PRD-010", name: "Laundry Detergent", qty: 3, reorder: 15, cost: 6.49, price: 11.99, category: "Household", status: "low_stock" },
];

export default function InventoryPage() {
  const [search, setSearch] = useState("");
  const [filter, setFilter] = useState("all");

  const filtered = inventoryData.filter((item) => {
    const matchesSearch = item.name.toLowerCase().includes(search.toLowerCase()) || item.sku.toLowerCase().includes(search.toLowerCase());
    const matchesFilter = filter === "all" || item.status === filter;
    return matchesSearch && matchesFilter;
  });

  const lowStockCount = inventoryData.filter((i) => i.status === "low_stock").length;
  const outOfStockCount = inventoryData.filter((i) => i.status === "out_of_stock").length;
  const totalValue = inventoryData.reduce((sum, i) => sum + i.qty * i.cost, 0);

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950">
      <header className="border-b border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="flex items-center justify-between px-6 py-3">
          <div className="flex items-center gap-4">
            <Link href="/" className="flex items-center gap-2">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-600 text-white text-sm font-bold">R</div>
              <span className="font-bold text-gray-900 dark:text-white">RetailPOS</span>
            </Link>
            <nav className="ml-8 flex gap-1">
              {["Dashboard", "Inventory", "Customers", "Financial", "Reports"].map((item) => (
                <Link key={item} href={`/${item.toLowerCase()}`} className={cn("rounded-lg px-3 py-2 text-sm font-medium", item === "Inventory" ? "bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-400" : "text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800")}>
                  {item}
                </Link>
              ))}
            </nav>
          </div>
          <div className="flex items-center gap-3">
            <button className="relative rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800"><Bell className="h-5 w-5" /></button>
            <button className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800"><Settings className="h-5 w-5" /></button>
          </div>
        </div>
      </header>

      <main className="p-6">
        <div className="mb-6 flex items-center justify-between">
          <h1 className="text-2xl font-bold text-gray-900 dark:text-white">Inventory Management</h1>
          <div className="flex gap-2">
            <button className="flex items-center gap-2 rounded-lg border border-gray-200 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300">
              <Download className="h-4 w-4" /> Export
            </button>
            <button className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700">
              <Plus className="h-4 w-4" /> Add Product
            </button>
          </div>
        </div>

        <div className="mb-6 grid gap-4 md:grid-cols-4">
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500"><Package className="h-4 w-4" /> Total Products</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{formatNumber(inventoryData.length)}</div>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500"><BarChart3 className="h-4 w-4" /> Inventory Value</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{formatCurrency(totalValue)}</div>
          </div>
          <div className="rounded-xl border border-yellow-200 bg-yellow-50 p-4 dark:border-yellow-900 dark:bg-yellow-950">
            <div className="flex items-center gap-2 text-sm text-yellow-700 dark:text-yellow-400"><AlertTriangle className="h-4 w-4" /> Low Stock</div>
            <div className="mt-1 text-2xl font-bold text-yellow-700 dark:text-yellow-400">{lowStockCount}</div>
          </div>
          <div className="rounded-xl border border-red-200 bg-red-50 p-4 dark:border-red-900 dark:bg-red-950">
            <div className="flex items-center gap-2 text-sm text-red-700 dark:text-red-400"><AlertTriangle className="h-4 w-4" /> Out of Stock</div>
            <div className="mt-1 text-2xl font-bold text-red-700 dark:text-red-400">{outOfStockCount}</div>
          </div>
        </div>

        <div className="mb-4 flex gap-3">
          <div className="relative flex-1">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input type="text" placeholder="Search by product name or SKU..." value={search} onChange={(e) => setSearch(e.target.value)} className="w-full rounded-lg border border-gray-200 bg-white py-2.5 pl-10 pr-4 text-sm focus:border-blue-500 focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-white" />
          </div>
          <select value={filter} onChange={(e) => setFilter(e.target.value)} className="rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm dark:border-gray-700 dark:bg-gray-800 dark:text-white">
            <option value="all">All Status</option>
            <option value="in_stock">In Stock</option>
            <option value="low_stock">Low Stock</option>
            <option value="out_of_stock">Out of Stock</option>
          </select>
          <button className="flex items-center gap-2 rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm dark:border-gray-700 dark:bg-gray-800 dark:text-gray-300"><Filter className="h-4 w-4" /> More Filters</button>
        </div>

        <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
          <table className="w-full">
            <thead className="border-b border-gray-200 dark:border-gray-800">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500"><button className="flex items-center gap-1">SKU <ArrowUpDown className="h-3 w-3" /></button></th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">Product</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">Category</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Stock</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Reorder</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Cost</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Price</th>
                <th className="px-4 py-3 text-center text-xs font-medium text-gray-500">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100 dark:divide-gray-800">
              {filtered.map((item) => (
                <tr key={item.sku} className="hover:bg-gray-50 dark:hover:bg-gray-800/50">
                  <td className="px-4 py-3 text-sm font-mono text-gray-500">{item.sku}</td>
                  <td className="px-4 py-3 text-sm font-medium text-gray-900 dark:text-white">{item.name}</td>
                  <td className="px-4 py-3 text-sm text-gray-500">{item.category}</td>
                  <td className="px-4 py-3 text-right text-sm font-semibold dark:text-white">{item.qty}</td>
                  <td className="px-4 py-3 text-right text-sm text-gray-500">{item.reorder}</td>
                  <td className="px-4 py-3 text-right text-sm text-gray-500">{formatCurrency(item.cost)}</td>
                  <td className="px-4 py-3 text-right text-sm font-medium dark:text-white">{formatCurrency(item.price)}</td>
                  <td className="px-4 py-3 text-center">
                    <span className={cn("rounded-full px-2 py-1 text-xs font-medium", item.status === "in_stock" ? "bg-green-100 text-green-700" : item.status === "low_stock" ? "bg-yellow-100 text-yellow-700" : "bg-red-100 text-red-700")}>
                      {item.status.replace("_", " ")}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  );
}
