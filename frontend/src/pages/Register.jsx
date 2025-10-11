import React, { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { Building2, Mail, Lock, User, AlertCircle, Sparkles, Rocket } from 'lucide-react';

const Register = () => {
  const navigate = useNavigate();
  const { register } = useAuth();
  const [formData, setFormData] = useState({
    nombre: '',
    apellido: '',
    email: '',
    password: '',
    nombre_organizacion: '',
  });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    const result = await register(formData);
    
    if (result.success) {
      navigate('/dashboard');
    } else {
      setError(result.error);
    }
    
    setLoading(false);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-[#00606c] via-[#019391] to-[#00dfc3] flex items-center justify-center p-4 relative overflow-hidden">
      <div className="absolute inset-0 bg-[url('data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iNjAiIGhlaWdodD0iNjAiIHZpZXdCb3g9IjAgMCA2MCA2MCIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxnIGZpbGw9IiNmZmYiIGZpbGwtb3BhY2l0eT0iMC4wNSI+PHBhdGggZD0iTTM2IDEzNGgxMnYxMkgzNnptMjQgMGgxMnYxMkg2MHoiLz48L2c+PC9nPjwvc3ZnPg==')] opacity-30"></div>
      
      <div className="absolute top-0 right-0 w-96 h-96 bg-[#00dfc3] rounded-full mix-blend-multiply filter blur-3xl opacity-20 animate-float"></div>
      <div className="absolute bottom-0 left-0 w-96 h-96 bg-[#019391] rounded-full mix-blend-multiply filter blur-3xl opacity-20 animate-float" style={{ animationDelay: '2s' }}></div>
      
      <div className="max-w-2xl w-full relative z-10 animate-fadeIn">
        <div className="text-center mb-8">
          <div className="flex justify-center mb-4">
            <div className="bg-white/20 backdrop-blur-xl p-4 rounded-2xl shadow-2xl border border-white/30 animate-pulse-slow">
              <Rocket className="w-12 h-12 text-white" />
            </div>
          </div>
          <h1 className="text-5xl font-bold text-white mb-2 flex items-center justify-center gap-3">
            Business Manager
            <Sparkles className="w-8 h-8 text-[#00dfc3] animate-pulse" />
          </h1>
          <p className="text-teal-100 text-lg font-medium">Crea tu cuenta empresarial</p>
        </div>

        <div className="bg-white/95 backdrop-blur-xl rounded-3xl shadow-2xl p-8 border border-white/50 transform transition-all hover:scale-[1.01]">
          <h2 className="text-3xl font-bold bg-gradient-to-r from-[#019391] to-[#00dfc3] bg-clip-text text-transparent mb-8">
            Registro
          </h2>
          
          {error && (
            <div className="bg-red-50 border-2 border-red-300 text-red-700 px-4 py-3 rounded-xl mb-6 flex items-center gap-3 animate-slideIn shadow-lg">
              <AlertCircle className="w-5 h-5 flex-shrink-0" />
              <span className="font-medium">{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div className="transform transition-all hover:translate-x-1">
                <label className="block text-sm font-bold text-gray-700 mb-2">
                  Nombre
                </label>
                <div className="relative group">
                  <User className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 transition-colors group-focus-within:text-[#00dfc3]" />
                  <input
                    type="text"
                    name="nombre"
                    value={formData.nombre}
                    onChange={handleChange}
                    className="w-full pl-12 pr-4 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                    placeholder="Juan"
                    required
                  />
                </div>
              </div>

              <div className="transform transition-all hover:translate-x-1">
                <label className="block text-sm font-bold text-gray-700 mb-2">
                  Apellido
                </label>
                <input
                  type="text"
                  name="apellido"
                  value={formData.apellido}
                  onChange={handleChange}
                  className="w-full px-4 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  placeholder="Pérez"
                  required
                />
              </div>
            </div>

            <div className="transform transition-all hover:translate-x-1">
              <label className="block text-sm font-bold text-gray-700 mb-2">
                Nombre de la Empresa
              </label>
              <div className="relative group">
                <Building2 className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 transition-colors group-focus-within:text-[#00dfc3]" />
                <input
                  type="text"
                  name="nombre_organizacion"
                  value={formData.nombre_organizacion}
                  onChange={handleChange}
                  className="w-full pl-12 pr-4 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  placeholder="Mi Empresa S.A."
                  required
                />
              </div>
            </div>

            <div className="transform transition-all hover:translate-x-1">
              <label className="block text-sm font-bold text-gray-700 mb-2">
                Correo Electrónico
              </label>
              <div className="relative group">
                <Mail className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 transition-colors group-focus-within:text-[#00dfc3]" />
                <input
                  type="email"
                  name="email"
                  value={formData.email}
                  onChange={handleChange}
                  className="w-full pl-12 pr-4 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  placeholder="tu@email.com"
                  required
                />
              </div>
            </div>

            <div className="transform transition-all hover:translate-x-1">
              <label className="block text-sm font-bold text-gray-700 mb-2">
                Contraseña
              </label>
              <div className="relative group">
                <Lock className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 transition-colors group-focus-within:text-[#00dfc3]" />
                <input
                  type="password"
                  name="password"
                  value={formData.password}
                  onChange={handleChange}
                  className="w-full pl-12 pr-4 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  placeholder="Mínimo 6 caracteres"
                  required
                  minLength={6}
                />
              </div>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-gradient-to-r from-[#019391] to-[#00dfc3] hover:from-[#00606c] hover:to-[#019391] text-white py-4 rounded-xl transition-all font-bold text-lg shadow-lg hover:shadow-2xl transform hover:-translate-y-1 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:translate-y-0 mt-8"
            >
              {loading ? (
                <span className="flex items-center justify-center gap-2">
                  <div className="w-5 h-5 border-3 border-white border-t-transparent rounded-full animate-spin"></div>
                  Creando cuenta...
                </span>
              ) : (
                'Crear Cuenta'
              )}
            </button>
          </form>

          <div className="mt-8 text-center">
            <p className="text-gray-600 font-medium">
              ¿Ya tienes cuenta?{' '}
              <Link to="/login" className="text-[#019391] hover:text-[#00dfc3] font-bold hover:underline transition-all">
                Inicia sesión
              </Link>
            </p>
          </div>
        </div>

        <div className="mt-8 text-center">
          <p className="text-white/90 text-sm font-medium">2025 Business Manager</p>
        </div>
      </div>
    </div>
  );
};

export default Register;
