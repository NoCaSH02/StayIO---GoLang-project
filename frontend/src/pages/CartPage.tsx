import React from "react";
import { Link } from "react-router-dom";
import { useCart } from "../cart";

export default function CartPage() {
  const { cartId, cart, refresh, setQty, remove, clearLocal } = useCart();
  const [toast, setToast] = React.useState("");

  const showToast = (m: string) => {
    setToast(m);
    window.setTimeout(() => setToast(""), 1600);
  };

  const dec = async (itemId: number, current: number) => {
    const next = Math.max(1, current - 1);
    await setQty(itemId, next);
    showToast("✅ Updated");
  };

  const inc = async (itemId: number, current: number) => {
    await setQty(itemId, current + 1);
    showToast("✅ Updated");
  };

  const onRemove = async (itemId: number) => {
    await remove(itemId);
    showToast("🗑️ Removed");
  };

  const items = cart?.items || [];
  const total = cart?.total_amount || "0";
  const currency = cart?.currency || "EUR";

  return (
    <div className="bg-dark text-light" style={{ minHeight: "100vh" }}>
      <div className="container py-4">
        {/* Header */}
        <div className="d-flex flex-column flex-md-row align-items-start align-items-md-center justify-content-between gap-3 mb-3">
          <div>
            <h2 className="fw-bold mb-1">Your Cart</h2>
            <div className="text-secondary small">
              Cart ID: <span className="text-light">{cartId ?? "—"}</span>
              {cart?.status ? (
                <>
                  {" "}• Status: <span className="text-light">{cart.status}</span>
                </>
              ) : null}
            </div>
          </div>

          <div className="d-flex gap-2">
            <button
              className="btn btn-outline-light"
              onClick={() => refresh().then(() => showToast("🔄 Refreshed")).catch(() => { })}
            >
              Refresh
            </button>
            <button
              className="btn btn-outline-danger"
              onClick={() => { clearLocal(); showToast("🧹 Cart reset"); }}
            >
              Reset
            </button>
            <Link className="btn btn-primary" to="/catalog">
              Continue shopping
            </Link>
          </div>
        </div>

        {/* Empty state */}
        {!cartId ? (
          <div className="card bg-dark border border-secondary rounded-4 p-4 text-center">
            <div className="display-6">🏨</div>
            <h4 className="mt-2">Cart is empty</h4>
            <p className="text-secondary mb-3">
              Add some products from the catalog.
            </p>
            <Link className="btn btn-primary" to="/catalog">
              Go to catalog
            </Link>
          </div>
        ) : items.length === 0 ? (
          <div className="card bg-dark border border-secondary rounded-4 p-4 text-center">
            <div className="display-6">🕳️</div>
            <h4 className="mt-2">No items yet</h4>
            <p className="text-secondary mb-3">
              Your cart is created, but it’s empty.
            </p>
            <Link className="btn btn-primary" to="/catalog">
              Add products
            </Link>
          </div>
        ) : (
          <div className="row g-3">
            {/* Items */}
            <div className="col-12 col-lg-8">
              <div className="d-flex flex-column gap-3">
                {items.map((it) => (
                  <div
                    key={it.id}
                    className="card bg-dark border border-secondary rounded-4 overflow-hidden"
                  >
                    <div className="card-body p-3 p-md-4">
                      <div className="d-flex flex-column flex-md-row gap-3">

                        {/* Info */}
                        <div className="flex-grow-1">
                          <div className="d-flex justify-content-between gap-3">
                            <div>
                              <h5 className="fw-semibold mb-1 text-white">{it.name}</h5>
                              <div className="text-secondary small">
                                Product #{it.product_id} • Item #{it.id}
                              </div>
                            </div>

                            <div className="text-end">
                              <div className="text-secondary small">Line total</div>
                              <div className="fw-bold text-white">
                                {it.line_total} {it.currency}
                              </div>
                            </div>
                          </div>

                          {/* Price + qty */}
                          <div className="d-flex flex-column flex-md-row align-items-start align-items-md-center justify-content-between gap-3 mt-3">
                            <div className="text-secondary small">
                              Unit:{" "}
                              <span className="text-light fw-semibold">
                                {it.unit_price} {it.currency}
                              </span>
                            </div>

                            <div className="d-flex align-items-center gap-2">
                              <div className="input-group" style={{ width: 160 }}>
                                <button
                                  className="btn btn-outline-light"
                                  onClick={() => dec(it.id, it.quantity)}
                                >
                                  −
                                </button>
                                <input
                                  className="form-control bg-dark text-light text-center border-secondary"
                                  value={it.quantity}
                                  onChange={(e) => {
                                    const v = Math.max(1, Number(e.target.value) || 1);
                                    setQty(it.id, v).then(() => showToast("✅ Updated")).catch(() => { });
                                  }}
                                />
                                <button
                                  className="btn btn-outline-light"
                                  onClick={() => inc(it.id, it.quantity)}
                                >
                                  +
                                </button>
                              </div>

                              <button
                                className="btn btn-outline-danger"
                                onClick={() => onRemove(it.id)}
                              >
                                Remove
                              </button>
                            </div>
                          </div>

                          {it.note ? (
                            <div className="mt-3 text-secondary small">
                              Note: <span className="text-light">{it.note}</span>
                            </div>
                          ) : null}
                        </div>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>

            {/* Summary */}
            <div className="col-12 col-lg-4">
              <div className="card bg-dark border border-secondary rounded-4 p-4 position-sticky" style={{ top: 16 }}>
                <h5 className="fw-semibold mb-3 text-white">Order summary</h5>

                <div className="d-flex justify-content-between text-secondary">
                  <span>Items</span>
                  <span className="text-white">{items.reduce((s, x) => s + (x.quantity || 0), 0)}</span>
                </div>

                <div className="d-flex justify-content-between text-secondary mt-2">
                  <span>Currency</span>
                  <span className="text-white">{currency}</span>
                </div>

                <hr className="border-secondary my-3" />

                <div className="d-flex justify-content-between align-items-center">
                  <span className="text-secondary">Total</span>
                  <span className="fs-4 fw-bold text-white">{total} {currency}</span>
                </div>

                <Link className="btn btn-primary btn-lg w-100 mt-3" to="/checkout">
                  Checkout
                </Link>

                <Link className="btn btn-outline-light w-100 mt-2" to="/catalog">
                  Add more items
                </Link>

                <p className="text-secondary small mt-3 mb-0">
                  Tip: quantity updates happen instantly via your backend endpoints.
                </p>
              </div>
            </div>
          </div>
        )}

        {/* Toast */}
        {toast && (
          <div className="position-fixed bottom-0 start-50 translate-middle-x mb-4" style={{ zIndex: 9999 }}>
            <div className="card bg-black text-light border border-secondary px-3 py-2 shadow">
              <span className="small">{toast}</span>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
