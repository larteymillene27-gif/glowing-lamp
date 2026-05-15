const API_BASE = process.env.NEXT_PUBLIC_API_URL || "/api/v1";

class APIClient {
  private token: string | null = null;

  setToken(token: string) {
    this.token = token;
    if (typeof window !== "undefined") {
      localStorage.setItem("auth_token", token);
    }
  }

  getToken(): string | null {
    if (this.token) return this.token;
    if (typeof window !== "undefined") {
      this.token = localStorage.getItem("auth_token");
    }
    return this.token;
  }

  clearToken() {
    this.token = null;
    if (typeof window !== "undefined") {
      localStorage.removeItem("auth_token");
    }
  }

  private async request<T>(
    path: string,
    options: RequestInit = {}
  ): Promise<T> {
    const token = this.getToken();
    const headers: Record<string, string> = {
      "Content-Type": "application/json",
      ...(options.headers as Record<string, string>),
    };

    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }

    const response = await fetch(`${API_BASE}${path}`, {
      ...options,
      headers,
    });

    if (response.status === 401) {
      this.clearToken();
      if (typeof window !== "undefined") {
        window.location.href = "/login";
      }
    }

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error?.message || "Request failed");
    }

    return data;
  }

  async get<T>(path: string, params?: Record<string, string>): Promise<T> {
    const query = params
      ? "?" + new URLSearchParams(params).toString()
      : "";
    return this.request<T>(`${path}${query}`);
  }

  async post<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>(path, {
      method: "POST",
      body: body ? JSON.stringify(body) : undefined,
    });
  }

  async put<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>(path, {
      method: "PUT",
      body: body ? JSON.stringify(body) : undefined,
    });
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>(path, { method: "DELETE" });
  }

  // Auth
  login(username: string, password: string) {
    return this.post<{ data: { token: string; user: unknown } }>(
      "/auth/login",
      { username, password }
    );
  }

  // POS
  createTransaction(data: unknown) {
    return this.post("/transactions", data);
  }
  getTransaction(id: string) {
    return this.get(`/transactions/${id}`);
  }
  addItem(transactionId: string, item: unknown) {
    return this.post(`/transactions/${transactionId}/items`, item);
  }
  removeItem(transactionId: string, itemId: string) {
    return this.delete(`/transactions/${transactionId}/items/${itemId}`);
  }
  addPayment(transactionId: string, payment: unknown) {
    return this.post(`/transactions/${transactionId}/payments`, payment);
  }
  completeTransaction(transactionId: string) {
    return this.post(`/transactions/${transactionId}/complete`);
  }
  voidTransaction(transactionId: string) {
    return this.post(`/transactions/${transactionId}/void`);
  }

  // Inventory
  listProducts(params?: Record<string, string>) {
    return this.get("/products", params);
  }
  searchProducts(query: string) {
    return this.get("/products/search", { q: query });
  }
  getProductByBarcode(barcode: string) {
    return this.get(`/products/barcode/${barcode}`);
  }

  // Customers
  searchCustomers(query: string) {
    return this.get("/customers/search", { q: query });
  }
  getCustomerByMember(number: string) {
    return this.get(`/customers/member/${number}`);
  }

  // Shifts
  openShift(data: unknown) {
    return this.post("/shifts/open", data);
  }
  closeShift(shiftId: string, data: unknown) {
    return this.post(`/shifts/${shiftId}/close`, data);
  }
  cashDrop(shiftId: string, data: unknown) {
    return this.post(`/shifts/${shiftId}/cash-drop`, data);
  }
}

export const api = new APIClient();
