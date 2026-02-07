import React from "react";
import { useParams, Link } from "react-router-dom";
import { apiPublic, ProductDetail } from "../api";
import { useCart } from "../cart";

function formatDesc(d: any) {
  if (!d) return "";
  if (typeof d === "string") return d;
  try { return JSON.stringify(d, null, 2); } catch { return ""; }
}

export default function ProductPage() {
  const { id } = useParams();
  const pid = Number(id);
  const { add } = useCart();

  const [loading, setLoading] = React.useState(true);
  const [err, setErr] = React.useState("");
  const [p, setP] = React.useState<ProductDetail | null>(null);
  const [qty, setQty] = React.useState(1);
  const [toast, setToast] = React.useState("");

  React.useEffect(() => {
    (async () => {
      setErr("");
      setLoading(true);
      try {
        const prod = await apiPublic<ProductDetail>(`/products/${pid}`);
        setP(prod);
      } catch (e: any) {
        setErr(e?.message || String(e));
      } finally {
        setLoading(false);
      }
    })();
  }, [pid]);

  const onAdd = async () => {
    if (!p) return;
    try {
      await add(p.id, qty);
      setToast("✅ Added to cart");
      window.setTimeout(() => setToast(""), 1800);
    } catch {
      setToast("❌ Failed to add");
      window.setTimeout(() => setToast(""), 1800);
    }
  };

  if (loading) {
    return (
      <div className="container py-5 text-light">
        <div className="card bg-dark border border-secondary rounded-4 p-4">
          Loading product…
        </div>
      </div>
    );
  }

  if (err || !p) {
    return (
      <div className="container py-5">
        <div className="alert alert-danger">{err || "Not found"}</div>
        <Link className="btn btn-outline-light" to="/catalog">Back to catalog</Link>
      </div>
    );
  }

  const img = p.image_url || `https://picsum.photos/seed/product-${p.id}/1200/700`;
  const desc = formatDesc(p.description);
  const attrs = p.attributes || [];
  const hasInventory = typeof p.inventory_qty === "number";
  const inStock = hasInventory ? p.inventory_qty > 0 : true;

  return (
    <div className="bg-dark text-light">
      {/* HERO */}
      <div className="container py-4">
        <div className="product-hero rounded-4 p-3 p-md-4">
          <div className="row g-4">
            {/* Image */}
            <div className="col-12 col-lg-7">
              <img
                src={img}
                alt={p.name}
                className="w-100 rounded-4"
                style={{ maxHeight: 420, objectFit: "cover" }}
              />
            </div>

            {/* Sticky buy box */}
            <div className="col-12 col-lg-5">
              <div className="card bg-dark border border-secondary rounded-4 p-3 sticky-box">
                <h2 className="fw-bold mb-2 text-white">{p.name}</h2>

                <div className="d-flex align-items-center gap-2 mb-3">
                  <span className="badge price-xl rounded-pill px-3 py-2 fs-6">
                    {p.base_price} {p.currency}
                  </span>
                  <span className="badge bg-secondary">ID #{p.id}</span>
                  <span className="badge bg-secondary">Cat {p.category_id}</span>
                </div>

                <div className="kv d-flex justify-content-between">
                  <span className="text-secondary">Availability</span>
                  <span className={inStock ? "text-success" : "text-danger"}>
                    {inStock ? "In stock" : "Out of stock"}
                  </span>
                </div>

                <div className="kv d-flex justify-content-between">
                  <span className="text-secondary">Currency</span>
                  <span className="text-white">{p.currency}</span>
                </div>

                <div className="kv d-flex justify-content-between">
                  <span className="text-secondary">Category</span>
                  <span className="text-white">{p.category_name}</span>
                </div>

                {hasInventory && (
                  <div className="kv d-flex justify-content-between">
                    <span className="text-secondary">Inventory</span>
                    <span className="text-white">{p.inventory_qty}</span>
                  </div>
                )}

                <div className="kv d-flex justify-content-between align-items-center">
                  <span className="text-secondary">Quantity</span>
                  <div className="input-group" style={{ width: 140 }}>
                    <button
                      className="btn btn-outline-light"
                      onClick={() => setQty(q => Math.max(1, q - 1))}
                    >−</button>
                    <input
                      className="form-control bg-dark text-light text-center border-secondary"
                      value={qty}
                      onChange={(e) => setQty(Math.max(1, Number(e.target.value) || 1))}
                    />
                    <button
                      className="btn btn-outline-light"
                      onClick={() => setQty(q => q + 1)}
                    >+</button>
                  </div>
                </div>

                <button className="btn btn-primary btn-lg w-100 mt-3" onClick={onAdd} disabled={!inStock}>
                  + Add to cart
                </button>

                <Link to="/cart" className="btn btn-outline-light w-100 mt-2">
                  View cart
                </Link>
              </div>
            </div>
          </div>
        </div>

        {/* DETAILS */}
        <div className="row g-4 mt-3">
          <div className="col-12 col-lg-8">
            <div className="card bg-dark border border-secondary rounded-4 p-4">
              <h4 className="fw-semibold mb-3 text-white">Description</h4>
              <p className="text-secondary mb-0">
                {desc || "No description yet. Add one from admin."}
              </p>
            </div>

            {attrs.length > 0 && (
              <div className="card bg-dark border border-secondary rounded-4 p-4 mt-3">
                <h5 className="fw-semibold mb-3 text-white">Attributes</h5>
                <div className="d-flex flex-column gap-2">
                  {attrs.map((a) => {
                    let val = "";
                    if (a.value_string != null) val = a.value_string;
                    else if (a.value_number != null) val = String(a.value_number);
                    else if (a.value_bool != null) val = a.value_bool ? "Yes" : "No";
                    const unit = a.unit ? ` ${a.unit}` : "";
                    return (
                      <div key={a.id} className="d-flex justify-content-between border-bottom border-secondary pb-2">
                        <span className="text-secondary">{a.name}</span>
                        <span className="text-white">{val}{unit}</span>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}

            {p.specs && (
              <div className="card bg-dark border border-secondary rounded-4 p-4 mt-3">
                <h5 className="fw-semibold mb-3 text-white">Specifications</h5>
                <pre className="text-secondary small mb-0">
                  {p.specs.split(";").join("\n")}
                </pre>
              </div>
            )}
          </div>

          <div className="col-12 col-lg-4">
            <div className="card bg-dark border border-secondary rounded-4 p-4">
              <h5 className="fw-semibold mb-3 text-white">Why this product?</h5>
              <ul className="text-secondary small mb-0">
                <li>Fast checkout</li>
                <li>Secure payments</li>
                <li>Instant cart update</li>
                <li>Admin-managed catalog</li>
              </ul>
            </div>
          </div>
        </div>

        {/* Toast */}
        {toast && (
          <div className="position-fixed bottom-0 start-50 translate-middle-x mb-4" style={{ zIndex: 9999 }}>
            <div className="card bg-black text-light border border-secondary px-3 py-2 shadow">
              <span className="small">{toast}</span>
            </div>
          </div>
        )}

        <div className="text-center text-secondary small mt-4 pb-4">
          <Link to="/catalog" className="text-decoration-none text-secondary">
            ← Back to catalog
          </Link>
        </div>
      </div>
    </div>
  );
}
