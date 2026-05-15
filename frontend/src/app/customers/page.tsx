"use client";

import { useState } from "react";
import Link from "next/link";
import { Search, Plus, Users, Star, Award, Settings, Bell } from "lucide-react";
import { formatCurrency, formatNumber, cn } from "@/lib/utils";

const customersData = [
  { id: "1", member: "MBR-001", name: "Sarah Johnson", email: "sarah@email.com", phone: "555-0101", tier: "gold", points: 24500, spent: 12340.50, visits: 89 },
  { id: "2", member: "MBR-002", name: "Mike Chen", email: "mike@email.com", phone: "555-0102", tier: "platinum", points: 67200, spent: 34560.25, visits: 156 },
  { id: "3", member: "MBR-003", name: "Emily Davis", email: "emily@email.com", phone: "555-0103", tier: "silver", points: 8900, spent: 4520.75, visits: 34 },
  { id: "4", member: "MBR-004", name: "James Wilson", email: "james@email.com", phone: "555-0104", tier: "diamond", points: 124000, spent: 67890.00, visits: 312 },
  { id: "5", member: "MBR-005", name: "Ana Rodriguez", email: "ana@email.com", phone: "555-0105", tier: "bronze", points: 2100, spent: 980.50, visits: 12 },
  { id: "6", member: "MBR-006", name: "David Kim", email: "david@email.com", phone: "555-0106", tier: "gold", points: 31200, spent: 15670.80, visits: 78 },
];

const tierColors: Record<string, string> = {
  bronze: "bg-orange-100 text-orange-700",
  silver: "bg-gray-100 text-gray-700",
  gold: "bg-yellow-100 text-yellow-700",
  platinum: "bg-blue-100 text-blue-700",
  diamond: "bg-purple-100 text-purple-700",
};

export default function CustomersPage() {
  const [search, setSearch] = useState("");

  const filtered = customersData.filter((c) =>
    c.name.toLowerCase().includes(search.toLowerCase()) ||
    c.member.toLowerCase().includes(search.toLowerCase()) ||
    c.email.toLowerCase().includes(search.toLowerCase())
  );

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
                <Link key={item} href={`/${item.toLowerCase()}`} className={cn("rounded-lg px-3 py-2 text-sm font-medium", item === "Customers" ? "bg-blue-50 text-blue-700 dark:bg-blue-950 dark:text-blue-400" : "text-gray-600 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800")}>
                  {item}
                </Link>
              ))}
            </nav>
          </div>
          <div className="flex items-center gap-3">
            <button className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800"><Bell className="h-5 w-5" /></button>
            <button className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:hover:bg-gray-800"><Settings className="h-5 w-5" /></button>
          </div>
        </div>
      </header>

      <main className="p-6">
        <div className="mb-6 flex items-center justify-between">
          <h1 className="text-2xl font-bold text-gray-900 dark:text-white">Customer & Loyalty</h1>
          <button className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"><Plus className="h-4 w-4" /> Add Customer</button>
        </div>

        <div className="mb-6 grid gap-4 md:grid-cols-4">
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500"><Users className="h-4 w-4" /> Total Members</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{formatNumber(customersData.length)}</div>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500"><Star className="h-4 w-4" /> Total Points</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{formatNumber(customersData.reduce((s, c) => s + c.points, 0))}</div>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500"><Award className="h-4 w-4" /> Premium Members</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{customersData.filter((c) => ["gold", "platinum", "diamond"].includes(c.tier)).length}</div>
          </div>
          <div className="rounded-xl border border-gray-200 bg-white p-4 dark:border-gray-800 dark:bg-gray-900">
            <div className="flex items-center gap-2 text-sm text-gray-500">Avg Spend</div>
            <div className="mt-1 text-2xl font-bold dark:text-white">{formatCurrency(customersData.reduce((s, c) => s + c.spent, 0) / customersData.length)}</div>
          </div>
        </div>

        <div className="mb-4">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" />
            <input type="text" placeholder="Search customers..." value={search} onChange={(e) => setSearch(e.target.value)} className="w-full rounded-lg border border-gray-200 bg-white py-2.5 pl-10 pr-4 text-sm focus:border-blue-500 focus:outline-none dark:border-gray-700 dark:bg-gray-800 dark:text-white" />
          </div>
        </div>

        <div className="rounded-xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
          <table className="w-full">
            <thead className="border-b border-gray-200 dark:border-gray-800">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">Member #</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">Name</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-gray-500">Email</th>
                <th className="px-4 py-3 text-center text-xs font-medium text-gray-500">Tier</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Points</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Total Spent</th>
                <th className="px-4 py-3 text-right text-xs font-medium text-gray-500">Visits</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100 dark:divide-gray-800">
              {filtered.map((c) => (
                <tr key={c.id} className="hover:bg-gray-50 dark:hover:bg-gray-800/50 cursor-pointer">
                  <td className="px-4 py-3 text-sm font-mono text-gray-500">{c.member}</td>
                  <td className="px-4 py-3 text-sm font-medium text-gray-900 dark:text-white">{c.name}</td>
                  <td className="px-4 py-3 text-sm text-gray-500">{c.email}</td>
                  <td className="px-4 py-3 text-center">
                    <span className={cn("rounded-full px-2 py-1 text-xs font-medium capitalize", tierColors[c.tier])}>{c.tier}</span>
                  </td>
                  <td className="px-4 py-3 text-right text-sm font-semibold dark:text-white">{formatNumber(c.points)}</td>
                  <td className="px-4 py-3 text-right text-sm dark:text-white">{formatCurrency(c.spent)}</td>
                  <td className="px-4 py-3 text-right text-sm text-gray-500">{c.visits}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  );
}
