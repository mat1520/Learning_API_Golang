import React, { useState, useRef, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import { Building2, Mail, Lock, AlertCircle, Sparkles, ArrowRight, Eye, EyeOff, User } from 'lucide-react';

const Login = () => {
  const navigate = useNavigate();
  const { login } = useAuth();
  const [formData, setFormData] = useState({
    email: '',
    password: '',
  });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [isCheckingEmail, setIsCheckingEmail] = useState(false);
  const [isPasswordFocused, setIsPasswordFocused] = useState(false);
  const [eyePosition, setEyePosition] = useState(0);
  const emailInputRef = useRef(null);

  useEffect(() => {
    if (isCheckingEmail && emailInputRef.current) {
      const emailLength = formData.email.length;
      const maxPosition = 35;
      const position = Math.min((emailLength / 25) * maxPosition, maxPosition);
      setEyePosition(position);
    } else if (!isCheckingEmail) {
      setEyePosition(0);
    }
  }, [formData.email, isCheckingEmail]);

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

    const result = await login(formData.email, formData.password);
    
    if (result.success) {
      navigate('/dashboard');
    } else {
      setError(result.error);
    }
    
    setLoading(false);
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 to-gray-100 flex items-center justify-center p-4 relative overflow-hidden">
      <div className="max-w-md w-full relative z-10 animate-fadeIn">
        <div className="text-center mb-8">
          <div className="flex justify-center mb-6">
            <div className="bg-gradient-to-br from-[#019391] to-[#00dfc3] p-5 rounded-3xl shadow-2xl">
              <Building2 className="w-14 h-14 text-white" />
            </div>
          </div>
          <h1 className="text-5xl font-bold bg-gradient-to-r from-[#00606c] to-[#019391] bg-clip-text text-transparent mb-3">
            Business Manager
          </h1>
          <p className="text-gray-600 text-lg font-medium">Sistema de Gestión Empresarial</p>
        </div>

        <div className="bg-white rounded-3xl shadow-2xl p-8 border border-gray-200 transform transition-all hover:scale-[1.01]">
          <div className="flex justify-center mb-6">
            <div className="relative w-44 h-44 transform hover:scale-105 transition-transform duration-300">
              <div className="absolute inset-0 bg-gradient-to-br from-[#019391] via-[#00dfc3] to-[#019391] rounded-full shadow-2xl flex items-center justify-center transition-all duration-500">
                <div className="absolute inset-2 bg-gradient-to-br from-white/10 to-transparent rounded-full"></div>
                
                {isPasswordFocused ? (
                  <div className="flex gap-8">
                    <div className="relative">
                      <div className="w-12 h-2 bg-gradient-to-r from-[#00606c] to-[#019391] rounded-full transition-all duration-500 shadow-md"></div>
                    </div>
                    <div className="relative">
                      <div className="w-12 h-2 bg-gradient-to-r from-[#00606c] to-[#019391] rounded-full transition-all duration-500 shadow-md"></div>
                    </div>
                  </div>
                ) : (
                  <div className="flex gap-9">
                    <div className="relative group">
                      <div className="w-11 h-11 bg-gradient-to-br from-white to-gray-50 rounded-full shadow-xl flex items-center justify-center transition-all duration-300 group-hover:scale-110 border-2 border-[#019391]/20">
                        <div className="absolute inset-1 bg-gradient-to-br from-white/60 to-transparent rounded-full"></div>
                        <div 
                          className="w-5 h-5 bg-gradient-to-br from-[#00606c] via-[#019391] to-[#00606c] rounded-full shadow-lg transition-all duration-300 ease-out"
                          style={{ transform: `translate(${eyePosition * 0.15}px, ${eyePosition * 0.05}px)` }}
                        >
                          <div className="w-2 h-2 bg-white rounded-full absolute top-1 left-1.5 opacity-90"></div>
                          <div className="w-1 h-1 bg-white rounded-full absolute top-0.5 left-1 opacity-60"></div>
                        </div>
                      </div>
                    </div>
                    <div className="relative group">
                      <div className="w-11 h-11 bg-gradient-to-br from-white to-gray-50 rounded-full shadow-xl flex items-center justify-center transition-all duration-300 group-hover:scale-110 border-2 border-[#019391]/20">
                        <div className="absolute inset-1 bg-gradient-to-br from-white/60 to-transparent rounded-full"></div>
                        <div 
                          className="w-5 h-5 bg-gradient-to-br from-[#00606c] via-[#019391] to-[#00606c] rounded-full shadow-lg transition-all duration-300 ease-out"
                          style={{ transform: `translate(${eyePosition * 0.15}px, ${eyePosition * 0.05}px)` }}
                        >
                          <div className="w-2 h-2 bg-white rounded-full absolute top-1 left-1.5 opacity-90"></div>
                          <div className="w-1 h-1 bg-white rounded-full absolute top-0.5 left-1 opacity-60"></div>
                        </div>
                      </div>
                    </div>
                  </div>
                )}
              </div>
              
              <div className="absolute bottom-2 left-1/2 transform -translate-x-1/2">
                <div className={`relative transition-all duration-500 ${
                  loading ? 'scale-110' : ''
                }`}>
                  {!error && !loading && (
                    <div className="w-16 h-8 bg-gradient-to-b from-[#00606c] to-[#019391] rounded-b-full shadow-lg relative overflow-hidden">
                      <div className="absolute inset-0 bg-gradient-to-t from-black/10 to-transparent"></div>
                      <div className="absolute bottom-1 left-1/2 transform -translate-x-1/2 w-10 h-4 bg-gradient-to-b from-pink-400/60 to-pink-500/80 rounded-full shadow-inner"></div>
                      <div className="absolute bottom-0.5 left-1/2 transform -translate-x-1/2 w-8 h-2 bg-white/20 rounded-full"></div>
                    </div>
                  )}
                  {loading && (
                    <div className="w-16 h-6 bg-gradient-to-b from-[#00606c] to-[#019391] rounded-full flex justify-center items-center shadow-lg animate-pulse">
                      <div className="w-2 h-2 bg-white rounded-full"></div>
                    </div>
                  )}
                  {error && (
                    <div className="w-16 h-4 bg-gradient-to-b from-red-600 to-red-700 rounded-b-full flex justify-center items-center shadow-lg">
                      <div className="w-10 h-1.5 bg-white/40 rounded-full mt-1"></div>
                    </div>
                  )}
                </div>
              </div>
              
              <div className="absolute -top-2 left-1/2 transform -translate-x-1/2">
                <div className="flex gap-3">
                  <div className={`w-3 h-6 bg-gradient-to-br from-[#019391] to-[#00dfc3] rounded-full shadow-lg transition-all duration-500 ${
                    isCheckingEmail ? 'rotate-12 scale-110' : ''
                  }`}></div>
                  <div className={`w-3 h-6 bg-gradient-to-br from-[#019391] to-[#00dfc3] rounded-full shadow-lg transition-all duration-500 ${
                    isCheckingEmail ? '-rotate-12 scale-110' : ''
                  }`}></div>
                </div>
              </div>
            </div>
          </div>

          <h2 className="text-3xl font-bold bg-gradient-to-r from-[#019391] to-[#00dfc3] bg-clip-text text-transparent mb-8 text-center">
            Iniciar Sesión
          </h2>
          
          {error && (
            <div className="bg-red-50 border-2 border-red-300 text-red-700 px-4 py-3 rounded-xl mb-6 flex items-center gap-3 animate-slideIn shadow-lg">
              <AlertCircle className="w-5 h-5 flex-shrink-0" />
              <span className="font-medium">{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="space-y-6">
            <div className="transform transition-all hover:translate-x-1">
              <label className="block text-sm font-bold text-gray-700 mb-2">
                Correo Electrónico
              </label>
              <div className="relative group">
                <Mail className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 transition-colors group-focus-within:text-[#00dfc3]" />
                <input
                  ref={emailInputRef}
                  type="email"
                  name="email"
                  value={formData.email}
                  onChange={handleChange}
                  onFocus={() => setIsCheckingEmail(true)}
                  onBlur={() => setIsCheckingEmail(false)}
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
                  type={showPassword ? "text" : "password"}
                  name="password"
                  value={formData.password}
                  onChange={handleChange}
                  onFocus={() => setIsPasswordFocused(true)}
                  onBlur={() => setIsPasswordFocused(false)}
                  className="w-full pl-12 pr-12 py-3.5 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  placeholder="••••••••"
                  required
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute right-4 top-1/2 transform -translate-y-1/2 text-gray-400 hover:text-[#019391] transition-colors"
                >
                  {showPassword ? <EyeOff className="w-5 h-5" /> : <Eye className="w-5 h-5" />}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="w-full bg-gradient-to-r from-[#019391] to-[#00dfc3] hover:from-[#00606c] hover:to-[#019391] text-white py-4 rounded-xl transition-all font-bold text-lg shadow-lg hover:shadow-2xl transform hover:-translate-y-1 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:translate-y-0 mt-8 group"
            >
              {loading ? (
                <span className="flex items-center justify-center gap-2">
                  <div className="w-5 h-5 border-3 border-white border-t-transparent rounded-full animate-spin"></div>
                  Iniciando sesión...
                </span>
              ) : (
                <span className="flex items-center justify-center gap-2">
                  Iniciar Sesión
                  <ArrowRight className="w-5 h-5 group-hover:translate-x-1 transition-transform" />
                </span>
              )}
            </button>
          </form>

          <div className="mt-8 text-center">
            <p className="text-gray-600 font-medium">
              ¿No tienes cuenta?{' '}
              <Link to="/register" className="text-[#019391] hover:text-[#00dfc3] font-bold hover:underline transition-all inline-flex items-center gap-1">
                Regístrate aquí
                <ArrowRight className="w-4 h-4" />
              </Link>
            </p>
          </div>
        </div>

        <div className="mt-8 text-center">
          <p className="text-gray-600 text-sm font-medium">2025 Business Manager</p>
        </div>
      </div>
    </div>
  );
};

export default Login;
