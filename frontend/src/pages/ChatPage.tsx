import { useEffect, useState, type FormEvent } from 'react';
import { api } from '../shared/api/client';
import { useAuth } from '../shared/context/AuthContext';
import type { ChatMessage, User } from '../shared/types';

export function ChatPage() {
  const { user } = useAuth();
  const [conversations, setConversations] = useState<{ userId: number; user: User }[]>([]);
  const [mongoEnabled, setMongoEnabled] = useState(true);
  const [peerId, setPeerId] = useState<number | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [text, setText] = useState('');
  const [manualPeer, setManualPeer] = useState('');

  useEffect(() => {
    api.conversations().then((d) => {
      setConversations(d.conversations || []);
      setMongoEnabled(d.mongoEnabled);
    });
  }, []);

  useEffect(() => {
    if (peerId) {
      api.messages(peerId).then(setMessages);
      const t = setInterval(() => api.messages(peerId).then(setMessages), 3000);
      return () => clearInterval(t);
    }
  }, [peerId]);

  const send = async (e: FormEvent) => {
    e.preventDefault();
    if (!peerId || !text.trim()) return;
    await api.sendMessage(peerId, text);
    setText('');
    setMessages(await api.messages(peerId));
  };

  return (
    <div className="page chat-page">
      <h1>Личные сообщения</h1>
      {!mongoEnabled && (
        <p className="warn">
          MongoDB не запущен — сообщения не сохраняются. Запустите: docker compose up -d mongo
        </p>
      )}

      <div className="chat-layout">
        <aside className="card chat-sidebar">
          <h3>Диалоги</h3>
          {conversations.map((c) => (
            <button
              key={c.userId}
              type="button"
              className={`chat-peer ${peerId === c.userId ? 'active' : ''}`}
              onClick={() => setPeerId(c.userId)}
            >
              {c.user.firstName} {c.user.lastName}
            </button>
          ))}
          <div className="manual-peer">
            <input
              placeholder="ID пользователя"
              value={manualPeer}
              onChange={(e) => setManualPeer(e.target.value)}
            />
            <button type="button" className="btn btn-ghost btn-sm" onClick={() => setPeerId(Number(manualPeer))}>
              Открыть
            </button>
          </div>
        </aside>

        <section className="card chat-main">
          {peerId ? (
            <>
              <div className="messages">
                {messages.map((m, i) => (
                  <div
                    key={m.id || i}
                    className={`msg ${m.senderId === user?.id ? 'mine' : 'theirs'}`}
                  >
                    {m.content}
                  </div>
                ))}
              </div>
              <form onSubmit={send} className="chat-input">
                <input value={text} onChange={(e) => setText(e.target.value)} placeholder="Сообщение..." />
                <button type="submit" className="btn btn-primary">
                  Отправить
                </button>
              </form>
            </>
          ) : (
            <p className="muted">Выберите диалог или введите ID (2=Анна, 3=Иван, 4=Мария)</p>
          )}
        </section>
      </div>
    </div>
  );
}
