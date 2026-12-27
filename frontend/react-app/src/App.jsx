
import { BrowserRouter, Routes, Route, Link } from "react-router-dom";

import Login from "./components/Login";
import Register from "./components/Register";
import View from "./components/View";
import SharedPoll from "./components/SharedPoll";

function App() {
    return (
        <BrowserRouter>
            

            <Routes>
                <Route path="/" element={<Register />} />
                <Route path="/register" element={<Register />} />
                <Route path="/login" element={<Login />} />
                <Route path="/api/view" element={<View />} />
                <Route path="poll/:id" element={<SharedPoll />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;
