import { Link, useLocation } from "react-router-dom";

export default function CheckoutSuccessPage() {
    const loc = useLocation();
    const params = new URLSearchParams(loc.search);
    const orderId = params.get("order_id");

    return (
        <div className="bg-dark text-light" style={{ minHeight: "100vh" }}>
            <div className="container py-5">
                <div className="card bg-dark border border-secondary rounded-4 p-5 text-center">
                    <div className="display-4">✅</div>
                    <h2 className="fw-bold mt-2">Booking confirmed</h2>
                    <p className="text-secondary mt-2 mb-4">
                        Your reservation has been created successfully.
                    </p>
                    {orderId && (
                        <div className="text-secondary mb-3">
                            Order ID: <span className="text-white">{orderId}</span>
                        </div>
                    )}
                    <div className="d-flex justify-content-center gap-2">
                        <Link className="btn btn-primary" to="/catalog">Back to catalog</Link>
                        <Link className="btn btn-outline-light" to="/cart">View cart</Link>
                    </div>
                </div>
            </div>
        </div>
    );
}
