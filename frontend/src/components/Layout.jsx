import React, { useState, useEffect } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import {
  LayoutDashboard,
  Users,
  Package,
  ShoppingCart,
  UserCheck,
  Truck,
  LogOut,
  Menu,
  X,
  Sparkles,
  User,
  Briefcase,
  Award,
  Shield,
  Building2
} from 'lucide-react';

const avatarIcons = [
  { icon: User, color: 'from-blue-500 to-blue-600' },
  { icon: Briefcase, color: 'from-purple-500 to-purple-600' },
  { icon: Award, color: 'from-yellow-500 to-yellow-600' },
  { icon: Shield, color: 'from-green-500 to-green-600' },
  { icon: Sparkles, color: 'from-pink-500 to-pink-600' },
  { icon: Building2, color: 'from-indigo-500 to-indigo-600' },
];

const Layout = ({ children }) => {
  const location = useLocation();
  const navigate = useNavigate();
  const { user, logout } = useAuth();
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [selectedAvatar, setSelectedAvatar] = useState(0);

  useEffect(() => {
    const savedAvatar = localStorage.getItem('userAvatar');
    if (savedAvatar) {
      setSelectedAvatar(parseInt(savedAvatar));
    }
  }, []);

  const AvatarIcon = avatarIcons[selectedAvatar].icon;

  const navigation = [
    { name: 'Dashboard', href: '/dashboard', icon: LayoutDashboard },
    { name: 'Clientes', href: '/clientes', icon: Users },
    { name: 'Productos', href: '/productos', icon: Package },
    { name: 'Ventas', href: '/ventas', icon: ShoppingCart },
    { name: 'Proveedores', href: '/proveedores', icon: Truck },
    { name: 'Empleados', href: '/empleados', icon: UserCheck },
  ];

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-50 via-teal-50 to-cyan-50">
      {sidebarOpen && (
        <div className="fixed inset-0 flex z-40 lg:hidden animate-fadeIn">
          <div className="fixed inset-0 bg-gray-900/50 backdrop-blur-sm" onClick={() => setSidebarOpen(false)}></div>
          
          <div className="relative flex-1 flex flex-col max-w-xs w-full bg-white/95 backdrop-blur-xl shadow-2xl animate-slideIn">
            <div className="absolute top-0 right-0 -mr-12 pt-2">
              <button
                onClick={() => setSidebarOpen(false)}
                className="ml-1 flex items-center justify-center h-10 w-10 rounded-full bg-white/10 backdrop-blur-lg text-white hover:bg-white/20 transition-all"
              >
                <X className="h-6 w-6" />
              </button>
            </div>
            
            <div className="flex-1 h-0 pt-5 pb-4 overflow-y-auto">
              <div className="flex-shrink-0 flex items-center px-4 mb-6">
                <div className="bg-gradient-to-r from-[#019391] to-[#00dfc3] p-2 rounded-xl shadow-lg">
                  <Sparkles className="h-6 w-6 text-white" />
                </div>
                <span className="ml-3 text-xl font-bold bg-gradient-to-r from-[#019391] to-[#00dfc3] bg-clip-text text-transparent">Business Manager</span>
              </div>
              <nav className="mt-5 px-2 space-y-2">
                {navigation.map((item) => {
                  const isActive = location.pathname === item.href;
                  return (
                    <Link
                      key={item.name}
                      to={item.href}
                      className={`${
                        isActive
                          ? 'bg-gradient-to-r from-[#019391] to-[#00dfc3] text-white shadow-lg'
                          : 'text-gray-700 hover:bg-teal-50'
                      } group flex items-center px-4 py-3 text-base font-medium rounded-xl transition-all transform hover:translate-x-2`}
                    >
                      <item.icon className="mr-3 h-6 w-6" />
                      {item.name}
                    </Link>
                  );
                })}
              </nav>
            </div>
          </div>
        </div>
      )}

      <div className="hidden lg:flex lg:flex-col lg:w-64 lg:fixed lg:inset-y-0 bg-white/80 backdrop-blur-xl border-r border-teal-100 shadow-xl">
        <div className="flex-1 flex flex-col min-h-0">
          <div className="flex items-center h-16 flex-shrink-0 px-4 bg-gradient-to-r from-[#019391] to-[#00dfc3]">
            <Sparkles className="h-8 w-8 text-white" />
            <span className="ml-3 text-xl font-bold text-white">Business Manager</span>
          </div>
          <div className="flex-1 flex flex-col overflow-y-auto">
            <nav className="flex-1 px-3 py-6 space-y-2">
              {navigation.map((item) => {
                const isActive = location.pathname === item.href;
                return (
                  <Link
                    key={item.name}
                    to={item.href}
                    className={`${
                      isActive
                        ? 'bg-gradient-to-r from-[#019391] to-[#00dfc3] text-white shadow-lg scale-105'
                        : 'text-gray-700 hover:bg-teal-50 hover:text-[#019391]'
                    } group flex items-center px-4 py-3 text-sm font-bold rounded-xl transition-all transform hover:scale-105 hover:translate-x-1`}
                  >
                    <item.icon className="mr-3 h-5 w-5" />
                    {item.name}
                  </Link>
                );
              })}
            </nav>
            
            <div className="flex-shrink-0 flex border-t border-teal-100 p-4 bg-gradient-to-r from-teal-50 to-cyan-50">
              <div className="flex-shrink-0 w-full group block">
                <Link to="/profile" className="flex items-center justify-between hover:bg-white/50 p-2 rounded-xl transition-all">
                  <div className="flex items-center">
                    <div className={`inline-block h-10 w-10 rounded-full bg-gradient-to-br ${avatarIcons[selectedAvatar].color} flex items-center justify-center shadow-lg`}>
                      <AvatarIcon className="w-5 h-5 text-white" />
                    </div>
                    <div className="ml-3">
                      <p className="text-sm font-bold text-gray-800">{user?.nombre} {user?.apellido}</p>
                      <p className="text-xs text-[#019391] font-medium">{user?.organizacion}</p>
                    </div>
                  </div>
                  <button
                    onClick={(e) => {
                      e.preventDefault();
                      handleLogout();
                    }}
                    className="p-2 text-gray-400 hover:text-red-600 transition-all transform hover:scale-110 hover:rotate-12"
                    title="Cerrar sesión"
                  >
                    <LogOut className="h-5 w-5" />
                  </button>
                </Link>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div className="lg:pl-64 flex flex-col flex-1">
        <div className="sticky top-0 z-10 flex-shrink-0 flex h-16 bg-white/80 backdrop-blur-xl shadow-lg border-b border-teal-100 lg:hidden">
          <button
            onClick={() => setSidebarOpen(true)}
            className="px-4 border-r border-teal-100 text-[#019391] hover:bg-teal-50 transition-all"
          >
            <Menu className="h-6 w-6" />
          </button>
          <div className="flex-1 px-4 flex justify-between items-center">
            <div className="flex items-center">
              <Sparkles className="h-6 w-6 text-[#019391]" />
              <span className="ml-2 text-lg font-bold bg-gradient-to-r from-[#019391] to-[#00dfc3] bg-clip-text text-transparent">Business Manager</span>
            </div>
            <button
              onClick={handleLogout}
              className="p-2 text-gray-400 hover:text-red-600 transition-all"
            >
              <LogOut className="h-5 w-5" />
            </button>
          </div>
        </div>

        <main className="flex-1">
          <div className="py-6">
            <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
              {children}
            </div>
          </div>
        </main>
      </div>
    </div>
  );
};

export default Layout;
