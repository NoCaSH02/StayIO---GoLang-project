import React from "react";
import { Link } from "react-router-dom";
import { api, OrderDetail, OrderSummary } from "../api";

export default function OrdersPage() {
  const [orders, setOrders] = React.useState<OrderSummary[]>([]);
  const [selectedId, setSelectedId] = React.useState<number | null>(null);
  const [detail, setDetail] = React.useState<OrderDetail | null>(null);
  const [loading, setLoading] = React.useState(false);
  const [err, setErr] = React.useState("");

  const loadOrders = async () => {
    setLoading(true);
    setErr("");
    try {
      const res = await api<OrderSummary[]>("/orders");
      setOrders(res || []);
      if (res?.[0]) {
        setSelectedId(res[0].id);
      }
    } catch (e: any) {
      setErr(e?.message || String(e));
    } finally {
      setLoading(false);
    }
  };

  const loadDetail = async (id: number) => {
    setLoading(true);
    setErr("");
    try {
      const res = await api<OrderDetail>(`/orders/${id}`);
      setDetail(res);
    } catch (e: any) {
      setErr(e?.message || String(e));
    } finally {
      setLoading(false);
    }
  };

  React.useEffect(() => {
    loadOrders();
  }, []);

  React.useEffect(() => {
    if (selectedId) loadDetail(selectedId);
  }, [selectedId]);

  return (
    <div className="bg-dark text-light" style={{ minHeight: "100vh" }}>
      <div className="container py-4">
        <div className="d-flex flex-column flex-md-row align-items-start align-items-md-center justify-content-between gap-3 mb-3">
          <div>
            <h2 className="fw-bold mb-1">My Orders</h2>
            <div className="text-secondary small">Track your order status and items.</div>
          </div>
          <div className="d-flex gap-2">
            <Link className="btn btn-outline-light" to="/catalog">Back to catalog</Link>
            <button className="btn btn-outline-secondary" onClick={loadOrders} disabled={loading}>
              {loading ? "Loading…" : "Refresh"}
            </button>
          </div>
        </div>

        {err && <div className="alert alert-danger">{err}</div>}

        {orders.length === 0 ? (
          <div className="card bg-dark border border-secondary rounded-4 p-4 text-center">
            <div className="display-6">🧾</div>
            <h4 className="mt-2">No orders yet</h4>
            <p className="text-secondary mb-3">Complete a checkout to see it here.</p>
            <Link className="btn btn-primary" to="/catalog">Go to catalog</Link>
          </div>
        ) : (
          <div className="row g-3">
            <div className="col-12 col-lg-5">
              <div className="card bg-dark border border-secondary rounded-4 p-3">
                <div className="d-flex flex-column gap-2">
                  {orders.map((o) => (
                    <button
                      key={o.id}
                      className={`btn text-start ${selectedId === o.id ? "btn-primary" : "btn-outline-light"}`}
                      onClick={() => setSelectedId(o.id)}
                    >
                      <div className="d-flex justify-content-between">
                        <span>Order #{o.id}</span>
                        <span>{o.total} {o.currency}</span>
                      </div>
                      <div className="small">
                        {new Date(o.created_at).toLocaleString()} • {o.status}
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            </div>

            <div className="col-12 col-lg-7">
              <div className="card bg-dark border border-secondary rounded-4 p-4">
                {!detail ? (
                  <div className="text-secondary">Select an order to view details.</div>
                ) : (
                  <>
                    <div className="d-flex justify-content-between align-items-start">
                      <div>
                        <h4 className="fw-semibold mb-1 text-white">Order #{detail.order_id}</h4>
                        <div className="text-secondary small">Status: {detail.status}</div>
                      </div>
                      <div className="text-end">
                        <div className="text-secondary small">Total</div>
                        <div className="fw-bold">{detail.total} {detail.currency}</div>
                      </div>
                    </div>

                    <hr className="border-secondary my-3" />

                    <h6 className="fw-semibold text-white mb-2">Items</h6>
                    <div className="d-flex flex-column gap-2">
                      {detail.items.map((it) => (
                        <div key={`${it.product_id}-${it.name}`} className="d-flex justify-content-between border-bottom border-secondary pb-2">
                          <div>
                            <div className="text-white">{it.name}</div>
                            <div className="text-secondary small">
                              {it.quantity} × {it.unit_price} {detail.currency}
                            </div>
                          </div>
                          <div className="text-white">{it.line_total} {detail.currency}</div>
                        </div>
                      ))}
                    </div>

                    {detail.events.length > 0 && (
                      <>
                        <h6 className="fw-semibold text-white mt-4 mb-2">Timeline</h6>
                        <div className="d-flex flex-column gap-2">
                          {detail.events.map((e, i) => (
                            <div key={`${e.type}-${i}`} className="text-secondary small">
                              {new Date(e.created_at).toLocaleString()} • {e.type}
                            </div>
                          ))}
                        </div>
                      </>
                    )}
                  </>
                )}
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
