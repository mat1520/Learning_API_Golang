import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import { 
  User, 
  Mail, 
  Building2, 
  Camera, 
  Save,
  Shield,
  Briefcase,
  Calendar,
  Award,
  Sparkles,
  X
} from 'lucide-react';

const avatarIcons = [
  { icon: User, name: 'Usuario', color: 'from-blue-500 to-blue-600' },
  { icon: Briefcase, name: 'Empresa', color: 'from-purple-500 to-purple-600' },
  { icon: Award, name: 'Premio', color: 'from-yellow-500 to-yellow-600' },
  { icon: Shield, name: 'Escudo', color: 'from-green-500 to-green-600' },
  { icon: Sparkles, name: 'Estrellas', color: 'from-pink-500 to-pink-600' },
  { icon: Building2, name: 'Edificio', color: 'from-indigo-500 to-indigo-600' },
];

const Profile = () => {
  const { user, updateUser } = useAuth();
  const [selectedAvatar, setSelectedAvatar] = useState(() => {
    const savedAvatar = localStorage.getItem('userAvatar');
    return savedAvatar ? parseInt(savedAvatar) : 0;
  });
  const [showAvatarPicker, setShowAvatarPicker] = useState(false);
  const [showPasswordModal, setShowPasswordModal] = useState(false);
  const [passwordData, setPasswordData] = useState({
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
  });
  const [formData, setFormData] = useState({
    nombre: user?.nombre || '',
    apellido: user?.apellido || '',
    email: user?.email || '',
  });

  const SelectedIcon = avatarIcons[selectedAvatar].icon;

  const handleAvatarChange = (index) => {
    setSelectedAvatar(index);
    localStorage.setItem('userAvatar', index.toString());
    setShowAvatarPicker(false);
  };

  const handleChange = (e) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value,
    });
  };

  const handleSubmit = (e) => {
    e.preventDefault();
    updateUser(formData);
    alert('Perfil actualizado correctamente');
  };

  const handlePasswordChange = (e) => {
    e.preventDefault();
    if (passwordData.newPassword !== passwordData.confirmPassword) {
      alert('Las contraseñas no coinciden');
      return;
    }
    if (passwordData.newPassword.length < 6) {
      alert('La contraseña debe tener al menos 6 caracteres');
      return;
    }
    console.log('Cambiar contraseña:', passwordData);
    alert('Contraseña actualizada correctamente');
    setShowPasswordModal(false);
    setPasswordData({ currentPassword: '', newPassword: '', confirmPassword: '' });
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6 animate-fadeIn">
      <div className="bg-gradient-to-r from-[#019391] to-[#00dfc3] rounded-2xl p-8 text-white shadow-lg">
        <h1 className="text-4xl font-bold">Mi Perfil</h1>
        <p className="text-teal-100 mt-2 text-lg">Gestiona tu información personal</p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-1">
          <div className="bg-white rounded-2xl shadow-md p-6 border border-gray-100">
            <div className="text-center">
              <div className="relative inline-block">
                <div className={`w-32 h-32 rounded-full bg-gradient-to-br ${avatarIcons[selectedAvatar].color} flex items-center justify-center shadow-xl`}>
                  <SelectedIcon className="w-16 h-16 text-white" />
                </div>
                <button
                  onClick={() => setShowAvatarPicker(!showAvatarPicker)}
                  className="absolute bottom-0 right-0 bg-white rounded-full p-2 shadow-lg hover:shadow-xl transition-all border-2 border-[#00dfc3]"
                >
                  <Camera className="w-5 h-5 text-[#019391]" />
                </button>
              </div>
              
              <h3 className="mt-4 text-xl font-bold text-gray-900">
                {user?.nombre} {user?.apellido}
              </h3>
              <p className="text-sm text-gray-600 flex items-center justify-center gap-2 mt-1">
                <Building2 className="w-4 h-4" />
                {user?.organizacion}
              </p>
              <p className="text-xs text-[#019391] font-medium mt-2 flex items-center justify-center gap-1">
                <Shield className="w-4 h-4" />
                {user?.rol || 'Administrador'}
              </p>

              {showAvatarPicker && (
                <div className="mt-6 p-4 bg-gradient-to-br from-teal-50 to-cyan-50 rounded-xl animate-fadeIn">
                  <p className="text-sm font-bold text-gray-700 mb-3">Selecciona tu avatar</p>
                  <div className="grid grid-cols-3 gap-3">
                    {avatarIcons.map((avatar, index) => {
                      const IconComponent = avatar.icon;
                      return (
                        <button
                          key={index}
                          onClick={() => handleAvatarChange(index)}
                          className={`p-3 rounded-xl transition-all transform hover:scale-110 ${
                            selectedAvatar === index
                              ? 'bg-gradient-to-br ' + avatar.color + ' shadow-lg'
                              : 'bg-white hover:bg-gray-50'
                          }`}
                        >
                          <IconComponent className={`w-8 h-8 ${
                            selectedAvatar === index ? 'text-white' : 'text-gray-600'
                          }`} />
                        </button>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>

            <div className="mt-6 pt-6 border-t border-gray-200 space-y-3">
              <div className="flex items-center justify-between">
                <span className="text-sm text-gray-600">Miembro desde</span>
                <span className="text-sm font-bold text-gray-900 flex items-center gap-1">
                  <Calendar className="w-4 h-4 text-[#019391]" />
                  Oct 2025
                </span>
              </div>
            </div>
          </div>
        </div>

        <div className="lg:col-span-2">
          <div className="bg-white rounded-2xl shadow-md p-6 border border-gray-100">
            <h2 className="text-2xl font-bold text-gray-900 mb-6">Información Personal</h2>
            
            <form onSubmit={handleSubmit} className="space-y-6">
              <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div>
                  <label className="block text-sm font-bold text-gray-700 mb-2">
                    Nombre
                  </label>
                  <div className="relative">
                    <User className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5" />
                    <input
                      type="text"
                      name="nombre"
                      value={formData.nombre}
                      onChange={handleChange}
                      className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                    />
                  </div>
                </div>

                <div>
                  <label className="block text-sm font-bold text-gray-700 mb-2">
                    Apellido
                  </label>
                  <input
                    type="text"
                    name="apellido"
                    value={formData.apellido}
                    onChange={handleChange}
                    className="w-full px-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">
                  Correo Electrónico
                </label>
                <div className="relative">
                  <Mail className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5" />
                  <input
                    type="email"
                    name="email"
                    value={formData.email}
                    onChange={handleChange}
                    className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all bg-gray-50 focus:bg-white font-medium"
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">
                  Organización
                </label>
                <div className="relative">
                  <Building2 className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5" />
                  <input
                    type="text"
                    value={user?.organizacion || ''}
                    disabled
                    className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl bg-gray-100 text-gray-600 font-medium cursor-not-allowed"
                  />
                </div>
              </div>

              <div className="flex gap-4">
                <button
                  type="submit"
                  className="flex-1 bg-gradient-to-r from-[#019391] to-[#00dfc3] hover:from-[#00606c] hover:to-[#019391] text-white py-3 px-6 rounded-xl transition-all font-bold shadow-lg hover:shadow-xl transform hover:-translate-y-1 flex items-center justify-center gap-2"
                >
                  <Save className="w-5 h-5" />
                  Guardar Cambios
                </button>
              </div>
            </form>
          </div>

          <div className="bg-white rounded-2xl shadow-md p-6 border border-gray-100 mt-6">
            <h2 className="text-2xl font-bold text-gray-900 mb-6">Seguridad</h2>
            
            <div className="space-y-4">
              <button 
                onClick={() => setShowPasswordModal(true)}
                className="w-full text-left px-4 py-3 border-2 border-gray-200 rounded-xl hover:border-[#00dfc3] hover:bg-teal-50 transition-all flex items-center justify-between group">
                <span className="font-bold text-gray-700 group-hover:text-[#019391]">
                  Cambiar Contraseña
                </span>
                <Shield className="w-5 h-5 text-gray-400 group-hover:text-[#019391]" />
              </button>
            </div>
          </div>
        </div>
      </div>

      {showPasswordModal && (
        <div className="fixed inset-0 bg-gray-900/50 backdrop-blur-sm overflow-y-auto h-full w-full flex items-center justify-center z-50 p-4 animate-fadeIn">
          <div className="bg-white rounded-3xl shadow-2xl max-w-md w-full mx-4 border-2 border-gray-100 animate-slideIn">
            <div className="bg-gradient-to-r from-[#019391] to-[#00dfc3] rounded-t-3xl p-6 text-white">
              <div className="flex justify-between items-center">
                <h2 className="text-2xl font-bold flex items-center gap-2">
                  <Shield className="w-7 h-7" />
                  Cambiar Contraseña
                </h2>
                <button
                  onClick={() => setShowPasswordModal(false)}
                  className="bg-white/20 hover:bg-white/30 p-2 rounded-full transition-all"
                >
                  <X className="w-5 h-5" />
                </button>
              </div>
            </div>

            <form onSubmit={handlePasswordChange} className="p-6 space-y-5">
              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Contraseña Actual</label>
                <input
                  type="password"
                  value={passwordData.currentPassword}
                  onChange={(e) => setPasswordData({ ...passwordData, currentPassword: e.target.value })}
                  className="w-full px-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium"
                  required
                />
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Nueva Contraseña</label>
                <input
                  type="password"
                  value={passwordData.newPassword}
                  onChange={(e) => setPasswordData({ ...passwordData, newPassword: e.target.value })}
                  className="w-full px-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium"
                  required
                  minLength={6}
                />
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Confirmar Nueva Contraseña</label>
                <input
                  type="password"
                  value={passwordData.confirmPassword}
                  onChange={(e) => setPasswordData({ ...passwordData, confirmPassword: e.target.value })}
                  className="w-full px-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium"
                  required
                  minLength={6}
                />
              </div>

              <div className="flex gap-4 pt-2">
                <button
                  type="button"
                  onClick={() => setShowPasswordModal(false)}
                  className="flex-1 bg-gray-200 text-gray-800 px-6 py-3 rounded-xl hover:bg-gray-300 transition-all font-bold"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  className="flex-1 bg-gradient-to-r from-[#019391] to-[#00dfc3] hover:from-[#00606c] hover:to-[#019391] text-white px-6 py-3 rounded-xl transition-all font-bold shadow-lg hover:shadow-xl flex items-center justify-center gap-2"
                >
                  <Save className="w-5 h-5" />
                  Actualizar
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default Profile;
