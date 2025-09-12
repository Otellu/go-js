import React from "react";
import { CartProvider } from "./components/CartContext.jsx";
import { AuthProvider } from "./components/AuthContext.jsx";
import {
  BrowserRouter as Router,
  Routes,
  Route,
  useLocation,
} from "react-router-dom";
import ErrorBoundary from "./components/ErrorBoundary.jsx";
import { Toaster } from "react-hot-toast";
import Navbar from "./components/Navbar.jsx";
import LandingPage from "./components/LandingPage.jsx";
import AdminDashboard from "./pages/AdminDashboard.jsx";
import UserLanding from "./pages/UserLanding.jsx";
import NotAuthorized from "./pages/NotAuthorized.jsx";
import RequireAuth from "./components/RequireAuth.jsx";
import Footer from "./components/Footer.jsx";
import Login from "./pages/Login.jsx";
import Signup from "./pages/Signup.jsx";
import Checkout from "./pages/Checkout.jsx";
import OrderHistory from "./pages/OrderHistory.jsx";
import HealthCheck from "./pages/HealthCheck.jsx";
import Ingredients from "./pages/Ingredients.jsx";

function Layout({ children }) {
  const location = useLocation();
  const showNavFooter =
    location.pathname !== "/login" && location.pathname !== "/signup";
  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      {showNavFooter && <Navbar />}
      <div className="flex-grow flex justify-center py-10">
        <div className="w-full max-w-4xl">{children}</div>
      </div>
      {showNavFooter && <Footer />}
    </div>
  );
}

function AppContent() {
  return (
    <Layout>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/health" element={<HealthCheck />} />
        <Route
          path="/menu"
          element={
            <RequireAuth>
              <UserLanding />
            </RequireAuth>
          }
        />
        <Route
          path="/admin"
          element={
            <RequireAuth adminOnly={true}>
              <AdminDashboard />
            </RequireAuth>
          }
        />
        <Route
          path="/ingredients"
          element={
            <RequireAuth adminOnly={true}>
              <Ingredients />
            </RequireAuth>
          }
        />
        <Route path="/login" element={<Login />} />
        <Route path="/signup" element={<Signup />} />
        <Route path="/not-authorized" element={<NotAuthorized />} />
        <Route
          path="/checkout"
          element={
            <RequireAuth>
              <Checkout />
            </RequireAuth>
          }
        />
        <Route
          path="/orders"
          element={
            <RequireAuth>
              <OrderHistory />
            </RequireAuth>
          }
        />
      </Routes>
    </Layout>
  );
}

function App() {
  return (
    <ErrorBoundary>
      <AuthProvider>
        <CartProvider>
          <Router basename={import.meta.env.VITE_BASE_PATH || "/"}>
            <Toaster position="top-right" toastOptions={{ duration: 3500 }} />
            <AppContent />
          </Router>
        </CartProvider>
      </AuthProvider>
    </ErrorBoundary>
  );
}

export default App;
