import { useState } from "react";
import { Link, useNavigate} from "react-router-dom";
import "./Login.css";
function Login() {
    
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [message, setMessage] = useState("");
    const navigate = useNavigate();
    const [loading, setLoading] = useState(false);



    async function handleLogin(e) {
        e.preventDefault();

        try {
            const response = await fetch("http://localhost:8000/login",
                {
                    method: "POST",
                    credentials: "include",
                    headers: {
                        "Content-Type": "application/json",
                    },
                    body: JSON.stringify({
                        email:email,
                        password: password,
                    }),
                }
            );

            const data = await response.json();

            if (!response.ok) {
                setMessage(data.error || data.message || "Login failed");
                return;
            }

            

            if (response.ok) {
                navigate("/api/view", {replace: true});
                setMessage("Login successful");
            }

            console.log("JWT received:", data.token);
        } catch (error) {
            setMessage("Unable to connect to server");
            console.error(error);
        }
    }

    
return (
    <div className="login-container">
        <nav>
                <Link to="/register">Register</Link>
                {" | "}
                <Link to="/login">Login</Link>
            </nav>
        <h2>Login</h2>

        <form onSubmit={handleLogin}>
            <label>Email</label>
            <input
                type="email"
                placeholder="Enter email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
            />

            <label>Password</label>
            <input
                type="password"
                placeholder="Enter password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
            />

            <button type="submit" disabled={loading}>
                {loading ? "Logging in..." : "Login"}
                
            </button>
        </form>

        <p>{message}</p>

        <p>
            Don't have an account? <Link to="/register">Register</Link>
        </p>
    </div>
);

}

export default Login;