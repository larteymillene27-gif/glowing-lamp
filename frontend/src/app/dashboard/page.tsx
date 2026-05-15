"use client";

import Link from "next/link";
import {
  DollarSign,
  ShoppingCart,
  Package,
  Users,
  TrendingUp,
  TrendingDown,
  ArrowRight,
  BarChart3,
  Settings,
  Bell,
  Store,
  AlertTriangle,
} from "lucide-react";
import { formatCurrency, formatNumber } from "@/lib/utils";
import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  LineChart,
  Line,
} from "recharts";

const hourlyData = [
  { hour: "6am", sales: 2400 },
  { hour: "7am", sales: 4800 },
  { hour: "8am", sales: 8200 },
  { hour: "9am", sales: 12100 },
  { hour: "10am", sales: 15600 },
  { hour: "11am", sales: 18900 },
  { hour: "12pm", sales: 24200 },
  { hour: "1pm", sales: 22100 },
  { hour: "2pm", sales: 16800 },
  { hour: "3pm", sales: 14500 },
  { hour: "4pm", sales: 17200 },
  { hour: "5pm", sales: 21800 },
  { hour: "6pm", sales: 25600 },
  { hour: "7pm", sales: 19200 },
  { hour: "8pm", sales: 12400 },
];

const paymentData = [
  { name: "Credit Card", value: 45, color: "#3b82f6" },
  { name: "Debit Card", value: 25, color: "#8b5cf6" },
  { name: "Cash", value: 20, color: "#10b981" },
  { name: "NFC/Mobile", value: 8, color: "#f59e0b" },
  { name: "Gift Card", value: 2, color: "#ef4444" },
];

const weeklyTrend = [
  { day: "Mon", sales: 142000, transactions: 3200 },
  { day: "Tue", sales: 138000, transactions: 3100 },
  { day: "Wed", sales: 156000, transactions: 3450 },
  { day: "Thu", sales: 149000, transactions: 3280 },
  { day: "Fri", sales: 178000, transactions: 3890 },
  { day: "Sat", sales: 198000, transactions: 4200 },
  { day: "Sun", sales: 165000, transactions: 3600 },
];

const topProducts = [
  { name: "Whole Milk 1 Gallon", units: 2847, revenue: 14208.53 },
  { name: "White Bread Loaf", units: 2312, revenue: 8068.88 },
  { name: "Bananas (per lb)", units: 3891, revenue: 2684.79 },
  { name: "Chicken Breast", units: 1567, revenue: 10953.33 },
  { name: "Coca-Cola 2L", units: 1892, revenue: 4711.08 },
];

const alerts = [
  {
    type: "warning",
    message: "Low stock: Organic Eggs (12 units remaining)",
    time: "5 min ago",
  },
  {
    type: "info",
    message: "Register 3 shift change completed",
    time: "12 min ago",
  },
  {
    type: "error",
    message: "Payment terminal offline at Store #47",
    time: "18 min ago",
  },
];

export default function DashboardPage() {
  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-950">
      <header className="border-b border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
        <div className="flex items-center justify-between px-6 py-3">
          <div className="flex items-center gap-4">
            <Link href="/" className="flex items-center gap-2">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-600 text-white text-sm font-bold">
                R
              </div>
              <span className="font-bold text-gray-900 dark:text-white">
                RetailPOS
              </span>
            </Link>
            <nav className="ml-8 flex gap-1">
              {["Dashboard", "Inventory", "Customers", "Financial", "Reports"].map(
                (item) => (
                  <Link
                    key={item}
                    href={`/${item.toLowerCase()}`}
                    className="rounded-lg px-3 py-2 text-sm font-medium text-gray-600 hover:bg-gray-100 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-gray-800 dark:hover:text-white"
                  >
                    {item}
                  </Link>
                )
              )}
            </nav>
          </div>
          <div className="flex items-center gap-3">
            <button className="relative rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800">
              <Bell className="h-5 w-5" />
              <span className="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-red-500" />
            </button>
            <button className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800">
              <Settings className="h-5 w-5" />
            </button>
            <div className="flex h-8 w-8 items-center justify-center rounded-full bg-blue-600 text-sm font-medium text-white">
              JD
            </div>
          </div>
        </div>
      </header>

      <main className="p-6">
        <div className="mb-6 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900 dark:text-white">
              Store Dashboard
            </h1>
            <p className="text-sm text-gray-500 dark:text-gray-400">
              Real-time overview across all locations
            </p>
          </div>
          <div className="flex items-center gap-2">
            <select className="rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm dark:border-gray-700 dark:bg-gray-800 dark:text-white">
              <option>All Stores</option>
              <option>Store #1 - Downtown</option>
              <option>Store #2 - Mall</option>
              <option>Store #3 - Suburb</option>
            </select>
            <select className="rounded-lg border border-gray-200 bg-white px-3 py-2 text-sm dark:border-gray-700 dark:bg-gray-800 dark:text-white">
              <option>Today</option>
              <option>This Week</option>
              <option>This Month</option>
            </select>
          </div>
        </div>

        {/* KPI Cards */}
        <div className="mb-6 grid gap-4 md:grid-cols-2 lg:grid-cols-4">
          <StatCard
            title="Total Revenue"
            value={formatCurrency(248930)}
            change={12.5}
            icon={DollarSign}
            color="blue"
          />
          <StatCard
            title="Transactions"
            value={formatNumber(4847)}
            change={8.2}
            icon={ShoppingCart}
            color="green"
          />
          <StatCard
            title="Avg Basket Size"
            value={formatCurrency(51.36)}
            change={-2.1}
            icon={BarChart3}
            color="purple"
          />
          <StatCard
            title="Active Customers"
            value={formatNumber(3892)}
            change={15.3}
            icon={Users}
            color="orange"
          />
        </div>

        <div className="mb-6 grid gap-6 lg:grid-cols-3">
          {/* Sales Chart */}
          <div className="lg:col-span-2 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h3 className="mb-4 font-semibold text-gray-900 dark:text-white">
              Hourly Sales Today
            </h3>
            <ResponsiveContainer width="100%" height={300}>
              <BarChart data={hourlyData}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
                <XAxis dataKey="hour" fontSize={12} />
                <YAxis fontSize={12} tickFormatter={(v) => `$${v / 1000}k`} />
                <Tooltip
                  formatter={(value: number) => [
                    formatCurrency(value),
                    "Sales",
                  ]}
                />
                <Bar
                  dataKey="sales"
                  fill="#3b82f6"
                  radius={[4, 4, 0, 0]}
                />
              </BarChart>
            </ResponsiveContainer>
          </div>

          {/* Payment Breakdown */}
          <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h3 className="mb-4 font-semibold text-gray-900 dark:text-white">
              Payment Methods
            </h3>
            <ResponsiveContainer width="100%" height={200}>
              <PieChart>
                <Pie
                  data={paymentData}
                  innerRadius={60}
                  outerRadius={90}
                  dataKey="value"
                >
                  {paymentData.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip />
              </PieChart>
            </ResponsiveContainer>
            <div className="mt-2 space-y-2">
              {paymentData.map((item) => (
                <div
                  key={item.name}
                  className="flex items-center justify-between text-sm"
                >
                  <div className="flex items-center gap-2">
                    <div
                      className="h-3 w-3 rounded-full"
                      style={{ backgroundColor: item.color }}
                    />
                    <span className="text-gray-600 dark:text-gray-400">
                      {item.name}
                    </span>
                  </div>
                  <span className="font-medium dark:text-white">
                    {item.value}%
                  </span>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className="grid gap-6 lg:grid-cols-3">
          {/* Weekly Trend */}
          <div className="lg:col-span-2 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h3 className="mb-4 font-semibold text-gray-900 dark:text-white">
              Weekly Trend
            </h3>
            <ResponsiveContainer width="100%" height={250}>
              <LineChart data={weeklyTrend}>
                <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
                <XAxis dataKey="day" fontSize={12} />
                <YAxis fontSize={12} tickFormatter={(v) => `$${v / 1000}k`} />
                <Tooltip
                  formatter={(value: number) => [
                    formatCurrency(value),
                    "Revenue",
                  ]}
                />
                <Line
                  type="monotone"
                  dataKey="sales"
                  stroke="#3b82f6"
                  strokeWidth={2}
                  dot={{ r: 4 }}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>

          {/* Alerts */}
          <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
            <h3 className="mb-4 font-semibold text-gray-900 dark:text-white">
              Recent Alerts
            </h3>
            <div className="space-y-3">
              {alerts.map((alert, i) => (
                <div
                  key={i}
                  className="flex items-start gap-3 rounded-lg border border-gray-100 p-3 dark:border-gray-800"
                >
                  <AlertTriangle
                    className={`h-5 w-5 mt-0.5 ${
                      alert.type === "error"
                        ? "text-red-500"
                        : alert.type === "warning"
                          ? "text-yellow-500"
                          : "text-blue-500"
                    }`}
                  />
                  <div>
                    <p className="text-sm text-gray-900 dark:text-white">
                      {alert.message}
                    </p>
                    <p className="text-xs text-gray-400">{alert.time}</p>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Top Products */}
        <div className="mt-6 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
          <div className="mb-4 flex items-center justify-between">
            <h3 className="font-semibold text-gray-900 dark:text-white">
              Top Selling Products
            </h3>
            <Link
              href="/reports"
              className="flex items-center gap-1 text-sm text-blue-600 hover:text-blue-700"
            >
              View All <ArrowRight className="h-4 w-4" />
            </Link>
          </div>
          <div className="overflow-hidden rounded-lg border border-gray-100 dark:border-gray-800">
            <table className="w-full">
              <thead className="bg-gray-50 dark:bg-gray-800">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">
                    Product
                  </th>
                  <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">
                    Units Sold
                  </th>
                  <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">
                    Revenue
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100 dark:divide-gray-800">
                {topProducts.map((product, i) => (
                  <tr key={i}>
                    <td className="px-4 py-3 text-sm font-medium text-gray-900 dark:text-white">
                      {product.name}
                    </td>
                    <td className="px-4 py-3 text-right text-sm text-gray-600 dark:text-gray-400">
                      {formatNumber(product.units)}
                    </td>
                    <td className="px-4 py-3 text-right text-sm font-semibold text-gray-900 dark:text-white">
                      {formatCurrency(product.revenue)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>
  );
}

function StatCard({
  title,
  value,
  change,
  icon: Icon,
  color,
}: {
  title: string;
  value: string;
  change: number;
  icon: React.ElementType;
  color: string;
}) {
  const colorMap: Record<string, string> = {
    blue: "bg-blue-50 text-blue-600 dark:bg-blue-950 dark:text-blue-400",
    green: "bg-green-50 text-green-600 dark:bg-green-950 dark:text-green-400",
    purple:
      "bg-purple-50 text-purple-600 dark:bg-purple-950 dark:text-purple-400",
    orange:
      "bg-orange-50 text-orange-600 dark:bg-orange-950 dark:text-orange-400",
  };

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-5 dark:border-gray-800 dark:bg-gray-900">
      <div className="flex items-center justify-between">
        <div className={`rounded-lg p-2 ${colorMap[color]}`}>
          <Icon className="h-5 w-5" />
        </div>
        <div
          className={`flex items-center gap-1 text-sm font-medium ${change >= 0 ? "text-green-600" : "text-red-600"}`}
        >
          {change >= 0 ? (
            <TrendingUp className="h-4 w-4" />
          ) : (
            <TrendingDown className="h-4 w-4" />
          )}
          {Math.abs(change)}%
        </div>
      </div>
      <div className="mt-3">
        <div className="text-2xl font-bold text-gray-900 dark:text-white">
          {value}
        </div>
        <div className="text-sm text-gray-500 dark:text-gray-400">{title}</div>
      </div>
    </div>
  );
}
