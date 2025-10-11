import axios from 'axios';

const API_URL = 'http://localhost:8080';

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Handle 401 errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth endpoints
export const authAPI = {
  register: (data) => api.post('/register', data),
  login: (data) => api.post('/login', data),
};

// Dashboard endpoints
export const dashboardAPI = {
  getStats: () => api.get('/api/dashboard/stats'),
  getRecentSales: () => api.get('/api/dashboard/recent-sales'),
};

// Clientes endpoints
export const clientesAPI = {
  getAll: () => api.get('/api/clientes'),
  getById: (id) => api.get(`/api/clientes/${id}`),
  create: (data) => api.post('/api/clientes', data),
  update: (id, data) => api.put(`/api/clientes/${id}`, data),
  delete: (id) => api.delete(`/api/clientes/${id}`),
};

// Productos endpoints
export const productosAPI = {
  getAll: () => api.get('/api/productos'),
  getById: (id) => api.get(`/api/productos/${id}`),
  create: (data) => api.post('/api/productos', data),
  update: (id, data) => api.put(`/api/productos/${id}`, data),
  delete: (id) => api.delete(`/api/productos/${id}`),
};

// Ventas endpoints
export const ventasAPI = {
  getAll: () => api.get('/api/ventas'),
  create: (data) => api.post('/api/ventas', data),
};

// Empleados endpoints
export const empleadosAPI = {
  getAll: () => api.get('/api/empleados'),
  create: (data) => api.post('/api/empleados', data),
};

// Proveedores endpoints
export const proveedoresAPI = {
  getAll: () => api.get('/api/proveedores'),
  getById: (id) => api.get(`/api/proveedores/${id}`),
  create: (data) => api.post('/api/proveedores', data),
  update: (id, data) => api.put(`/api/proveedores/${id}`, data),
  delete: (id) => api.delete(`/api/proveedores/${id}`),
};

export default api;
