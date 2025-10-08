import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { AuthProvider, useAuth } from './contexts/AuthContext'
import Login from './pages/Login'
import Register from './pages/Register'
import LandlordDashboard from './pages/LandlordDashboard'
import SecurityScanner from './pages/SecurityScanner'
import GuestRequest from './pages/GuestRequest'
import Layout from './components/Layout'

function PrivateRoute({ children, role }: { children: React.ReactNode; role?: string }) {
  const { user, loading } = useAuth()

  if (loading) {
    return <div className="flex items-center justify-center min-h-screen">Loading...</div>
  }

  if (!user) {
    return <Navigate to="/login" />
  }

  if (role && user.role !== role) {
    return <Navigate to="/" />
  }

  return <>{children}</>
}

function AppRoutes() {
  const { user } = useAuth()

  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      <Route path="/guest-request" element={<GuestRequest />} />

      <Route path="/" element={
        <PrivateRoute>
          <Layout />
        </PrivateRoute>
      }>
        <Route index element={
          user?.role === 'landlord' ? <Navigate to="/dashboard" /> : <Navigate to="/scanner" />
        } />
        <Route path="dashboard" element={
          <PrivateRoute role="landlord">
            <LandlordDashboard />
          </PrivateRoute>
        } />
        <Route path="scanner" element={
          <PrivateRoute role="security">
            <SecurityScanner />
          </PrivateRoute>
        } />
      </Route>
    </Routes>
  )
}

function App() {
  return (
    <AuthProvider>
      <Router>
        <AppRoutes />
      </Router>
    </AuthProvider>
  )
}

export default App
