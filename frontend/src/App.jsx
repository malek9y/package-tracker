import { useState, useEffect } from "react";
import "./App.css";
import { api } from "./api"; // helper that sends requests to the backend

// All statuses an order can have
const STATUSES = [
    "Pending",
    "Accepted",
    "Declined",
    "Picked Up",
    "In Transit",
    "Delivered",
    "Cancelled",
];

// Which menu buttons each role sees: [page name, button text]
// The first item of each role is the page they land on after login
const MENUS = {
    user: [
        ["create", "New order"],
        ["myOrders", "My orders"],
    ],
    courier: [["assigned", "Assigned orders"]],
    admin: [
        ["manage", "Manage orders"],
        ["couriers", "Assign couriers"],
    ],
};

/* =====================================================
   MAIN APP
   Holds all shared data (users, orders, who is logged in)
   and decides which page to show.
   ===================================================== */
export default function App() {
    // Saved login (from the browser) so refreshing the page keeps you logged in
    const savedUser = JSON.parse(localStorage.getItem("user") || "null");
    const [me, setMe] = useState(savedUser); // the logged-in user, or null
    const [page, setPage] = useState(
        savedUser ? MENUS[savedUser.role][0][0] : "login",
    );
    const [selectedId, setSelectedId] = useState(null);

    // After login, send each role to its first page
    const login = (user) => {
        setMe(user);
        setPage(MENUS[user.role][0][0]);
    };

    const logout = () => {
        localStorage.removeItem("token");
        localStorage.removeItem("user");
        setMe(null);
        setPage("login");
    };

    // Open the details page for one order
    const openDetails = (id) => {
        setSelectedId(id);
        setPage("details");
    };

    return (
        <div className="app">
            <h1>📦 Package Tracker</h1>
            {/* Menu bar: only shown when logged in */}
            {me && (
                <nav>
                    {MENUS[me.role].map(([name, label]) => (
                        <button key={name} onClick={() => setPage(name)}>
                            {label}
                        </button>
                    ))}
                    <button onClick={logout}>Log out ({me.name})</button>
                </nav>
            )}
            {/* Show the page that matches the "page" state */}
            {page === "login" && (
                <LoginPage
                    onLogin={login}
                    goRegister={() => setPage("register")}
                />
            )}
            {page === "register" && (
                <RegisterPage goLogin={() => setPage("login")} />
            )}
            {page === "create" && (
                <CreateOrderPage done={() => setPage("myOrders")} />
            )}
            {page === "myOrders" && <MyOrdersPage openDetails={openDetails} />}
            {page === "details" && <OrderDetailsPage orderId={selectedId} />}
            {page === "assigned" && <AssignedOrdersPage />}
            {page === "manage" && <ManageOrdersPage />}
            {page === "couriers" && <AssignCouriersPage />}
        </div>
    );
}

/* =====================================================
   FEATURE #2: LOGIN PAGE
   ===================================================== */
function LoginPage({ onLogin, goRegister }) {
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [error, setError] = useState("");

    const handleSubmit = async (e) => {
        e.preventDefault(); // stop the page from reloading
        try {
            const data = await api("/login", {
                method: "POST",
                body: { email, password },
            });
            // Save the login so it survives a refresh
            localStorage.setItem("token", data.token);
            localStorage.setItem("user", JSON.stringify(data.user));
            onLogin(data.user);
        } catch (err) {
            setError(err.message);
        }
    };

    return (
        <form onSubmit={handleSubmit}>
            <h2>Login</h2>
            <input
                placeholder="Email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
            />
            <input
                type="password"
                placeholder="Password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
            />
            {error && <p className="error">{error}</p>}
            <button>Login</button>
            <button type="button" className="link" onClick={goRegister}>
                Create an account
            </button>
        </form>
    );
}

/* =====================================================
   FEATURE #1: REGISTRATION PAGE
   ===================================================== */
function RegisterPage({ users, setUsers, goLogin }) {
    // One object holds all the form fields
    const [form, setForm] = useState({
        name: "",
        email: "",
        phone: "",
        password: "",
    });
    const [error, setError] = useState("");

    // One function updates whichever field changed (uses the input's "name")
    const change = (e) => setForm({ ...form, [e.target.name]: e.target.value });

    const handleSubmit = async (e) => {
        e.preventDefault();
        if (!form.name || !form.email || !form.phone || !form.password)
            return setError("Fill in all fields");
        try {
            await api("/register", { method: "POST", body: form });
            goLogin();
        } catch (err) {
            setError(err.message);
        }
    };

    return (
        <form onSubmit={handleSubmit}>
            <h2>Register</h2>
            <input
                name="name"
                placeholder="Name"
                value={form.name}
                onChange={change}
            />
            <input
                name="email"
                placeholder="Email"
                value={form.email}
                onChange={change}
            />
            <input
                name="phone"
                placeholder="Phone"
                value={form.phone}
                onChange={change}
            />
            <input
                name="password"
                type="password"
                placeholder="Password"
                value={form.password}
                onChange={change}
            />
            {error && <p className="error">{error}</p>}
            <button>Register</button>
            <button type="button" className="link" onClick={goLogin}>
                Back to login
            </button>
        </form>
    );
}

/* =====================================================
   FEATURES #3 + #4: CREATE ORDER PAGE
   (#4 is the backend; here we just add to the list)
   ===================================================== */
function CreateOrderPage({ done }) {
    const [form, setForm] = useState({
        pickup: "",
        dropoff: "",
        packageDetails: "",
        deliveryTime: "",
        customerName: "",
        customerPhone: "",
        deliveryFee: "",
    });
    const [error, setError] = useState("");
    const change = (e) => setForm({ ...form, [e.target.name]: e.target.value });

    const handleSubmit = async (e) => {
        e.preventDefault();
        try {
            // The fee is typed as text, so convert it to a number
            await api("/orders", {
                method: "POST",
                body: { ...form, deliveryFee: Number(form.deliveryFee) },
            });
            done(); // go to "My orders"
        } catch (err) {
            setError(err.message);
        }
    };

    return (
        <form onSubmit={handleSubmit}>
            <h2>New order</h2>
            {/* Customer info: the courier uses this to arrange delivery */}
            <input
                name="customerName"
                placeholder="Customer name"
                value={form.customerName}
                onChange={change}
                required
            />
            <input
                name="customerPhone"
                placeholder="Customer phone"
                value={form.customerPhone}
                onChange={change}
                required
            />
            <input
                name="pickup"
                placeholder="Pickup location"
                value={form.pickup}
                onChange={change}
                required
            />
            <input
                name="dropoff"
                placeholder="Drop-off location"
                value={form.dropoff}
                onChange={change}
                required
            />
            <input
                name="packageDetails"
                placeholder="Package details (what, weight)"
                value={form.packageDetails}
                onChange={change}
                required
            />
            <select
                name="deliveryTime"
                value={form.deliveryTime}
                onChange={change}
                required
            >
                <option value="" hidden disabled>
                    Select delivery time
                </option>
                <option>Same day</option>
                <option>Next day</option>
                <option>Within 3 days</option>
            </select>
            <input
                name="deliveryFee"
                type="number"
                min="0"
                placeholder="Delivery fee (EGP)"
                value={form.deliveryFee}
                onChange={change}
                required
            />
            <button>Create order</button>
        </form>
    );
}

/* =====================================================
   FEATURE #5: MY ORDERS PAGE
   ===================================================== */
function MyOrdersPage({ openDetails }) {
    const [orders, setOrders] = useState(null); // null = still loading
    const [error, setError] = useState("");

    // Load the user's orders once, when the page opens
    useEffect(() => {
        api("/my-orders")
            .then(setOrders)
            .catch((err) => setError(err.message));
    }, []);

    if (error) return <p className="error">{error}</p>;
    if (!orders) return <p>Loading...</p>;

    return (
        <div>
            <h2>My orders</h2>
            {orders.length === 0 && <p>No orders yet.</p>}
            {orders.map((o) => (
                <div className="card" key={o.id}>
                    <b>
                        {o.pickup} → {o.dropoff}
                    </b>
                    {/* Status becomes a CSS class (e.g. "PickedUp") for its color */}
                    <span className={"badge " + o.status.replace(" ", "")}>
                        {o.status}
                    </span>
                    <button onClick={() => openDetails(o.id)}>Details</button>
                </div>
            ))}
        </div>
    );
}

/* =====================================================
   FEATURE #6: ORDER DETAILS PAGE
   ===================================================== */
function OrderDetailsPage({ orderId }) {
    const [order, setOrder] = useState(null);
    const [error, setError] = useState("");

    useEffect(() => {
        api(`/orders/${orderId}`)
            .then(setOrder)
            .catch((err) => setError(err.message));
    }, [orderId]);

    // The server returns the updated order, which replaces the current one
    const cancel = async () => {
        try {
            setOrder(
                await api(`/orders/${orderId}/cancel`, { method: "PATCH" }),
            );
        } catch (err) {
            setError(err.message);
        }
    };

    if (!order)
        return error ? <p className="error">{error}</p> : <p>Loading...</p>;

    return (
        <div className="card column">
            <h2>Order details</h2>
            <p>
                <b>Customer:</b> {order.customerName} ({order.customerPhone})
            </p>
            <p>
                <b>Delivery fee:</b> {order.deliveryFee} EGP
            </p>
            <p>
                <b>Pickup:</b> {order.pickup}
            </p>
            <p>
                <b>Drop-off:</b> {order.dropoff}
            </p>
            <p>
                <b>Package:</b> {order.packageDetails}
            </p>
            <p>
                <b>Delivery time:</b> {order.deliveryTime}
            </p>
            <p>
                <b>Status:</b> {order.status}
            </p>
            <p>
                <b>Courier:</b>{" "}
                {order.courier
                    ? `${order.courier.name} (${order.courier.phone})`
                    : "Not assigned yet"}
            </p>
            {error && <p className="error">{error}</p>}
            {/* Only a Pending order can be cancelled */}
            {order.status === "Pending" && (
                <button onClick={cancel}>Cancel order</button>
            )}
        </div>
    );
}

/* =====================================================
   FEATURES #7 + #8: COURIER PAGE
   Accept/decline orders, then update their status.
   ===================================================== */
function AssignedOrdersPage() {
    const [orders, setOrders] = useState(null);
    const [error, setError] = useState("");

    useEffect(() => {
        api("/courier/orders")
            .then(setOrders)
            .catch((err) => setError(err.message));
    }, []);

    const setStatus = async (id, status) => {
        try {
            const updated = await api(`/orders/${id}/status`, {
                method: "PATCH",
                body: { status },
            });
            // Swap the updated order into the list
            setOrders(orders.map((o) => (o.id === id ? updated : o)));
            setError("");
        } catch (err) {
            setError(err.message);
        }
    };

    // The next step after each status
    const NEXT = {
        Accepted: "Picked Up",
        "Picked Up": "In Transit",
        "In Transit": "Delivered",
    };

    if (!orders)
        return error ? <p className="error">{error}</p> : <p>Loading...</p>;

    return (
        <div>
            <h2>Assigned orders</h2>
            {error && <p className="error">{error}</p>}
            {orders.length === 0 && <p>No orders assigned to you.</p>}
            {orders.map((o) => (
                <div className="card column" key={o.id}>
                    <b>
                        {o.pickup} → {o.dropoff}
                    </b>
                    <span>
                        {o.packageDetails} · Seller: {o.seller?.name} (
                        {o.seller?.phone})
                    </span>
                    <span>
                        Customer: {o.customerName} ({o.customerPhone}) · Fee:{" "}
                        {o.deliveryFee} EGP
                    </span>
                    <span>Status: {o.status}</span>

                    {/* New orders can be accepted or declined */}
                    {o.status === "Pending" && (
                        <div>
                            <button onClick={() => setStatus(o.id, "Accepted")}>
                                Accept
                            </button>
                            <button onClick={() => setStatus(o.id, "Declined")}>
                                Decline
                            </button>
                        </div>
                    )}
                    {/* Button for the next step, if there is one */}
                    {NEXT[o.status] && (
                        <div>
                            <button
                                onClick={() => setStatus(o.id, NEXT[o.status])}
                            >
                                Mark as {NEXT[o.status]}
                            </button>
                        </div>
                    )}
                </div>
            ))}
        </div>
    );
}

/* =====================================================
   FEATURE #9: MANAGE ORDERS PAGE (admin)
   ===================================================== */
function ManageOrdersPage() {
    const [orders, setOrders] = useState(null);
    const [error, setError] = useState("");

    useEffect(() => {
        api("/admin/orders")
            .then(setOrders)
            .catch((err) => setError(err.message));
    }, []);

    const changeStatus = async (id, status) => {
        try {
            const updated = await api(`/admin/orders/${id}`, {
                method: "PATCH",
                body: { status },
            });
            setOrders(orders.map((o) => (o.id === id ? updated : o)));
            setError("");
        } catch (err) {
            setError(err.message);
        }
    };

    const remove = async (id) => {
        if (!window.confirm("Delete this order?")) return;
        try {
            await api(`/admin/orders/${id}`, { method: "DELETE" });
            // Keep every order except the deleted one
            setOrders(orders.filter((o) => o.id !== id));
            setError("");
        } catch (err) {
            setError(err.message);
        }
    };

    if (!orders)
        return error ? <p className="error">{error}</p> : <p>Loading...</p>;

    return (
        <div>
            <h2>All orders</h2>
            {error && <p className="error">{error}</p>}
            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Route</th>
                        <th>Status</th>
                        <th>Delete</th>
                    </tr>
                </thead>
                <tbody>
                    {orders.map((o) => (
                        <tr key={o.id}>
                            {/* Show only the last 6 characters of the id */}
                            <td>{o.id.slice(-6)}</td>
                            <td>
                                {o.pickup} → {o.dropoff}
                            </td>
                            <td>
                                <select
                                    value={o.status}
                                    onChange={(e) =>
                                        changeStatus(o.id, e.target.value)
                                    }
                                >
                                    {STATUSES.map((s) => (
                                        <option key={s}>{s}</option>
                                    ))}
                                </select>
                            </td>
                            <td>
                                <button onClick={() => remove(o.id)}>
                                    Delete
                                </button>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

/* =====================================================
   FEATURE #10: ASSIGN ORDERS TO COURIER (admin)
   ===================================================== */
function AssignCouriersPage() {
    const [orders, setOrders] = useState(null);
    const [couriers, setCouriers] = useState([]);
    const [error, setError] = useState("");

    // Load orders and couriers together
    useEffect(() => {
        Promise.all([api("/admin/orders"), api("/admin/couriers")])
            .then(([o, c]) => {
                setOrders(o);
                setCouriers(c);
            })
            .catch((err) => setError(err.message));
    }, []);

    const assign = async (id, courierId) => {
        try {
            const updated = await api(`/admin/orders/${id}/courier`, {
                method: "PATCH",
                body: { courierId },
            });
            setOrders(orders.map((o) => (o.id === id ? updated : o)));
            setError("");
        } catch (err) {
            setError(err.message);
        }
    };

    if (!orders)
        return error ? <p className="error">{error}</p> : <p>Loading...</p>;

    return (
        <div>
            <h2>Assign couriers</h2>
            {error && <p className="error">{error}</p>}
            {orders.map((o) => (
                <div className="card" key={o.id}>
                    <b>
                        {o.pickup} → {o.dropoff}
                    </b>
                    <span className={"badge " + o.status.replace(" ", "")}>
                        {o.status}
                    </span>
                    <select
                        value={o.courierId || ""}
                        onChange={(e) => assign(o.id, e.target.value)}
                    >
                        <option value="" disabled>
                            Choose courier
                        </option>
                        {couriers.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.name}
                            </option>
                        ))}
                    </select>
                </div>
            ))}
        </div>
    );
}
