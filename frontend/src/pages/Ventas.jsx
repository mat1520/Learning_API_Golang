import React, { useState, useEffect } from 'react';
import { ventasAPI, productosAPI, clientesAPI } from '../api/api';
import { Plus, ShoppingCart, User, Package, Hash, DollarSign, Calendar, X, Save } from 'lucide-react';

const Ventas = () => {
  const [ventas, setVentas] = useState([]);
  const [productos, setProductos] = useState([]);
  const [clientes, setClientes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [formData, setFormData] = useState({
    cliente_id: '',
    producto_id: '',
    cantidad: '',
  });

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      const [ventasRes, productosRes, clientesRes] = await Promise.all([
        ventasAPI.getAll(),
        productosAPI.getAll(),
        clientesAPI.getAll(),
      ]);
      
      setVentas(ventasRes.data.data || []);
      setProductos(productosRes.data.data || []);
      setClientes(clientesRes.data.data || []);
    } catch (error) {
      console.error('Error loading data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      const data = {
        cliente_id: parseInt(formData.cliente_id),
        producto_id: parseInt(formData.producto_id),
        cantidad: parseInt(formData.cantidad),
      };
      
      await ventasAPI.create(data);
      setShowModal(false);
      setFormData({ cliente_id: '', producto_id: '', cantidad: '' });
      loadData();
    } catch (error) {
      console.error('Error creating venta:', error);
      alert('Error al crear la venta');
    }
  };

  const getClienteNombre = (clienteId) => {
    const cliente = clientes.find(c => c.id === clienteId);
    return cliente ? `${cliente.nombre} ${cliente.apellido}` : 'Desconocido';
  };

  const getProductoNombre = (productoId) => {
    const producto = productos.find(p => p.id === productoId);
    return producto ? producto.nombre : 'Desconocido';
  };

  const getProductoPrecio = (productoId) => {
    const producto = productos.find(p => p.id === productoId);
    return producto ? parseFloat(producto.precio) : 0;
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="w-16 h-16 border-4 border-[#00dfc3] border-t-transparent rounded-full animate-spin"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6 animate-fadeIn">
      <div className="bg-gradient-to-r from-[#019391] to-[#00dfc3] rounded-2xl p-8 text-white shadow-lg">
        <div className="flex justify-between items-center">
          <div>
            <h1 className="text-4xl font-bold flex items-center gap-3">
              <ShoppingCart className="w-10 h-10" />
              Ventas
            </h1>
            <p className="text-teal-100 mt-2 text-lg">Registra y gestiona las ventas realizadas</p>
          </div>
          <button
            onClick={() => {
              setShowModal(true);
              setFormData({ cliente_id: '', producto_id: '', cantidad: '' });
            }}
            className="bg-white text-[#019391] px-6 py-3 rounded-xl font-bold shadow-lg hover:shadow-xl transform hover:scale-105 transition-all flex items-center gap-2"
          >
            <Plus className="w-5 h-5" />
            Nueva Venta
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {ventas.length > 0 ? (
          ventas.map((venta) => (
            <div key={venta.id} className="bg-white rounded-2xl shadow-md p-6 border border-gray-100 hover:shadow-xl transition-all transform hover:scale-105">
              <div className="flex items-start justify-between mb-4">
                <div className="flex items-center gap-3">
                  <div className="w-12 h-12 rounded-full bg-gradient-to-br from-[#019391] to-[#00dfc3] flex items-center justify-center text-white shadow-lg">
                    <ShoppingCart className="w-6 h-6" />
                  </div>
                  <div>
                    <h3 className="font-bold text-gray-900 text-lg">Venta #{venta.id}</h3>
                    <p className="text-xs text-gray-500">{new Date(venta.created_at).toLocaleDateString()}</p>
                  </div>
                </div>
              </div>
              
              <div className="space-y-3">
                <div className="flex items-center gap-2 text-sm text-gray-600">
                  <User className="w-4 h-4 text-[#019391]" />
                  <span className="font-semibold">{getClienteNombre(venta.cliente_id)}</span>
                </div>
                <div className="flex items-center gap-2 text-sm text-gray-600">
                  <Package className="w-4 h-4 text-[#019391]" />
                  <span>{getProductoNombre(venta.producto_id)}</span>
                </div>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2 text-sm text-gray-600">
                    <Hash className="w-4 h-4 text-[#00dfc3]" />
                    <span className="font-semibold">{venta.cantidad} unidades</span>
                  </div>
                  <div className="flex items-center gap-1 text-sm font-bold text-[#019391]">
                    <DollarSign className="w-4 h-4" />
                    <span>${(getProductoPrecio(venta.producto_id) * venta.cantidad).toFixed(2)}</span>
                  </div>
                </div>
              </div>
            </div>
          ))
        ) : (
          <div className="col-span-full bg-white rounded-2xl shadow-md p-12 text-center border border-gray-100">
            <ShoppingCart className="w-16 h-16 text-gray-300 mx-auto mb-4" />
            <p className="text-gray-500 text-lg font-medium">No hay ventas registradas</p>
            <p className="text-gray-400 text-sm mt-2">Crea tu primera venta para comenzar</p>
          </div>
        )}
      </div>

      {showModal && (
        <div className="fixed inset-0 bg-gray-900/50 backdrop-blur-sm overflow-y-auto h-full w-full flex items-center justify-center z-50 p-4 animate-fadeIn">
          <div className="bg-white rounded-3xl shadow-2xl max-w-2xl w-full mx-4 border-2 border-gray-100 animate-slideIn">
            <div className="bg-gradient-to-r from-[#019391] to-[#00dfc3] rounded-t-3xl p-6 text-white">
              <div className="flex justify-between items-center">
                <h2 className="text-3xl font-bold flex items-center gap-2">
                  <ShoppingCart className="w-8 h-8" />
                  Nueva Venta
                </h2>
                <button
                  onClick={() => setShowModal(false)}
                  className="bg-white/20 hover:bg-white/30 p-2 rounded-full transition-all"
                >
                  <X className="w-6 h-6" />
                </button>
              </div>
            </div>

            <form onSubmit={handleSubmit} className="p-6 space-y-6">
              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Cliente</label>
                <div className="relative">
                  <User className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 z-10" />
                  <select
                    value={formData.cliente_id}
                    onChange={(e) => setFormData({ ...formData, cliente_id: e.target.value })}
                    className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium appearance-none bg-white"
                    required
                  >
                    <option value="">Seleccionar cliente</option>
                    {clientes.map((cliente) => (
                      <option key={cliente.id} value={cliente.id}>
                        {cliente.nombre} {cliente.apellido}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Producto</label>
                <div className="relative">
                  <Package className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5 z-10" />
                  <select
                    value={formData.producto_id}
                    onChange={(e) => setFormData({ ...formData, producto_id: e.target.value })}
                    className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium appearance-none bg-white"
                    required
                  >
                    <option value="">Seleccionar producto</option>
                    {productos.map((producto) => (
                      <option key={producto.id} value={producto.id}>
                        {producto.nombre} - ${parseFloat(producto.precio).toFixed(2)}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              <div>
                <label className="block text-sm font-bold text-gray-700 mb-2">Cantidad</label>
                <div className="relative">
                  <Hash className="absolute left-4 top-1/2 transform -translate-y-1/2 text-[#019391] w-5 h-5" />
                  <input
                    type="number"
                    min="1"
                    value={formData.cantidad}
                    onChange={(e) => setFormData({ ...formData, cantidad: e.target.value })}
                    className="w-full pl-12 pr-4 py-3 border-2 border-gray-200 rounded-xl focus:ring-4 focus:ring-[#00dfc3]/30 focus:border-[#00dfc3] transition-all font-medium"
                    required
                  />
                </div>
              </div>

              {formData.producto_id && formData.cantidad && (
                <div className="bg-gradient-to-r from-[#019391]/10 to-[#00dfc3]/10 rounded-xl p-4 border-2 border-[#00dfc3]">
                  <div className="flex items-center justify-between">
                    <span className="font-bold text-gray-700">Total a Pagar:</span>
                    <span className="text-2xl font-bold text-[#019391] flex items-center gap-1">
                      <DollarSign className="w-6 h-6" />
                      {(getProductoPrecio(parseInt(formData.producto_id)) * parseInt(formData.cantidad)).toFixed(2)}
                    </span>
                  </div>
                </div>
              )}

              <div className="flex gap-4 pt-4">
                <button
                  type="button"
                  onClick={() => setShowModal(false)}
                  className="flex-1 bg-gray-200 text-gray-800 px-6 py-3 rounded-xl hover:bg-gray-300 transition-all font-bold"
                >
                  Cancelar
                </button>
                <button
                  type="submit"
                  className="flex-1 bg-gradient-to-r from-[#019391] to-[#00dfc3] hover:from-[#00606c] hover:to-[#019391] text-white px-6 py-3 rounded-xl transition-all font-bold shadow-lg hover:shadow-xl flex items-center justify-center gap-2"
                >
                  <Save className="w-5 h-5" />
                  Registrar Venta
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default Ventas;
