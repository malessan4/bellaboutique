import axios from 'axios'

const api = axios.create({
  baseURL: '',
  timeout: 15000,
  withCredentials: true,
  headers: {
    'Content-Type': 'application/json',
    'X-Requested-With': 'XMLHttpRequest'
  }
})

api.interceptors.response.use(
  res => res,
  err => {
    if (err.response?.status === 401) {
      if (window.location.pathname.startsWith('/admin') && !window.location.pathname.includes('/login')) {
        window.location.href = '/admin/login'
      }
    }
    return Promise.reject(err)
  }
)

export default api

export const productsApi = {
  getAll: (params) => api.get('/api/products', { params }),
  getFeatured: () => api.get('/api/products/featured'),
  getBySlug: (slug) => api.get(`/api/products/${slug}`),
  create: (data) => api.post('/api/admin/products', data),
  update: (id, data) => api.put(`/api/admin/products/${id}`, data),
  delete: (id) => api.delete(`/api/admin/products/${id}`),
  uploadImage: (file) => {
    const fd = new FormData()
    fd.append('image', file)
    return api.post('/api/admin/upload', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
  }
}

export const categoriesApi = {
  getAll: () => api.get('/api/categories'),
}

export const ordersApi = {
  create: (data) => api.post('/api/orders', data),
  getById: (id, token) => api.get(`/api/orders/${id}`, { params: { token } }),
  getAll: (params) => api.get('/api/admin/orders', { params }),
  update: (id, data) => api.put(`/api/admin/orders/${id}`, data),
  getStats: () => api.get('/api/admin/stats'),
}

export const paymentsApi = {
  create: (orderId, publicToken) => api.post('/api/payments/create', { order_id: orderId, public_token: publicToken }),
  simulateDemo: (orderId, publicToken, outcome) => api.post('/api/payments/demo-simulate', { order_id: orderId, public_token: publicToken, outcome }),
}

export const configApi = {
  getPublic: () => api.get('/api/config/public'),
}

export const authApi = {
  login: (email, password) => api.post('/api/auth/login', { email, password }),
  me: () => api.get('/api/admin/me'),
  logout: () => api.post('/api/admin/logout'),
  changePassword: (currentPassword, newPassword) => api.post('/api/admin/change-password', {
    current_password: currentPassword,
    new_password: newPassword
  }),
  getLoginLogs: () => api.get('/api/admin/login-logs'),
}
