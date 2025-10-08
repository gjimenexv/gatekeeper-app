import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
})

// Add token to requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// Handle auth errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export interface User {
  id: number
  email: string
  name: string
  phone?: string
  role: 'landlord' | 'security' | 'guest'
  email_verified: boolean
  properties?: string
}

export interface EntryRequest {
  id: number
  landlord_id: number
  guest_name: string
  guest_email: string
  guest_phone?: string
  purpose?: string
  status: 'pending' | 'approved' | 'denied' | 'revoked'
  entry_type: 'single' | 'date_range' | 'recurring'
  valid_from: string
  valid_until: string
  comments?: string
  approval_comment?: string
  qr_code?: QRCode
  created_at: string
}

export interface QRCode {
  id: number
  entry_request_id: number
  code: string
  image_base64: string
  is_active: boolean
  used_count: number
  last_used_at?: string
}

export interface EntryLog {
  id: number
  entry_request_id: number
  security_user_id?: number
  validation_time: string
  result: 'success' | 'failed' | 'expired' | 'revoked' | 'already_used'
  guest_name: string
  landlord_name: string
  notes?: string
  manual_override: boolean
}

export interface Analytics {
  total_requests: number
  pending_requests: number
  approved_requests: number
  denied_requests: number
  recent_entries: number
}

// Auth endpoints
export const authAPI = {
  register: (data: { email: string; password: string; name: string; phone?: string; role: string }) =>
    api.post('/auth/register', data),
  login: (data: { email: string; password: string }) =>
    api.post('/auth/login', data),
  getProfile: () =>
    api.get<User>('/profile'),
  forgotPassword: (email: string) =>
    api.post('/auth/forgot-password', { email }),
  resetPassword: (token: string, password: string) =>
    api.post('/auth/reset-password', { token, password }),
}

// Entry request endpoints
export const entryRequestAPI = {
  create: (data: any) =>
    api.post<EntryRequest>('/landlord/entry-requests', data),
  getAll: (status?: string) =>
    api.get<EntryRequest[]>('/landlord/entry-requests', { params: { status } }),
  getOne: (id: number) =>
    api.get<EntryRequest>(`/landlord/entry-requests/${id}`),
  approve: (id: number, comment?: string) =>
    api.post<EntryRequest>(`/landlord/entry-requests/${id}/approve`, { approval_comment: comment }),
  deny: (id: number, comment: string) =>
    api.post<EntryRequest>(`/landlord/entry-requests/${id}/deny`, { approval_comment: comment }),
  revoke: (id: number) =>
    api.post(`/landlord/entry-requests/${id}/revoke`),
  submitGuestRequest: (data: any) =>
    api.post('/guest-request', data),
}

// Security endpoints
export const securityAPI = {
  validateQR: (qrData: string) =>
    api.post('/security/validate-qr', { qr_data: qrData }),
  getEntryLogs: () =>
    api.get<EntryLog[]>('/security/entry-logs'),
}

// Analytics endpoints
export const analyticsAPI = {
  getAnalytics: () =>
    api.get<Analytics>('/landlord/analytics'),
  getEntryLogs: () =>
    api.get<EntryLog[]>('/landlord/entry-logs'),
}

export default api
