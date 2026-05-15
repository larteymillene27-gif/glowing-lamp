"use client";

import Link from "next/link";
import {
  ShoppingCart,
  Package,
  Users,
  DollarSign,
  BarChart3,
  Settings,
  Store,
  Truck,
} from "lucide-react";

const modules = [
  {
    name: "Point of Sale",
    description: "Checkout, transactions, and cashier operations",
    href: "/pos",
    icon: ShoppingCart,
    color: "bg-blue-500",
  },
  {
    name: "Dashboard",
    description: "Real-time analytics and store performance",
    href: "/dashboard",
    icon: BarChart3,
    color: "bg-emerald-500",
  },
  {
    name: "Inventory",
    description: "Stock management, warehouses, and supply chain",
    href: "/inventory",
    icon: Package,
    color: "bg-purple-500",
  },
  {
    name: "Customers",
    description: "Customer profiles, loyalty, and membership",
    href: "/customers",
    icon: Users,
    color: "bg-orange-500",
  },
  {
    name: "Financial",
    description: "Accounting, reconciliation, and reports",
    href: "/financial",
    icon: DollarSign,
    color: "bg-green-500",
  },
  {
    name: "Reports",
    description: "Sales, inventory, and operational analytics",
    href: "/reports",
    icon: BarChart3,
    color: "bg-indigo-500",
  },
  {
    name: "Stores",
    description: "Multi-store management and configuration",
    href: "/dashboard",
    icon: Store,
    color: "bg-teal-500",
  },
  {
    name: "Supply Chain",
    description: "Purchase orders, suppliers, and distribution",
    href: "/inventory",
    icon: Truck,
    color: "bg-rose-500",
  },
];

export default function HomePage() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 to-gray-100 dark:from-gray-950 dark:to-gray-900">
      <header className="border-b border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-blue-600">
              <ShoppingCart className="h-6 w-6 text-white" />
            </div>
            <div>
              <h1 className="text-xl font-bold text-gray-900 dark:text-white">
                RetailPOS
              </h1>
              <p className="text-xs text-gray-500 dark:text-gray-400">
                Enterprise Platform
              </p>
            </div>
          </div>
          <div className="flex items-center gap-4">
            <Link
              href="/dashboard"
              className="text-sm text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white"
            >
              Dashboard
            </Link>
            <Link
              href="/pos"
              className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              Open POS
            </Link>
            <button className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800">
              <Settings className="h-5 w-5" />
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl px-6 py-12">
        <div className="mb-12 text-center">
          <h2 className="text-3xl font-bold text-gray-900 dark:text-white">
            Retail Management Hub
          </h2>
          <p className="mt-2 text-gray-600 dark:text-gray-400">
            Manage your entire supermarket chain from one platform
          </p>
        </div>

        <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-4">
          {modules.map((module) => (
            <Link
              key={module.name}
              href={module.href}
              className="group rounded-xl border border-gray-200 bg-white p-6 shadow-sm transition-all hover:shadow-md hover:border-blue-300 dark:border-gray-800 dark:bg-gray-900 dark:hover:border-blue-700"
            >
              <div
                className={`mb-4 inline-flex rounded-lg ${module.color} p-3`}
              >
                <module.icon className="h-6 w-6 text-white" />
              </div>
              <h3 className="text-lg font-semibold text-gray-900 dark:text-white group-hover:text-blue-600 dark:group-hover:text-blue-400">
                {module.name}
              </h3>
              <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {module.description}
              </p>
            </Link>
          ))}
        </div>

        <div className="mt-16 grid gap-6 md:grid-cols-3">
          <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h4 className="text-2xl font-bold text-gray-900 dark:text-white">
              1,247
            </h4>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Active Stores
            </p>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h4 className="text-2xl font-bold text-gray-900 dark:text-white">
              142,893
            </h4>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Products Managed
            </p>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h4 className="text-2xl font-bold text-emerald-600">$12.4M</h4>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Today&apos;s Revenue
            </p>
          </div>
        </div>
      </main>
    </div>
  );
}
