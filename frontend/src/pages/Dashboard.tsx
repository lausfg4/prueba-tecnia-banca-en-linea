import { useState, useEffect } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';
import { apiClient } from '../api/client';
import ChatBot from '../components/ChatBot';
import TransactionModal from '../components/TransactionModal';
import { LogOut, Wallet, ArrowUpRight, ArrowDownRight, RefreshCcw, Activity, ArrowDownCircle, ArrowUpCircle, Send, ChevronRight } from 'lucide-react';

interface Balance {
  balance: number;
  credits_posted: number;
  debits_posted: number;
}

export default function Dashboard() {
  const { user, logout } = useAuthStore();
  const navigate = useNavigate();
  const [balance, setBalance] = useState<Balance | null>(null);
  const [loading, setLoading] = useState(true);
  const [history, setHistory] = useState<any[]>([]);
  const [modalType, setModalType] = useState<'deposit' | 'withdraw' | 'transfer' | null>(null);

  const fetchDashboardData = async () => {
    setLoading(true);
    try {
      const [balanceRes, historyRes] = await Promise.all([
        apiClient.get('account/balance'),
        apiClient.get('account/history').catch(() => ({ data: { history: [] } }))
      ]);
      setBalance(balanceRes.data);
      setHistory(historyRes.data?.history || []);
    } catch (err) {
      console.error('Failed to fetch dashboard data', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchDashboardData();
  }, []);

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <div className="min-h-screen bg-brand-dark p-4 md:p-8">
      <div className="max-w-7xl mx-auto space-y-8 animate-fade-in-up">
        {/* Header */}
        <header className="flex justify-between items-center glass-panel p-4 px-6">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 rounded-xl bg-gradient-to-tr from-brand-blue to-brand-accent flex items-center justify-center">
              <Wallet className="text-white w-5 h-5" />
            </div>
            <div>
              <h1 className="text-xl font-bold text-white">NextGen Bank</h1>
              <p className="text-xs text-brand-accent">Impulsado por TigerBeetle</p>
            </div>
          </div>
          
          <div className="flex items-center gap-6">
            <div className="text-right hidden sm:block">
              <p className="text-sm font-medium text-white">{user?.full_name}</p>
              <p className="text-xs text-gray-400">{user?.email}</p>
            </div>
            <button
              onClick={handleLogout}
              className="p-2 bg-white/5 hover:bg-red-500/20 text-gray-400 hover:text-red-400 rounded-lg transition-colors"
              title="Cerrar sesión"
            >
              <LogOut className="w-5 h-5" />
            </button>
          </div>
        </header>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          
          {/* Left Column - Financials */}
          <div className="lg:col-span-2 space-y-8">
            {/* Card & Balance */}
            <div className="glass-panel p-8 relative overflow-hidden group">
              <div className="absolute top-0 right-0 w-64 h-64 bg-brand-accent/20 rounded-full blur-3xl -mr-20 -mt-20 transition-transform group-hover:scale-110" />
              
              <div className="flex justify-between items-start mb-8 relative z-10">
                <div>
                  <p className="text-brand-accent font-medium mb-1">Saldo Disponible</p>
                  <div className="flex items-end gap-4">
                    <h2 className="text-5xl font-bold text-white tracking-tight">
                      ${loading ? '...' : (balance?.balance || 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                    </h2>
                    <button onClick={fetchDashboardData} className="mb-2 text-gray-400 hover:text-white transition-colors">
                      <RefreshCcw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
                    </button>
                  </div>
                </div>
                
                <div className="text-right space-y-1">
                  <div className="flex items-center justify-end gap-2 text-green-400">
                    <ArrowDownRight className="w-4 h-4" />
                    <span className="text-sm font-medium">Ingresos: ${loading ? '...' : (balance?.credits_posted || 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                  <div className="flex items-center justify-end gap-2 text-red-400">
                    <ArrowUpRight className="w-4 h-4" />
                    <span className="text-sm font-medium">Egresos: ${loading ? '...' : (balance?.debits_posted || 0).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
                  </div>
                </div>
              </div>
              
              <div className="flex items-center gap-4 relative z-10">
                <div className="text-xs font-mono text-gray-400 bg-black/30 px-3 py-1.5 rounded-md border border-white/5">
                  ID: {user?.tigerbeetle_account_id?.slice(0,16)}...
                </div>
              </div>
            </div>

            {/* Manual Actions */}
            <div className="grid grid-cols-3 gap-4">
              <button 
                onClick={() => setModalType('deposit')}
                className="glass-panel p-4 flex flex-col items-center justify-center gap-2 hover:bg-white/10 transition-colors group"
              >
                <div className="w-12 h-12 rounded-full bg-green-500/20 text-green-400 flex items-center justify-center group-hover:scale-110 transition-transform">
                  <ArrowDownCircle className="w-6 h-6" />
                </div>
                <span className="text-sm font-medium text-white">Depositar</span>
              </button>
              <button 
                onClick={() => setModalType('withdraw')}
                className="glass-panel p-4 flex flex-col items-center justify-center gap-2 hover:bg-white/10 transition-colors group"
              >
                <div className="w-12 h-12 rounded-full bg-red-500/20 text-red-400 flex items-center justify-center group-hover:scale-110 transition-transform">
                  <ArrowUpCircle className="w-6 h-6" />
                </div>
                <span className="text-sm font-medium text-white">Retirar</span>
              </button>
              <button 
                onClick={() => setModalType('transfer')}
                className="glass-panel p-4 flex flex-col items-center justify-center gap-2 hover:bg-white/10 transition-colors group"
              >
                <div className="w-12 h-12 rounded-full bg-brand-blue/20 text-brand-blue flex items-center justify-center group-hover:scale-110 transition-transform">
                  <Send className="w-6 h-6" />
                </div>
                <span className="text-sm font-medium text-white">Transferir</span>
              </button>
            </div>

            {/* Transaction History */}
            <div className="glass-panel p-6">
              <div className="flex items-center justify-between mb-6">
                <div className="flex items-center gap-2">
                  <Activity className="w-5 h-5 text-brand-blue" />
                  <h3 className="text-lg font-semibold text-white">Actividad Reciente</h3>
                </div>
                <Link to="/history" className="text-sm text-brand-accent hover:text-brand-blue transition-colors flex items-center gap-1">
                  Ver todo
                  <ChevronRight className="w-4 h-4" />
                </Link>
              </div>
              
              <div className="space-y-4">
                {history.length === 0 && !loading && (
                  <p className="text-center text-gray-400 py-4">Sin transacciones recientes</p>
                )}
                {history.map((tx: any) => (
                  <div key={tx.id} className="flex items-center justify-between p-4 bg-white/5 rounded-xl border border-white/5 hover:bg-white/10 transition-colors">
                    <div className="flex items-center gap-4">
                      <div className={`w-10 h-10 rounded-full flex items-center justify-center ${tx.amount > 0 ? 'bg-green-500/20 text-green-400' : 'bg-red-500/20 text-red-400'}`}>
                        {tx.amount > 0 ? <ArrowDownRight className="w-5 h-5" /> : <ArrowUpRight className="w-5 h-5" />}
                      </div>
                      <div>
                        <p className="font-medium text-white capitalize">{tx.type}</p>
                        <p className="text-xs text-gray-400">{new Date(tx.date).toLocaleDateString()}</p>
                        {tx.recipient && (
                          <p className="text-xs text-brand-accent mt-0.5">
                            {tx.type === 'transfer_received' ? 'De: ' : 'Para: '}{tx.recipient}
                          </p>
                        )}
                      </div>
                    </div>
                    <div className="text-right">
                      <p className={`font-bold ${tx.amount > 0 ? 'text-green-400' : 'text-white'}`}>
                        {tx.amount > 0 ? '+' : ''}${Math.abs(tx.amount).toLocaleString(undefined, { minimumFractionDigits: 2 })}
                      </p>
                      <p className="text-xs text-gray-400 capitalize">{tx.status}</p>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* Right Column - AI Chat */}
          <div className="lg:col-span-1">
            <ChatBot onTransactionSuccess={fetchDashboardData} />
          </div>

        </div>
      </div>
      
      <TransactionModal 
        type={modalType} 
        onClose={() => setModalType(null)} 
        onSuccess={fetchDashboardData} 
      />
    </div>
  );
}
