import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { apiClient } from '../api/client';
import { Activity, ArrowLeft, ArrowDownRight, ArrowUpRight, Download, ChevronLeft, ChevronRight } from 'lucide-react';

export default function History() {
  const navigate = useNavigate();
  const [history, setHistory] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);

  const fetchHistory = async (pageToFetch: number) => {
    setLoading(true);
    try {
      const { data } = await apiClient.get(`account/history?page=${pageToFetch}&limit=10`);
      setHistory(data.history || []);
      setTotalPages(data.total_pages || 1);
      setPage(data.page || 1);
    } catch (err) {
      console.error('Failed to fetch history', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchHistory(1);
  }, []);

  const downloadCSV = () => {
    if (history.length === 0) return;
    const header = "ID,Tipo,Monto,Estado,Fecha,Destinatario\n";
    const csvContent = history.map(tx => {
      const date = new Date(tx.date).toLocaleString();
      const amount = tx.amount.toFixed(2);
      return `${tx.id},${tx.type},${amount},${tx.status},"${date}","${tx.recipient || ''}"`;
    }).join("\n");
    
    const blob = new Blob([header + csvContent], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.setAttribute("href", url);
    link.setAttribute("download", "historial_bancario.csv");
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  return (
    <div className="min-h-screen bg-brand-dark p-4 md:p-8">
      <div className="max-w-4xl mx-auto space-y-8 animate-fade-in-up">
        {/* Header */}
        <header className="flex items-center gap-4 glass-panel p-4 px-6">
          <button 
            onClick={() => navigate('/dashboard')}
            className="p-2 bg-white/5 hover:bg-white/10 text-gray-400 hover:text-white rounded-lg transition-colors"
          >
            <ArrowLeft className="w-5 h-5" />
          </button>
          <div className="flex-1">
            <h1 className="text-xl font-bold text-white flex items-center gap-2">
              <Activity className="w-5 h-5 text-brand-blue" />
              Historial de Transacciones
            </h1>
          </div>
          <button 
            onClick={downloadCSV}
            disabled={history.length === 0}
            className="flex items-center gap-2 px-4 py-2 bg-brand-blue hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-lg transition-colors text-sm font-medium"
          >
            <Download className="w-4 h-4" />
            CSV
          </button>
        </header>

        {/* List */}
        <div className="glass-panel p-6">
          {loading ? (
            <div className="flex justify-center py-12">
              <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-brand-accent"></div>
            </div>
          ) : history.length === 0 ? (
            <div className="text-center py-12">
              <div className="w-16 h-16 bg-white/5 rounded-full flex items-center justify-center mx-auto mb-4">
                <Activity className="w-8 h-8 text-gray-500" />
              </div>
              <h3 className="text-lg font-medium text-white mb-1">No hay transacciones recientes</h3>
              <p className="text-gray-400 text-sm">Tus operaciones aparecerán aquí.</p>
            </div>
          ) : (
            <div className="space-y-4">
              {history.map((tx: any) => (
                <div key={tx.id} className="flex flex-col sm:flex-row sm:items-center justify-between p-4 bg-white/5 rounded-xl border border-white/5 hover:bg-white/10 transition-colors gap-4">
                  <div className="flex items-center gap-4">
                    <div className={`w-12 h-12 rounded-full flex items-center justify-center ${tx.amount > 0 ? 'bg-green-500/20 text-green-400' : 'bg-red-500/20 text-red-400'}`}>
                      {tx.amount > 0 ? <ArrowDownRight className="w-6 h-6" /> : <ArrowUpRight className="w-6 h-6" />}
                    </div>
                    <div>
                      <p className="font-medium text-white capitalize">{tx.type}</p>
                      <p className="text-xs text-gray-400">
                        {new Date(tx.date).toLocaleDateString()} a las {new Date(tx.date).toLocaleTimeString()}
                      </p>
                      {tx.recipient && (
                        <p className="text-xs text-brand-accent mt-1">
                          {tx.type === 'transfer_received' ? 'De: ' : 'Para: '}{tx.recipient}
                        </p>
                      )}
                    </div>
                  </div>
                  <div className="text-left sm:text-right">
                    <p className={`font-bold text-lg ${tx.amount > 0 ? 'text-green-400' : 'text-white'}`}>
                      {tx.amount > 0 ? '+' : ''}${Math.abs(tx.amount).toLocaleString(undefined, { minimumFractionDigits: 2 })}
                    </p>
                    <span className="inline-block px-2 py-1 bg-white/10 rounded text-xs text-gray-300 capitalize mt-1">
                      {tx.status}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* Pagination Controls */}
          {!loading && history.length > 0 && totalPages > 1 && (
            <div className="mt-8 flex items-center justify-between border-t border-white/5 pt-4">
              <button
                onClick={() => fetchHistory(page - 1)}
                disabled={page === 1}
                className="flex items-center gap-2 px-4 py-2 bg-white/5 hover:bg-white/10 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-lg transition-colors text-sm"
              >
                <ChevronLeft className="w-4 h-4" />
                Anterior
              </button>
              <span className="text-sm text-gray-400">
                Página {page} de {totalPages}
              </span>
              <button
                onClick={() => fetchHistory(page + 1)}
                disabled={page === totalPages}
                className="flex items-center gap-2 px-4 py-2 bg-white/5 hover:bg-white/10 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-lg transition-colors text-sm"
              >
                Siguiente
                <ChevronRight className="w-4 h-4" />
              </button>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
