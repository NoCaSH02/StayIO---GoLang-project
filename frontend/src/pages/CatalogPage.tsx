import React from "react";
import { Link } from "react-router-dom";
import { apiPublic, Catalog, Product } from "../api";
import { useCart } from "../cart";

type Category = { id: number; name: string };

function formatDesc(d: any) {
  if (!d) return "";
  if (typeof d === "string") return d;
  try { return JSON.stringify(d); } catch { return ""; }
}

export default function CatalogPage() {
  const { add } = useCart();

  const [loading, setLoading] = React.useState(true);
  const [err, setErr] = React.useState("");

  const [products, setProducts] = React.useState<Product[]>([]);
  const [categories, setCategories] = React.useState<Category[]>([]);
  const [selectedCategoryId, setSelectedCategoryId] = React.useState<number | "ALL">("ALL");

  const [q, setQ] = React.useState("");
  const [toast, setToast] = React.useState<string>("");

  const load = async () => {
    setErr("");
    setLoading(true);
    try {
      const cat = await apiPublic<Catalog>("/catalog");
      const prods = (cat.products || []).filter(p => p.active !== false);

      setProducts(prods);
      setCategories((cat.categories || []).map(c => ({ id: c.id, name: c.name })));
    } catch (e: any) {
      setErr(e?.message || String(e));
    } finally {
      setLoading(false);
    }
  };

  React.useEffect(() => {
    load();
  }, []);

  const filtered = products
    .filter(p => selectedCategoryId === "ALL" ? true : p.category_id === selectedCategoryId)
    .filter(p => {
      const hay = `${p.name} ${formatDesc(p.description)} ${(p.specs || "")}`.toLowerCase();
      return hay.includes(q.toLowerCase());
    });

  const onAdd = async (p: Product) => {
    try {
      await add(p.id, 1);
      setToast(`✅ Added: ${p.name}`);
      window.setTimeout(() => setToast(""), 1800);
    } catch {
      setToast("❌ Failed to add to cart");
      window.setTimeout(() => setToast(""), 1800);
    }
  };

  return (
    <div className="bg-dark text-light">
      {/* HERO */}
      <div className="container py-4">
        <div className="hero-grad rounded-4 p-4 p-md-5">
          <div className="d-flex flex-column flex-md-row align-items-start align-items-md-center gap-4">
            <div className="flex-grow-1">
              <div className="d-inline-flex align-items-center gap-2 mb-2">
                <span className="badge badge-soft rounded-pill px-3 py-2">⚡ Fast catalog</span>
                <span className="badge badge-soft rounded-pill px-3 py-2">🏨 Cart ready</span>
                <span className="badge badge-soft rounded-pill px-3 py-2">🔐 Auth</span>
              </div>

              <h1 className="display-6 fw-bold mb-2">
                Browse products like a premium store
              </h1>
              <p className="text-secondary mb-0">
                Search, filter, open details, add to cart
              </p>
            </div>

            <div className="d-flex gap-2">
              <button className="btn btn-outline-light" onClick={load} disabled={loading}>
                {loading ? "Loading..." : "Refresh"}
              </button>
              <Link className="btn btn-primary" to="/cart">
                Go to Cart
              </Link>
            </div>
          </div>

          {/* Controls */}
          <div className="row g-3 mt-4 align-items-end">
            <div className="col-12 col-md-7">
              <label className="form-label text-secondary small mb-1">Search</label>
              <div className="input-group border border-secondary rounded-3 overflow-hidden search-glow">
                <span className="input-group-text bg-dark text-secondary border-0">🔎</span>
                <input
                  className="form-control bg-dark text-light border-0"
                  placeholder="iPhone, headphones, laptop..."
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                />
                {q && (
                  <button className="btn btn-outline-secondary" onClick={() => setQ("")}>
                    Clear
                  </button>
                )}
              </div>
            </div>

            <div className="col-12 col-md-3">
              <label className="form-label text-secondary small mb-1">Category</label>
              <select
                className="form-select bg-dark text-light border-secondary"
                value={selectedCategoryId}
                onChange={(e) => {
                  const v = e.target.value;
                  setSelectedCategoryId(v === "ALL" ? "ALL" : Number(v));
                }}
              >
                <option value="ALL">All categories</option>
                {categories.map(c => (
                  <option key={c.id} value={c.id}>{c.name} (#{c.id})</option>
                ))}
              </select>
            </div>

            <div className="col-12 col-md-2">
              <div className="text-secondary small">Results</div>
              <div className="fw-bold">{loading ? "…" : filtered.length}</div>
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

        {/* Error */}
        {err && (
          <div className="alert alert-danger mt-4">
            {err}
          </div>
        )}

        {/* Grid */}
        <div className="mt-4">
          {loading ? (
            <div className="row g-3">
              {Array.from({ length: 8 }).map((_, i) => (
                <div className="col-12 col-sm-6 col-lg-3" key={i}>
                  <div className="card-product rounded-4 p-3">
                    <div className="bg-secondary rounded-4" style={{ height: 180, opacity: 0.25 }} />
                    <div className="mt-3 bg-secondary rounded" style={{ height: 14, width: "70%", opacity: 0.25 }} />
                    <div className="mt-2 bg-secondary rounded" style={{ height: 12, width: "45%", opacity: 0.2 }} />
                    <div className="mt-3 d-flex gap-2">
                      <div className="bg-secondary rounded" style={{ height: 34, width: "55%", opacity: 0.18 }} />
                      <div className="bg-secondary rounded" style={{ height: 34, width: "35%", opacity: 0.18 }} />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          ) : filtered.length === 0 ? (
            <div className="card bg-dark border border-secondary rounded-4 p-4 text-center">
              <div className="display-6">🕵️‍♂️</div>
              <h4 className="mt-2">Няма резултати</h4>
              <p className="text-secondary mb-3">
                Try different keywords or reset the filters.
              </p>
              <button className="btn btn-outline-light" onClick={() => { setQ(""); setSelectedCategoryId("ALL"); }}>
                Reset filters
              </button>
            </div>
          ) : (
            <div className="row g-3">
              {filtered.map((p) => {
                const desc = formatDesc(p.description);

                console.log(p)
                const img = p.image_url || `https://picsum.photos/seed/prod-${p.id}/800/500`;

                return (
                  <div className="col-12 col-sm-6 col-lg-3" key={p.id}>
                    <Link
                      to={`/product/${p.id}`}
                      className="card-product rounded-4 h-100 text-decoration-none text-light d-block"
                    >
                      <img src={img} alt={p.name} className="w-100 thumb" />

                      <div className="p-3 d-flex flex-column h-100">
                        <div className="d-flex justify-content-between align-items-start gap-2">
                          <h5 className="mb-1 fw-semibold" style={{ lineHeight: 1.2 }}>
                            {p.name}
                          </h5>
                          <span className="badge pill-price rounded-pill px-3 py-2">
                            {p.base_price} {p.currency}
                          </span>
                        </div>

                        <div className="d-flex gap-2 align-items-center mb-2">
                          <span className="badge badge-soft rounded-pill"># {p.id}</span>
                          <span className="badge badge-soft rounded-pill">Cat {p.category_id}</span>
                        </div>

                        <p className="text-secondary small line-clamp-2 mb-3">
                          {desc || "No description yet — add one from admin."}
                        </p>

                        <div className="mt-auto d-flex gap-2">
                          <Link to={`/product/${p.id}`} className="btn btn-outline-light flex-grow-1">
                            Details
                          </Link>
                          <button className="btn btn-primary" onClick={() => onAdd(p)}>
                            + Add
                          </button>
                        </div>
                      </div>
                    </Link>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div >
  );
}
