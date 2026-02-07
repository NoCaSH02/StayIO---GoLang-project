const API_BASE = import.meta.env.VITE_API_BASE as string;

export type User = { id: number; email: string; name?: string; role: "USER" | "ADMIN" };

export function getToken() {
  return localStorage.getItem("token") || "";
}

export async function api<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const headers = new Headers(opts.headers || {});
  headers.set("Content-Type", "application/json");

  const token = getToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const res = await fetch(`${API_BASE}${path}`, { ...opts, headers });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `HTTP ${res.status}`);
  }
  const ct = res.headers.get("content-type") || "";
  if (!ct.includes("application/json")) return (undefined as unknown) as T;
  return (await res.json()) as T;
}

export async function apiPublic<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, opts);
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `HTTP ${res.status}`);
  }
  const ct = res.headers.get("content-type") || "";
  if (!ct.includes("application/json")) return (undefined as unknown) as T;
  return (await res.json()) as T;
}

export type Product = {
  id: number;
  category_id: number;
  name: string;
  base_price: string;
  currency: string;
  active: boolean;
  image_url?: string;
  specs?: string;
  description?: any;
};

export type ProductAttribute = {
  id: number;
  name: string;
  data_type: string;
  unit?: string;
  value_string?: string | null;
  value_number?: number | null;
  value_bool?: boolean | null;
};

export type ProductDetail = Product & {
  category_name: string;
  inventory_qty: number;
  attributes: ProductAttribute[];
};

export type Catalog = {
  generated_at: string;
  departments: { id: number; name: string; description?: string }[];
  categories: { id: number; department_id: number; name: string; parent_id?: number | null; children?: any[] }[];
  products: Product[];
};

export type CartItem = {
  id: number;
  cart_id: number;
  product_id: number;
  name: string;
  unit_price: string;
  currency: string;
  quantity: number;
  line_total: string;
  note?: string;
};

export type CartView = {
  cart_id: number;
  status: string;
  items: CartItem[];
  total_amount: string;
  currency: string;
};

export type OrderSummary = {
  id: number;
  status: string;
  total: string;
  currency: string;
  created_at: string;
};

export type OrderItem = {
  product_id: number;
  name: string;
  unit_price: string;
  quantity: number;
  line_total: string;
};

export type OrderEvent = {
  type: string;
  payload: string;
  created_at: string;
};

export type OrderDetail = {
  order_id: number;
  status: string;
  total: string;
  currency: string;
  items: OrderItem[];
  events: OrderEvent[];
};
