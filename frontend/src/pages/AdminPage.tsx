import React from "react";
import { Link } from "react-router-dom";
import { apiPublic, Catalog } from "../api";

type Department = { id: number; name: string; description?: string };
type Category = { id: number; name: string; parent_id?: number | null; department_id: number };
type Product = { id: number; name: string; category_id: number };
type Attribute = { id: number; name: string; data_type: string; unit?: string };

type Notice = { type: "success" | "error"; message: string };

export default function AdminPage() {
  const apiBase = import.meta.env.VITE_API_BASE as string;
  const adminKey = (import.meta.env.VITE_ADMIN_KEY as string) || "";

  const [catalog, setCatalog] = React.useState<Catalog | null>(null);
  const [attributes, setAttributes] = React.useState<Attribute[]>([]);
  const [loading, setLoading] = React.useState(true);
  const [notice, setNotice] = React.useState<Notice | null>(null);

  const [deptName, setDeptName] = React.useState("");
  const [deptDesc, setDeptDesc] = React.useState("");

  const [catDeptId, setCatDeptId] = React.useState<number>(0);
  const [catName, setCatName] = React.useState("");
  const [catParentId, setCatParentId] = React.useState<number | "">("");

  const [attrName, setAttrName] = React.useState("");
  const [attrType, setAttrType] = React.useState("string");
  const [attrUnit, setAttrUnit] = React.useState("");

  const [linkCatId, setLinkCatId] = React.useState<number>(0);
  const [linkAttrId, setLinkAttrId] = React.useState<number>(0);
  const [linkRequired, setLinkRequired] = React.useState(true);
  const [linkFilterable, setLinkFilterable] = React.useState(true);

  const [prodCatId, setProdCatId] = React.useState<number>(0);
  const [prodName, setProdName] = React.useState("");
  const [prodDesc, setProdDesc] = React.useState("");
  const [prodImg, setProdImg] = React.useState("");
  const [prodPrice, setProdPrice] = React.useState<number>(99);
  const [prodCurrency, setProdCurrency] = React.useState("EUR");
  const [prodActive, setProdActive] = React.useState(true);

  const [pavProductId, setPavProductId] = React.useState<number>(0);
  const [pavAttrId, setPavAttrId] = React.useState<number>(0);
  const [pavType, setPavType] = React.useState<"string" | "number" | "bool">("string");
  const [pavString, setPavString] = React.useState("");
  const [pavNumber, setPavNumber] = React.useState<number>(0);
  const [pavBool, setPavBool] = React.useState(false);

  const showNotice = (type: Notice["type"], message: string) => {
    setNotice({ type, message });
    window.setTimeout(() => setNotice(null), 2500);
  };

  const adminFetch = async <T,>(path: string, init: RequestInit = {}) => {
    if (!adminKey) throw new Error("Missing VITE_ADMIN_KEY.");
    const headers = new Headers(init.headers || {});
    headers.set("Content-Type", "application/json");
    headers.set("X-Admin-Key", adminKey);
    const res = await fetch(`${apiBase}${path}`, { ...init, headers });
    if (!res.ok) {
      const text = await res.text().catch(() => "");
      throw new Error(text || `HTTP ${res.status}`);
    }
    const ct = res.headers.get("content-type") || "";
    if (!ct.includes("application/json")) return (undefined as unknown) as T;
    return (await res.json()) as T;
  };

  const loadAll = async () => {
    setLoading(true);
    try {
      const cat = await apiPublic<Catalog>("/catalog");
      setCatalog(cat);

      if (adminKey) {
        const attrs = await adminFetch<Attribute[]>("/admin/attributes");
        setAttributes(attrs || []);
      }
      showNotice("success", "Loaded admin data.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    } finally {
      setLoading(false);
    }
  };

  React.useEffect(() => {
    loadAll();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const departments = (catalog?.departments || []) as Department[];
  const categories = (catalog?.categories || []) as Category[];
  const products = (catalog?.products || []) as Product[];

  React.useEffect(() => {
    if (departments[0] && !catDeptId) setCatDeptId(departments[0].id);
    if (categories[0] && !prodCatId) setProdCatId(categories[0].id);
    if (categories[0] && !linkCatId) setLinkCatId(categories[0].id);
    if (products[0] && !pavProductId) setPavProductId(products[0].id);
    if (attributes[0] && !linkAttrId) setLinkAttrId(attributes[0].id);
    if (attributes[0] && !pavAttrId) setPavAttrId(attributes[0].id);
  }, [departments, categories, products, attributes, catDeptId, prodCatId, linkCatId, linkAttrId, pavProductId, pavAttrId]);

  const createDepartment = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!deptName.trim()) return showNotice("error", "Department name required.");
    try {
      await adminFetch("/admin/departments", {
        method: "POST",
        body: JSON.stringify({ name: deptName.trim(), description: deptDesc.trim() }),
      });
      setDeptName("");
      setDeptDesc("");
      await loadAll();
      showNotice("success", "Department created.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  const createCategory = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!catDeptId) return showNotice("error", "Department is required.");
    if (!catName.trim()) return showNotice("error", "Category name required.");
    try {
      await adminFetch("/admin/categories", {
        method: "POST",
        body: JSON.stringify({
          department_id: catDeptId,
          name: catName.trim(),
          parent_id: catParentId === "" ? null : catParentId,
        }),
      });
      setCatName("");
      setCatParentId("");
      await loadAll();
      showNotice("success", "Category created.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  const createAttribute = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!attrName.trim()) return showNotice("error", "Attribute name required.");
    if (!attrType.trim()) return showNotice("error", "Attribute type required.");
    try {
      await adminFetch("/admin/attributes", {
        method: "POST",
        body: JSON.stringify({
          name: attrName.trim(),
          data_type: attrType.trim(),
          unit: attrUnit.trim(),
        }),
      });
      setAttrName("");
      setAttrUnit("");
      await loadAll();
      showNotice("success", "Attribute created.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  const linkCategoryAttribute = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!linkCatId || !linkAttrId) return showNotice("error", "Category and attribute required.");
    try {
      await adminFetch("/admin/category-attributes", {
        method: "POST",
        body: JSON.stringify({
          category_id: linkCatId,
          attribute_id: linkAttrId,
          is_required: linkRequired,
          filterable: linkFilterable,
        }),
      });
      showNotice("success", "Category attribute linked.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  const createProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!prodCatId) return showNotice("error", "Category is required.");
    if (!prodName.trim()) return showNotice("error", "Product name required.");
    if (!prodPrice || prodPrice <= 0) return showNotice("error", "Price must be > 0.");
    try {
      await adminFetch("/admin/products", {
        method: "POST",
        body: JSON.stringify({
          category_id: prodCatId,
          name: prodName.trim(),
          description: prodDesc.trim(),
          image_url: prodImg.trim() || null,
          base_price: prodPrice,
          currency: prodCurrency.trim(),
          active: prodActive,
        }),
      });
      setProdName("");
      setProdDesc("");
      setProdImg("");
      setProdPrice(99);
      setProdCurrency("EUR");
      setProdActive(true);
      await loadAll();
      showNotice("success", "Product created.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  const setProductAttribute = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!pavProductId || !pavAttrId) return showNotice("error", "Product and attribute required.");

    const payload: Record<string, unknown> = {
      product_id: pavProductId,
      attribute_id: pavAttrId,
    };

    if (pavType === "string") payload.value_string = pavString.trim();
    if (pavType === "number") payload.value_number = pavNumber;
    if (pavType === "bool") payload.value_bool = pavBool;

    try {
      await adminFetch("/admin/product-attributes", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      showNotice("success", "Product attribute set.");
    } catch (e: any) {
      showNotice("error", e?.message || String(e));
    }
  };

  return (
    <div className="bg-dark text-light" style={{ minHeight: "100vh" }}>
      <div className="container py-4">
        <div className="d-flex flex-column flex-md-row align-items-start align-items-md-center justify-content-between gap-3 mb-3">
          <div>
            <h2 className="fw-bold mb-1">Admin</h2>
            <div className="text-secondary small">
              Manage departments, categories, attributes, products, and links.
            </div>
          </div>
          <div className="d-flex gap-2">
            <Link className="btn btn-outline-light" to="/catalog">Back to catalog</Link>
            <button className="btn btn-outline-secondary" onClick={loadAll} disabled={loading}>
              {loading ? "Loading…" : "Refresh"}
            </button>
          </div>
        </div>

        {!adminKey && (
          <div className="alert alert-warning">
            <b>Admin key missing.</b> Add to frontend <code>.env</code>:
            <div className="mt-2">
              <code>VITE_ADMIN_KEY=your-admin-key</code>
            </div>
          </div>
        )}

        {notice && (
          <div className={`alert ${notice.type === "success" ? "alert-success" : "alert-danger"}`}>
            {notice.message}
          </div>
        )}

        <div className="row g-4">
          <div className="col-12 col-lg-6">
            <div className="card bg-dark border border-secondary rounded-4 p-4">
              <h5 className="fw-semibold mb-3 text-white">Create department</h5>
              <form onSubmit={createDepartment} className="row g-3">
                <div className="col-12">
                  <label className="form-label text-white">Name</label>
                  <input className="form-control bg-dark text-light border-secondary" value={deptName} onChange={(e) => setDeptName(e.target.value)} />
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Description</label>
                  <input className="form-control bg-dark text-light border-secondary" value={deptDesc} onChange={(e) => setDeptDesc(e.target.value)} />
                </div>
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Create department</button>
                </div>
              </form>
            </div>

            <div className="card bg-dark border border-secondary rounded-4 p-4 mt-4">
              <h5 className="fw-semibold mb-3 text-white">Create category</h5>
              <form onSubmit={createCategory} className="row g-3">
                <div className="col-12">
                  <label className="form-label text-white">Department</label>
                  <select className="form-select bg-dark text-light border-secondary" value={catDeptId} onChange={(e) => setCatDeptId(Number(e.target.value))}>
                    {departments.map((d) => (
                      <option key={d.id} value={d.id}>{d.name} (#{d.id})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Name</label>
                  <input className="form-control bg-dark text-light border-secondary" value={catName} onChange={(e) => setCatName(e.target.value)} />
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Parent category (optional)</label>
                  <select className="form-select bg-dark text-light border-secondary" value={catParentId} onChange={(e) => setCatParentId(e.target.value ? Number(e.target.value) : "")}>
                    <option value="">None</option>
                    {categories.map((c) => (
                      <option key={c.id} value={c.id}>{c.name} (#{c.id})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Create category</button>
                </div>
              </form>
            </div>

            <div className="card bg-dark border border-secondary rounded-4 p-4 mt-4">
              <h5 className="fw-semibold mb-3 text-white">Create attribute</h5>
              <form onSubmit={createAttribute} className="row g-3">
                <div className="col-12">
                  <label className="form-label text-white">Name</label>
                  <input className="form-control bg-dark text-light border-secondary" value={attrName} onChange={(e) => setAttrName(e.target.value)} />
                </div>
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Type</label>
                  <select className="form-select bg-dark text-light border-secondary" value={attrType} onChange={(e) => setAttrType(e.target.value)}>
                    <option value="string">string</option>
                    <option value="number">number</option>
                    <option value="bool">bool</option>
                  </select>
                </div>
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Unit (optional)</label>
                  <input className="form-control bg-dark text-light border-secondary" value={attrUnit} onChange={(e) => setAttrUnit(e.target.value)} />
                </div>
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Create attribute</button>
                </div>
              </form>
            </div>
          </div>

          <div className="col-12 col-lg-6">
            <div className="card bg-dark border border-secondary rounded-4 p-4">
              <h5 className="fw-semibold mb-3 text-white">Create product</h5>
              <form onSubmit={createProduct} className="row g-3">
                <div className="col-12">
                  <label className="form-label text-white">Category</label>
                  <select className="form-select bg-dark text-light border-secondary" value={prodCatId} onChange={(e) => setProdCatId(Number(e.target.value))}>
                    {categories.map((c) => (
                      <option key={c.id} value={c.id}>{c.name} (#{c.id})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Name</label>
                  <input className="form-control bg-dark text-light border-secondary" value={prodName} onChange={(e) => setProdName(e.target.value)} />
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Description</label>
                  <textarea className="form-control bg-dark text-light border-secondary" rows={3} value={prodDesc} onChange={(e) => setProdDesc(e.target.value)} />
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Image URL</label>
                  <input className="form-control bg-dark text-light border-secondary" value={prodImg} onChange={(e) => setProdImg(e.target.value)} />
                </div>
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Base price</label>
                  <input type="number" step="0.01" min="0" className="form-control bg-dark text-light border-secondary" value={prodPrice} onChange={(e) => setProdPrice(Number(e.target.value))} />
                </div>
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Currency</label>
                  <input className="form-control bg-dark text-light border-secondary" value={prodCurrency} onChange={(e) => setProdCurrency(e.target.value)} />
                </div>
                <div className="col-12">
                  <div className="form-check">
                    <input className="form-check-input" type="checkbox" id="prodActive" checked={prodActive} onChange={(e) => setProdActive(e.target.checked)} />
                    <label className="form-check-label text-white" htmlFor="prodActive">Active (visible in catalog)</label>
                  </div>
                </div>
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Create product</button>
                </div>
              </form>
            </div>

            <div className="card bg-dark border border-secondary rounded-4 p-4 mt-4">
              <h5 className="fw-semibold mb-3 text-white">Link category attribute</h5>
              <form onSubmit={linkCategoryAttribute} className="row g-3">
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Category</label>
                  <select className="form-select bg-dark text-light border-secondary" value={linkCatId} onChange={(e) => setLinkCatId(Number(e.target.value))}>
                    {categories.map((c) => (
                      <option key={c.id} value={c.id}>{c.name} (#{c.id})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12 col-md-6">
                  <label className="form-label text-white">Attribute</label>
                  <select className="form-select bg-dark text-light border-secondary" value={linkAttrId} onChange={(e) => setLinkAttrId(Number(e.target.value))}>
                    {attributes.map((a) => (
                      <option key={a.id} value={a.id}>{a.name} ({a.data_type})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <div className="form-check">
                    <input className="form-check-input" type="checkbox" id="linkReq" checked={linkRequired} onChange={(e) => setLinkRequired(e.target.checked)} />
                    <label className="form-check-label text-white" htmlFor="linkReq">Required</label>
                  </div>
                  <div className="form-check mt-2">
                    <input className="form-check-input" type="checkbox" id="linkFilter" checked={linkFilterable} onChange={(e) => setLinkFilterable(e.target.checked)} />
                    <label className="form-check-label text-white" htmlFor="linkFilter">Filterable</label>
                  </div>
                </div>
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Link attribute</button>
                </div>
              </form>
            </div>

            <div className="card bg-dark border border-secondary rounded-4 p-4 mt-4">
              <h5 className="fw-semibold mb-3 text-white">Set product attribute value</h5>
              <form onSubmit={setProductAttribute} className="row g-3">
                <div className="col-12">
                  <label className="form-label text-white">Product</label>
                  <select className="form-select bg-dark text-light border-secondary" value={pavProductId} onChange={(e) => setPavProductId(Number(e.target.value))}>
                    {products.map((p) => (
                      <option key={p.id} value={p.id}>{p.name} (#{p.id})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Attribute</label>
                  <select className="form-select bg-dark text-light border-secondary" value={pavAttrId} onChange={(e) => setPavAttrId(Number(e.target.value))}>
                    {attributes.map((a) => (
                      <option key={a.id} value={a.id}>{a.name} ({a.data_type})</option>
                    ))}
                  </select>
                </div>
                <div className="col-12">
                  <label className="form-label text-white">Value type</label>
                  <select className="form-select bg-dark text-light border-secondary" value={pavType} onChange={(e) => setPavType(e.target.value as "string" | "number" | "bool")}>
                    <option value="string">string</option>
                    <option value="number">number</option>
                    <option value="bool">bool</option>
                  </select>
                </div>
                {pavType === "string" && (
                  <div className="col-12">
                    <label className="form-label text-white">Value</label>
                    <input className="form-control bg-dark text-light border-secondary" value={pavString} onChange={(e) => setPavString(e.target.value)} />
                  </div>
                )}
                {pavType === "number" && (
                  <div className="col-12">
                    <label className="form-label text-white">Value</label>
                    <input type="number" className="form-control bg-dark text-light border-secondary" value={pavNumber} onChange={(e) => setPavNumber(Number(e.target.value))} />
                  </div>
                )}
                {pavType === "bool" && (
                  <div className="col-12">
                    <div className="form-check">
                      <input className="form-check-input" type="checkbox" id="pavBool" checked={pavBool} onChange={(e) => setPavBool(e.target.checked)} />
                      <label className="form-check-label text-white" htmlFor="pavBool">True / False</label>
                    </div>
                  </div>
                )}
                <div className="col-12">
                  <button className="btn btn-primary" type="submit">Save attribute value</button>
                </div>
              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
