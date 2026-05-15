import { create } from "zustand";
import type { Transaction, TransactionItem, User, CashierShift } from "@/types";

interface POSState {
  currentTransaction: Transaction | null;
  currentShift: CashierShift | null;
  currentUser: User | null;
  isAuthenticated: boolean;
  darkMode: boolean;
  sidebarOpen: boolean;

  setCurrentTransaction: (tx: Transaction | null) => void;
  addItem: (item: TransactionItem) => void;
  removeItem: (itemId: string) => void;
  setCurrentShift: (shift: CashierShift | null) => void;
  setCurrentUser: (user: User | null) => void;
  setAuthenticated: (auth: boolean) => void;
  toggleDarkMode: () => void;
  toggleSidebar: () => void;
  resetTransaction: () => void;
}

export const useStore = create<POSState>((set) => ({
  currentTransaction: null,
  currentShift: null,
  currentUser: null,
  isAuthenticated: false,
  darkMode: false,
  sidebarOpen: true,

  setCurrentTransaction: (tx) => set({ currentTransaction: tx }),

  addItem: (item) =>
    set((state) => {
      if (!state.currentTransaction) return state;
      const items = [...(state.currentTransaction.items || []), item];
      const subtotal = items.reduce(
        (sum, i) => sum + (i.is_voided ? 0 : i.quantity * i.unit_price),
        0
      );
      const taxTotal = items.reduce(
        (sum, i) => sum + (i.is_voided ? 0 : i.tax_amount),
        0
      );
      const discountTotal = items.reduce(
        (sum, i) => sum + (i.is_voided ? 0 : i.discount_amount),
        0
      );
      return {
        currentTransaction: {
          ...state.currentTransaction,
          items,
          subtotal,
          tax_total: taxTotal,
          discount_total: discountTotal,
          total: subtotal + taxTotal - discountTotal,
          items_count: items.filter((i) => !i.is_voided).length,
        },
      };
    }),

  removeItem: (itemId) =>
    set((state) => {
      if (!state.currentTransaction) return state;
      const items = state.currentTransaction.items.map((i) =>
        i.id === itemId ? { ...i, is_voided: true } : i
      );
      const activeItems = items.filter((i) => !i.is_voided);
      const subtotal = activeItems.reduce(
        (sum, i) => sum + i.quantity * i.unit_price,
        0
      );
      const taxTotal = activeItems.reduce(
        (sum, i) => sum + i.tax_amount,
        0
      );
      return {
        currentTransaction: {
          ...state.currentTransaction,
          items,
          subtotal,
          tax_total: taxTotal,
          total: subtotal + taxTotal,
          items_count: activeItems.length,
        },
      };
    }),

  setCurrentShift: (shift) => set({ currentShift: shift }),
  setCurrentUser: (user) => set({ currentUser: user }),
  setAuthenticated: (auth) => set({ isAuthenticated: auth }),
  toggleDarkMode: () =>
    set((state) => {
      const newMode = !state.darkMode;
      if (typeof document !== "undefined") {
        document.documentElement.classList.toggle("dark", newMode);
      }
      return { darkMode: newMode };
    }),
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  resetTransaction: () => set({ currentTransaction: null }),
}));
