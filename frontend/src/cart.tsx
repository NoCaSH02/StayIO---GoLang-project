import React from "react";
import { api, CartView } from "./api";

type CartCtx = {
  cartId: number | null;
  cart: CartView | null;
  refresh: () => Promise<void>;
  add: (productId: number, quantity?: number, note?: string) => Promise<void>;
  setQty: (itemId: number, quantity: number) => Promise<void>;
  remove: (itemId: number) => Promise<void>;
  clearLocal: () => void;
};

const Ctx = React.createContext<CartCtx | null>(null);

function getStoredCartId(): number | null {
  const raw = localStorage.getItem("cart_id");
  if (!raw) return null;
  const n = Number(raw);
  return Number.isFinite(n) && n > 0 ? n : null;
}

function isCartNotFound(err: unknown): boolean {
  const msg = err instanceof Error ? err.message : String(err || "");
  return msg.includes("cart not found") || msg.includes("404");
}

export function CartProvider({ children }: { children: React.ReactNode }) {
  const [cartId, setCartId] = React.useState<number | null>(getStoredCartId);
  const [cart, setCart] = React.useState<CartView | null>(null);

  const resetCart = () => {
    localStorage.removeItem("cart_id");
    setCartId(null);
    setCart(null);
  };

  const createCart = async () => {
    const res = await api<{ cart_id: number }>("/cart", { method: "POST" });
    localStorage.setItem("cart_id", String(res.cart_id));
    setCartId(res.cart_id);
    return res.cart_id;
  };

  const ensureCart = async () => {
    if (cartId) return cartId;
    return createCart();
  };

  const refresh = async () => {
    if (!cartId) {
      setCart(null);
      return;
    }
    try {
      const view = await api<CartView>(`/cart/${cartId}`);
      setCart(view);
    } catch (err) {
      if (isCartNotFound(err)) {
        resetCart();
        return;
      }
      throw err;
    }
  };

  const add = async (productId: number, quantity = 1, note = "") => {
    let id = await ensureCart();
    try {
      await api(`/cart/${id}/items`, {
        method: "POST",
        body: JSON.stringify({ product_id: productId, quantity, note }),
      });
    } catch (err) {
      if (isCartNotFound(err)) {
        resetCart();
        id = await ensureCart();
        await api(`/cart/${id}/items`, {
          method: "POST",
          body: JSON.stringify({ product_id: productId, quantity, note }),
        });
      } else {
        throw err;
      }
    }
    await refresh();
  };

  const setQty = async (itemId: number, quantity: number) => {
    if (!cartId) return;
    try {
      await api(`/cart/${cartId}/items/${itemId}`, {
        method: "PUT",
        body: JSON.stringify({ quantity }),
      });
      await refresh();
    } catch (err) {
      if (isCartNotFound(err)) {
        resetCart();
        return;
      }
      throw err;
    }
  };

  const remove = async (itemId: number) => {
    if (!cartId) return;
    try {
      await api(`/cart/${cartId}/items/${itemId}`, { method: "DELETE" });
      await refresh();
    } catch (err) {
      if (isCartNotFound(err)) {
        resetCart();
        return;
      }
      throw err;
    }
  };

  const clearLocal = () => {
    resetCart();
  };

  React.useEffect(() => {
    refresh().catch(() => {});
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cartId]);

  return (
    <Ctx.Provider value={{ cartId, cart, refresh, add, setQty, remove, clearLocal }}>
      {children}
    </Ctx.Provider>
  );
}

export function useCart() {
  const v = React.useContext(Ctx);
  if (!v) throw new Error("CartProvider missing");
  return v;
}
