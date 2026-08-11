import { useState, useRef, useEffect } from 'react';
import { Send, Bot, User, CheckCircle, XCircle, Loader2 } from 'lucide-react';
import { apiClient } from '../api/client';

interface Message {
  id: string;
  sender: 'user' | 'bot';
  text: string;
  isConfirmation?: boolean;
  intentId?: string;
  status?: 'pending' | 'confirmed' | 'cancelled';
}

export default function ChatBot({ onTransactionSuccess }: { onTransactionSuccess: () => void }) {
  const [messages, setMessages] = useState<Message[]>([
    {
      id: 'welcome',
      sender: 'bot',
      text: '¡Hola! Soy tu asistente bancario de IA. Puedes pedirme que consulte tu saldo, vea tu historial o prepare una transferencia.',
    },
  ]);
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!input.trim() || loading) return;

    const userText = input.trim();
    setInput('');
    setMessages((prev) => [...prev, { id: Date.now().toString(), sender: 'user', text: userText }]);
    setLoading(true);

    try {
      const { data } = await apiClient.post('chat', { prompt: userText });
      
      const newBotMsg: Message = {
        id: (Date.now() + 1).toString(),
        sender: 'bot',
        text: data.response,
      };

      if (data.requires_confirmation) {
        newBotMsg.isConfirmation = true;
        newBotMsg.intentId = data.transaction_intent_id;
        newBotMsg.status = 'pending';
      }

      setMessages((prev) => [...prev, newBotMsg]);
    } catch (err: any) {
      const errorMessage = err.response?.data?.error || 'Lo siento, encontré un error al procesar tu solicitud.';
      setMessages((prev) => [
        ...prev,
        { id: Date.now().toString(), sender: 'bot', text: `Error: ${errorMessage}` },
      ]);
    } finally {
      setLoading(false);
    }
  };

  const handleConfirm = async (messageId: string, intentId: string) => {
    try {
      await apiClient.post('chat/confirm', { transaction_intent_id: intentId });
      
      setMessages((prev) =>
        prev.map((msg) =>
          msg.id === messageId ? { ...msg, status: 'confirmed', text: '✅ ¡Transacción Confirmada y Ejecutada!' } : msg
        )
      );
      onTransactionSuccess();
    } catch (err: any) {
      setMessages((prev) =>
        prev.map((msg) =>
          msg.id === messageId ? { ...msg, status: 'cancelled', text: `❌ Falló: ${err.response?.data?.error || 'Error desconocido'}` } : msg
        )
      );
    }
  };

  const handleCancel = (messageId: string) => {
    setMessages((prev) =>
      prev.map((msg) =>
        msg.id === messageId ? { ...msg, status: 'cancelled', text: '🚫 Transacción Cancelada' } : msg
      )
    );
  };

  return (
    <div className="flex flex-col h-[500px] glass-panel bg-white/5 overflow-hidden">
      <div className="p-4 border-b border-white/10 bg-black/20 flex items-center gap-3">
        <div className="w-10 h-10 rounded-full bg-brand-accent/20 flex items-center justify-center">
          <Bot className="w-6 h-6 text-brand-accent" />
        </div>
        <div>
          <h3 className="font-semibold text-white">Asistente de IA</h3>
          <p className="text-xs text-brand-accent">Impulsado por MCP y Llama 3</p>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto p-4 space-y-4">
        {messages.map((msg) => (
          <div key={msg.id} className={`flex ${msg.sender === 'user' ? 'justify-end' : 'justify-start'}`}>
            <div
              className={`max-w-[85%] rounded-2xl p-3 ${
                msg.sender === 'user'
                  ? 'bg-brand-blue text-white rounded-tr-none'
                  : 'bg-white/10 text-gray-100 rounded-tl-none'
              }`}
            >
              <div className="flex items-center gap-2 mb-1">
                {msg.sender === 'bot' ? <Bot className="w-4 h-4 opacity-50" /> : <User className="w-4 h-4 opacity-50" />}
                <span className="text-xs opacity-50 font-medium">
                  {msg.sender === 'bot' ? 'Asistente' : 'Tú'}
                </span>
              </div>
              <p className="whitespace-pre-wrap text-sm">{msg.text}</p>
              
              {msg.isConfirmation && msg.status === 'pending' && (
                <div className="mt-4 flex gap-2">
                  <button
                    onClick={() => handleConfirm(msg.id, msg.intentId!)}
                    className="flex-1 bg-green-500/20 hover:bg-green-500/30 text-green-400 border border-green-500/50 rounded-lg py-2 text-sm font-medium transition-colors flex items-center justify-center gap-2"
                  >
                    <CheckCircle className="w-4 h-4" /> Confirmar
                  </button>
                  <button
                    onClick={() => handleCancel(msg.id)}
                    className="flex-1 bg-red-500/20 hover:bg-red-500/30 text-red-400 border border-red-500/50 rounded-lg py-2 text-sm font-medium transition-colors flex items-center justify-center gap-2"
                  >
                    <XCircle className="w-4 h-4" /> Cancelar
                  </button>
                </div>
              )}
            </div>
          </div>
        ))}
        {loading && (
          <div className="flex justify-start">
            <div className="bg-white/10 rounded-2xl rounded-tl-none p-4">
              <Loader2 className="w-5 h-5 animate-spin text-brand-accent" />
            </div>
          </div>
        )}
        <div ref={messagesEndRef} />
      </div>

      <form onSubmit={handleSend} className="p-4 border-t border-white/10 bg-black/20">
        <div className="relative flex items-center">
          <input
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Escribe tu mensaje..."
            className="w-full bg-white/5 border border-white/10 rounded-full pl-4 pr-12 py-3 text-sm text-white focus:outline-none focus:border-brand-accent transition-colors"
          />
          <button
            type="submit"
            disabled={!input.trim() || loading}
            className="absolute right-2 p-2 bg-brand-accent hover:bg-brand-blue rounded-full text-white transition-colors disabled:opacity-50"
          >
            <Send className="w-4 h-4" />
          </button>
        </div>
      </form>
    </div>
  );
}
