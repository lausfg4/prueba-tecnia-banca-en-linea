import { useState } from 'react';
import { X, ArrowRight } from 'lucide-react';
import { apiClient } from '../api/client';
import toast from 'react-hot-toast';

interface TransactionModalProps {
  type: 'deposit' | 'withdraw' | 'transfer' | null;
  onClose: () => void;
  onSuccess: () => void;
}

export default function TransactionModal({ type, onClose, onSuccess }: TransactionModalProps) {
  const [amount, setAmount] = useState('');
  const [email, setEmail] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  if (!type) return null;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');

    try {
      const payload: any = { amount: parseFloat(amount) };
      if (type === 'transfer') {
        payload.to_email = email;
      }

      await apiClient.post(`transactions/${type}`, payload);
      toast.success(type === 'deposit' ? 'Depósito exitoso' : type === 'withdraw' ? 'Retiro exitoso' : 'Transferencia exitosa');
      onSuccess();
      onClose();
    } catch (err: any) {
      const msg = err.response?.data?.error || `Error processing ${type}`;
      setError(msg);
      toast.error(msg);
    } finally {
      setLoading(false);
    }
  };

  const titles = {
    deposit: 'Depositar Fondos',
    withdraw: 'Retirar Fondos',
    transfer: 'Transferir a Terceros'
  };

  return (
    <div className="fixed inset-0 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4 z-50 animate-fade-in">
      <div className="bg-brand-dark border border-white/10 rounded-2xl p-6 w-full max-w-md shadow-2xl relative">
        <button 
          onClick={onClose}
          className="absolute top-4 right-4 p-2 text-gray-400 hover:text-white bg-white/5 hover:bg-white/10 rounded-full transition-colors"
        >
          <X className="w-5 h-5" />
        </button>

        <h2 className="text-xl font-bold text-white mb-6">{titles[type]}</h2>

        {error && (
          <div className="bg-red-500/10 border border-red-500/50 text-red-500 p-3 rounded-lg mb-6 text-sm">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-1">
              Monto (USD)
            </label>
            <input
              type="number"
              min="0.01"
              step="0.01"
              required
              placeholder="0.00"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              className="glass-input w-full px-4"
            />
          </div>

          {type === 'transfer' && (
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-1">
                Correo Electrónico del Destinatario
              </label>
              <input
                type="email"
                required
                placeholder="usuario@ejemplo.com"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="glass-input w-full px-4"
              />
            </div>
          )}

          <button
            type="submit"
            disabled={loading}
            className="btn-primary w-full mt-6"
          >
            {loading ? 'Procesando...' : (
              <>
                Confirmar
                <ArrowRight className="w-4 h-4" />
              </>
            )}
          </button>
        </form>
      </div>
    </div>
  );
}
