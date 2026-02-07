import React, { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useCart } from "../cart";
import { api } from "../api";
import { useAuth } from "../auth";

/* =======================
   VALIDATION HELPERS
======================= */

// BG ID card validation (format + dates)
function validateBgIdCard(
    number: string,
    issuedAt: string,
    expiresAt: string
): string | null {
    if (!/^\d{9}$/.test(number.trim()))
        return "ID card number must be exactly 9 digits.";

    if (!issuedAt || !expiresAt)
        return "Issue date and expiry date are required.";

    const issue = new Date(issuedAt);
    const expiry = new Date(expiresAt);
    const now = new Date();

    if (issue > now)
        return "Issue date cannot be in the future.";

    if (expiry <= issue)
        return "Expiry date must be after the issue date.";

    return null;
}

// Luhn check
function luhnCheck(card: string): boolean {
    const digits = card.replace(/\D/g, "");
    let sum = 0;
    let alt = false;

    for (let i = digits.length - 1; i >= 0; i--) {
        let d = Number(digits[i]);
        if (alt) {
            d *= 2;
            if (d > 9) d -= 9;
        }
        sum += d;
        alt = !alt;
    }
    return sum % 10 === 0;
}

// Card validation
function validateCard(card: {
    number: string;
    name: string;
    exp: string;
    cvc: string;
}): string | null {
    const num = card.number.replace(/\s+/g, "");

    if (!/^\d{13,19}$/.test(num) || !luhnCheck(num))
        return "Invalid card number.";

    if (!card.name.trim())
        return "Cardholder name is required.";

    if (!/^\d{2}\/\d{2}$/.test(card.exp))
        return "Expiry must be in MM/YY format.";

    const [mm, yy] = card.exp.split("/").map(Number);
    if (mm < 1 || mm > 12)
        return "Invalid expiry month.";

    const expDate = new Date(2000 + yy, mm, 1);
    const now = new Date();
    if (expDate <= now)
        return "Card has expired.";

    if (!/^\d{3,4}$/.test(card.cvc))
        return "CVC must be 3 or 4 digits.";

    return null;
}

/* =======================
   PAGE
======================= */

export default function CheckoutPage() {
    const nav = useNavigate();
    const { cartId, cart, clearLocal } = useCart();
    const { user } = useAuth();

    const [error, setError] = useState("");
    const [loading, setLoading] = useState(false);

    const [guest, setGuest] = useState({
        firstName: user?.name?.split(" ")[0] || "",
        lastName: user?.name?.split(" ").slice(1).join(" ") || "",
        email: user?.email || "",
        phone: "",
    });

    React.useEffect(() => {
        if (!user) return;
        setGuest((g) => ({
            ...g,
            firstName: g.firstName || user.name?.split(" ")[0] || "",
            lastName: g.lastName || user.name?.split(" ").slice(1).join(" ") || "",
            email: g.email || user.email || "",
        }));
    }, [user]);

    const [stay, setStay] = useState({
        checkIn: "",
        checkOut: "",
    });

    const [idv, setIdv] = useState({
        number: "",
        issuedAt: "",
        expiresAt: "",
    });

    const [payment, setPayment] = useState<"CARD" | "BANK">("CARD");

    const [card, setCard] = useState({
        number: "",
        name: "",
        exp: "",
        cvc: "",
    });

    const nights =
        stay.checkIn && stay.checkOut
            ? Math.max(
                0,
                (new Date(stay.checkOut).getTime() -
                    new Date(stay.checkIn).getTime()) /
                (1000 * 60 * 60 * 24)
            )
            : 0;

    const validate = () => {
        if (!user) return "Please log in to complete checkout.";
        if (!cartId) return "You don't have an active cart.";

        if (!guest.firstName || !guest.lastName)
            return "First and last name are required.";

        if (!guest.email) return "Email is required.";
        if (!guest.phone) return "Phone number is required.";

        if (!stay.checkIn || !stay.checkOut)
            return "Check-in and check-out dates are required.";

        const today = new Date();
        today.setHours(0, 0, 0, 0);
        const checkInDate = new Date(stay.checkIn);
        const checkOutDate = new Date(stay.checkOut);

        if (checkInDate <= today)
            return "Check-in date must be in the future.";

        if (checkOutDate <= checkInDate)
            return "Check-out date must be after check-in date.";

        const issueDate = new Date(idv.issuedAt);
        const expiryDate = new Date(idv.expiresAt);

        if (issueDate > today)
            return "Issue date must be in the past.";

        if (expiryDate <= checkInDate)
            return "Expiry date must be after check-in date.";

        const idErr = validateBgIdCard(
            idv.number,
            idv.issuedAt,
            idv.expiresAt
        );
        if (idErr) return idErr;

        if (payment === "CARD") {
            const cardErr = validateCard(card);
            if (cardErr) return cardErr;
        }

        return "";
    };

    const confirm = async () => {
        const msg = validate();
        if (msg) {
            setError(msg);
            return;
        }

        setError("");
        setLoading(true);

        try {
            const comment = [
                `Guest: ${guest.firstName} ${guest.lastName}`,
                `Email: ${guest.email}`,
                `Phone: ${guest.phone}`,
                `Stay: ${stay.checkIn} → ${stay.checkOut} (${nights} nights)`,
                `ID: ${idv.number} (issued ${idv.issuedAt}, expires ${idv.expiresAt})`,
                `Payment: ${payment}`,
            ].join("\n");

            const res = await api<{ order_id: number }>(`/cart/${cartId}/checkout`, {
                method: "POST",
                body: JSON.stringify({
                    customer_name: `${guest.firstName} ${guest.lastName}`.trim(),
                    customer_email: guest.email.trim(),
                    customer_phone: guest.phone.trim(),
                    comment,
                    payment_token: "ok",
                }),
            });

            clearLocal();
            nav(`/checkout/success?order_id=${res.order_id}`);
        } catch (e: any) {
            setError(e?.message || "Checkout failed.");
        } finally {
            setLoading(false);
        }
    };

    const todayMin = new Date();
    todayMin.setDate(todayMin.getDate() + 1);
    const minCheckIn = todayMin.toISOString().slice(0, 10);
    const minCheckOut = stay.checkIn ? stay.checkIn : minCheckIn;
    const maxIssueDate = new Date().toISOString().slice(0, 10);
    const minExpiryDate = stay.checkIn ? stay.checkIn : minCheckIn;

    return (
        <div className="bg-dark text-light min-vh-100">
            <div className="container py-4">

                <h2 className="fw-bold mb-1">Secure Checkout</h2>
                <p className="text-secondary mb-4">
                    Please complete the form below to finalize your reservation.
                </p>

                {!user && (
                    <div className="alert alert-warning">
                        Please log in to complete checkout.
                    </div>
                )}

                {error && <div className="alert alert-danger">{error}</div>}

                <div className="row g-4">

                    {/* LEFT */}
                    <div className="col-lg-8">

                        {/* Guest */}
                        <div className="card bg-dark border-secondary rounded-4 p-4 mb-3">
                            <h5 className="fw-semibold mb-2 text-white">Guest information</h5>
                            <p className="text-secondary mb-3">
                                Enter the details of the main guest staying at the hotel.
                            </p>

                            <div className="row g-3">
                                <div className="col-md-6">
                                    <label className="form-label text-white">First name</label>
                                    <input className="form-control bg-dark text-light border-secondary"
                                        value={guest.firstName}
                                        onChange={e => setGuest({ ...guest, firstName: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-6">
                                    <label className="form-label text-white">Last name</label>
                                    <input className="form-control bg-dark text-light border-secondary"
                                        value={guest.lastName}
                                        onChange={e => setGuest({ ...guest, lastName: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-6">
                                    <label className="form-label text-white">Email</label>
                                    <input className="form-control bg-dark text-light border-secondary"
                                        value={guest.email}
                                        onChange={e => setGuest({ ...guest, email: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-6">
                                    <label className="form-label text-white">Phone</label>
                                    <input className="form-control bg-dark text-light border-secondary"
                                        value={guest.phone}
                                        onChange={e => setGuest({ ...guest, phone: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                            </div>
                        </div>

                        {/* Stay */}
                        <div className="card bg-dark border-secondary rounded-4 p-4 mb-3">
                            <h5 className="fw-semibold mb-2 text-white">Stay details</h5>
                            <p className="text-secondary mb-3">
                                Select your arrival and departure dates.
                            </p>

                            <div className="row g-3">
                                <div className="col-md-6">
                                    <label className="form-label text-white">Check-in</label>
                                    <input type="date" className="form-control bg-dark text-light border-secondary"
                                        value={stay.checkIn}
                                        min={minCheckIn}
                                        onChange={e => setStay({ ...stay, checkIn: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-6">
                                    <label className="form-label text-white">Check-out</label>
                                    <input type="date" className="form-control bg-dark text-light border-secondary"
                                        value={stay.checkOut}
                                        min={minCheckOut}
                                        onChange={e => setStay({ ...stay, checkOut: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                            </div>
                        </div>

                        {/* ID */}
                        <div className="card bg-dark border-secondary rounded-4 p-4 mb-3">
                            <h5 className="fw-semibold mb-2 text-white">Identity verification</h5>
                            <p className="text-secondary mb-3">
                                Required by law. Please enter the information exactly as shown on your ID card.
                            </p>

                            <div className="row g-3">
                                <div className="col-md-6">
                                    <label className="form-label text-white">ID card number</label>
                                    <input className="form-control bg-dark text-light border-secondary"
                                        value={idv.number}
                                        onChange={e => setIdv({ ...idv, number: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-3">
                                    <label className="form-label text-white">Issue date</label>
                                    <input type="date" className="form-control bg-dark text-light border-secondary"
                                        value={idv.issuedAt}
                                        max={maxIssueDate}
                                        onChange={e => setIdv({ ...idv, issuedAt: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                                <div className="col-md-3">
                                    <label className="form-label text-white">Expiry date</label>
                                    <input type="date" className="form-control bg-dark text-light border-secondary"
                                        value={idv.expiresAt}
                                        min={minExpiryDate}
                                        onChange={e => setIdv({ ...idv, expiresAt: e.target.value })}
                                        disabled={!user}
                                    />
                                </div>
                            </div>
                        </div>

                        {/* Payment */}
                        <div className="card bg-dark border-secondary rounded-4 p-4">
                            <h5 className="fw-semibold mb-2 text-white">Payment method</h5>
                            <p className="text-secondary mb-3">
                                Choose how you would like to pay for your reservation.
                            </p>

                            <div className="d-flex gap-2 mb-3">
                                <button
                                    className={`btn ${payment === "CARD" ? "btn-primary" : "btn-outline-light"}`}
                                    onClick={() => setPayment("CARD")}
                                >
                                    Card
                                </button>
                                <button
                                    className={`btn ${payment === "BANK" ? "btn-primary" : "btn-outline-light"}`}
                                    onClick={() => setPayment("BANK")}
                                >
                                    Bank transfer
                                </button>
                            </div>

                            {payment === "CARD" && (
                                <div className="row g-3">
                                    <div className="col-12">
                                        <label className="form-label text-white">Card number</label>
                                        <input className="form-control bg-dark text-light border-secondary"
                                            value={card.number}
                                            onChange={e => setCard({ ...card, number: e.target.value })}
                                            disabled={!user || payment !== "CARD"}
                                        />
                                    </div>
                                    <div className="col-12">
                                        <label className="form-label text-white">Cardholder name</label>
                                        <input className="form-control bg-dark text-light border-secondary"
                                            value={card.name}
                                            onChange={e => setCard({ ...card, name: e.target.value })}
                                            disabled={!user || payment !== "CARD"}
                                        />
                                    </div>
                                    <div className="col-md-6">
                                        <label className="form-label text-white">Expiry (MM/YY)</label>
                                        <input className="form-control bg-dark text-light border-secondary"
                                            value={card.exp}
                                            onChange={e => {
                                                const digits = e.target.value.replace(/\D/g, "").slice(0, 4);
                                                const next = digits.length > 2 ? `${digits.slice(0, 2)}/${digits.slice(2)}` : digits;
                                                setCard({ ...card, exp: next });
                                            }}
                                            disabled={!user || payment !== "CARD"}
                                        />
                                    </div>
                                    <div className="col-md-6">
                                        <label className="form-label text-white">CVC</label>
                                        <input className="form-control bg-dark text-light border-secondary"
                                            value={card.cvc}
                                            onChange={e => setCard({ ...card, cvc: e.target.value })}
                                            disabled={!user || payment !== "CARD"}
                                        />
                                    </div>
                                </div>
                            )}

                            {payment === "BANK" && (
                                <div className="alert alert-info mt-3">
                                    <strong>Bank transfer instructions</strong><br />
                                    Bank: UniCredit Bulbank<br />
                                    IBAN: BG18UNCR70001512345678<br />
                                    BIC: UNCRBGSF<br />
                                    Reference: Cart #{cartId}
                                </div>
                            )}
                        </div>
                    </div>

                    {/* RIGHT */}
                    <div className="col-lg-4">
                        <div className="card bg-dark border-secondary rounded-4 p-4 position-sticky" style={{ top: 16 }}>
                            <h5 className="fw-semibold mb-3 text-white">Summary</h5>

                            <div className="d-flex justify-content-between text-white">
                                <span>Nights</span>
                                <span>{nights}</span>
                            </div>
                            <div className="d-flex justify-content-between text-white">
                                <span>Total</span>
                                <strong>{nights * Number(cart?.total_amount)} {cart?.currency}</strong>
                            </div>

                            <button
                                className="btn btn-primary btn-lg w-100 mt-3"
                                onClick={confirm}
                                disabled={loading || !user}
                            >
                                {loading ? "Processing..." : "Confirm booking"}
                            </button>

                            <Link to="/cart" className="btn btn-outline-light w-100 mt-2">
                                Back to cart
                            </Link>
                        </div>
                    </div>

                </div>
            </div>
        </div>
    );
}
