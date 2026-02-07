import React from "react";
import { Link, NavLink } from "react-router-dom";
import { useAuth } from "../auth";
import { useCart } from "../cart";
import { api, OrderSummary } from "../api";

export default function TopBar() {
    const { user, logout } = useAuth();
    const { cart } = useCart();
    const [orderCount, setOrderCount] = React.useState<number>(0);

    React.useEffect(() => {
        if (!user) {
            setOrderCount(0);
            return;
        }
        let active = true;
        api<OrderSummary[]>("/orders")
            .then((res) => {
                if (!active) return;
                setOrderCount(Array.isArray(res) ? res.length : 0);
            })
            .catch(() => {
                if (!active) return;
                setOrderCount(0);
            });
        return () => {
            active = false;
        };
    }, [user]);

    return (
        <nav className="navbar navbar-expand-lg navbar-dark bg-dark border-bottom border-secondary">
            <div className="container">
                {/* Brand */}
                <Link className="navbar-brand fw-bold" to="/catalog">
                    🏨 Stayio
                </Link>

                {/* Mobile toggle */}
                <button
                    className="navbar-toggler"
                    type="button"
                    data-bs-toggle="collapse"
                    data-bs-target="#topbarNav"
                >
                    <span className="navbar-toggler-icon"></span>
                </button>

                <div className="collapse navbar-collapse" id="topbarNav">
                    {/* Left */}
                    <ul className="navbar-nav me-auto mb-2 mb-lg-0">
                        {user && (
                            <li className="nav-item">
                                <NavLink className="nav-link" to="/catalog">
                                    Catalog
                                </NavLink>
                            </li>
                        )}

                        {user && (
                            <li className="nav-item">
                                <NavLink className="nav-link" to="/cart">
                                    Cart{" "}
                                    {cart?.items?.length ? (
                                        <span className="badge bg-primary ms-1">
                                            {cart.items.length}
                                        </span>
                                    ) : null}
                                </NavLink>
                            </li>
                        )}

                        {user && (
                            <li className="nav-item">
                                <NavLink className="nav-link" to="/orders">
                                    Orders
                                    {orderCount > 0 ? (
                                        <span className="badge bg-primary ms-1">
                                            {orderCount}
                                        </span>
                                    ) : null}
                                </NavLink>
                            </li>
                        )}

                        {user?.role === "ADMIN" && (
                            <li className="nav-item">
                                <NavLink className="nav-link text-warning" to="/admin">
                                    Admin
                                </NavLink>
                            </li>
                        )}
                    </ul>

                    {/* Right */}
                    <div className="d-flex align-items-center gap-3">
                        {user ? (
                            <>
                                <span className="text-secondary small">
                                    {user.email}
                                </span>
                                <button
                                    className="btn btn-outline-light btn-sm"
                                    onClick={logout}
                                >
                                    Logout
                                </button>
                            </>
                        ) : (
                            <>
                                <NavLink className="btn btn-outline-light btn-sm" to="/login">
                                    Login
                                </NavLink>
                                <NavLink className="btn btn-primary btn-sm" to="/register">
                                    Register
                                </NavLink>
                            </>
                        )}
                    </div>
                </div>
            </div>
        </nav>
    );
}
