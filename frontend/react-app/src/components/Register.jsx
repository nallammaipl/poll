import { Link, useNavigate } from "react-router-dom";
import { useState } from "react";
import "./Register.css";
function Register() {
    
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");
    const navigate = useNavigate();

    const [message, setMessage] = useState("");
    const [loading, setLoading] = useState(false);

    async function handleRegister(e) {
        e.preventDefault();
        setMessage("");

        // 1. Check whether passwords match
        if (password !== confirmPassword) {
            setMessage("Passwords do not match");
            return;
        }

        // 2. Check minimum password length
        if (password.length < 6) {
            setMessage("Password must contain at least 6 characters");
            return;
        }

        setLoading(true);

        try {
            // 3. Send registration details to Go backend
            const response = await fetch(
                "http://localhost:8000/register",
                {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                    },
                    body: JSON.stringify({
                        
                        email,
                        password,
                    }),
                }
            );

            const data = await response.json();

            
            if (!response.ok) {
                setMessage(data.error || data.message || "Registration failed");
                return;
            } 

         
             if (response.ok) {
                navigate("/api/view", {replace: true});
                setMessage("Registration successful");
            }

           
            setEmail("");
            setPassword("");
            setConfirmPassword("");

        } catch (error) {
            console.error("Registration error:", error);
            setMessage("Unable to connect to the server");
        } finally {
            setLoading(false);
        }
    }

    
return (
    <div className="register-container">
        <nav>
                <Link to="/register">Register</Link>
                {" | "}
                <Link to="/login">Login</Link>
            </nav>
        <h2>Create Account</h2>

        <form onSubmit={handleRegister}>
            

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
                minLength={6}
                required
            />

            <label>Confirm Password</label>
            <input
                type="password"
                placeholder="Confirm password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                required
            />

            <button type="submit" disabled={loading}>
                {loading ? "Registering..." : "Register"}
            </button>
        </form>

        <p>{message}</p>

        <p>
            Already have an account? <Link to="/login">Login</Link>
        </p>
    </div>
);
}

export default Register;
