'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link'
import { API_URL } from './config';

interface AddressBook {
  id: number;
  name: string;
  description?: string;
  sync_token: string;
  created_at: string;
}

export default function DashboardPage() {
  const [books, setBooks] = useState<AddressBook[]>([]);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [createLoading, setCreateLoading] = useState(false);

  const fetchBooks = async () => {
    try {
      const response = await fetch(`${API_URL}/address-books`, {
        method: 'GET',
        credentials: 'include',
      });

      if (response.status === 401) {
        window.location.href = '/login';
        return;
      }

      if (!response.ok) throw new Error('Не удалось загрузить адресные книги');

      const data = await response.json();
      setBooks(data || []);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchBooks();
  }, []);

  const handleCreateBook = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;

    setCreateLoading(true);
    try {
      const response = await fetch(`${API_URL}/address-books`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, description }),
        credentials: 'include',
      });

      if (!response.ok) throw new Error('Ошибка при создании книги');

      setName('');
      setDescription('');
      fetchBooks();
    } catch (err: any) {
      alert(err.message);
    } finally {
      setCreateLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-50">
        <div className="animate-spin rounded-full h-10 w-8 border-4 border-indigo-600 border-t-transparent"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-50">
      <header className="bg-white border-b border-slate-200 sticky top-0 z-40">
        <div className="max-w-5xl mx-auto px-4 h-16 flex items-center justify-between">
          <h1 className="text-xl font-bold text-indigo-600 flex items-center gap-2">
            <span>📅</span> Тайм-Менеджер
          </h1>
          <div className="flex items-center gap-4">
            <Link 
              href="/calendar" 
              className="text-sm font-semibold text-indigo-600 hover:text-indigo-800 bg-indigo-50 hover:bg-indigo-100 px-4 py-2 rounded-xl transition-all cursor-pointer"
            >
              📅 Календарь
            </Link>
            <button 
              onClick={() => {
                document.cookie = "jwt_token=; path=/; expires=Thu, 01 Jan 1970 00:00:00 GMT;";
                window.location.href = '/login';
              }}
              className="text-sm font-medium text-red-500 hover:text-red-600 cursor-pointer"
            >
              Выйти
            </button>
          </div>
        </div>
      </header>

      <main className="max-w-5xl mx-auto px-4 py-8 grid grid-cols-1 md:grid-cols-3 gap-8">
        
        <div className="md:col-span-1">
          <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-xs sticky top-24">
            <h3 className="font-bold text-slate-900 text-lg mb-1">Новый раздел</h3>
            <p className="text-xs text-slate-500 mb-4">Создайте книгу для контактов (например: Семья, Работа)</p>

            <form onSubmit={handleCreateBook} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Название</label>
                <input 
                  type="text" required value={name} onChange={(e) => setName(e.target.value)} placeholder="Личные контакты"
                  className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" 
                />
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Описание</label>
                <textarea 
                  value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Друзья, родственники и близкие" rows={3}
                  className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" 
                />
              </div>
              <button 
                type="submit" disabled={createLoading}
                className="w-full bg-indigo-600 hover:bg-indigo-700 disabled:bg-indigo-400 text-white font-medium py-2.5 rounded-xl text-sm transition-colors cursor-pointer"
              >
                {createLoading ? 'Создание...' : 'Создать книгу'}
              </button>
            </form>
          </div>
        </div>

        <div className="md:col-span-2 space-y-4">
          <h2 className="text-lg font-bold text-slate-800">Мои Адресные Книги ({books.length})</h2>

          {error && (
            <div className="p-3 bg-red-50 border border-red-200 text-red-600 rounded-xl text-xs">
              {error}
            </div>
          )}

          {books.length > 0 ? (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              {books.map((book) => (
                <div key={book.id} className="bg-white p-5 rounded-2xl border border-slate-200 shadow-xs flex flex-col justify-between group hover:border-indigo-300 transition-colors">
                  <div>
                    <div className="flex items-start justify-between gap-2">
                      <h4 className="font-bold text-slate-900 leading-tight group-hover:text-indigo-600 transition-colors">{book.name}</h4>
                      <span className="text-[10px] bg-slate-100 text-slate-600 px-1.5 py-0.5 rounded font-mono font-bold whitespace-nowrap">
                        ID: {book.id}
                      </span>
                    </div>
                    {book.description && (
                      <p className="text-xs text-slate-500 mt-1.5 line-clamp-2">{book.description}</p>
                    )}
                  </div>
                  
                  <div className="border-t border-slate-100 mt-4 pt-3 flex items-center justify-between text-xs text-slate-400">
                    <span className="truncate max-w-[150px]" title={book.sync_token}>Token: {book.sync_token.substring(0, 12)}...</span>
                    <Link 
  href={`/address-books/${book.id}`}
  className="text-indigo-600 hover:text-indigo-800 font-semibold text-xs transition-colors cursor-pointer"
>
  Открыть ➔
</Link>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="text-center py-16 bg-white rounded-2xl border border-slate-200">
              <span className="text-4xl">📭</span>
              <p className="text-slate-500 font-medium mt-3">У вас пока нет адресных книг</p>
              <p className="text-xs text-slate-400 mt-1">Используйте форму слева, чтобы создать первую полку для контактов.</p>
            </div>
          )}
        </div>

      </main>
    </div>
  );
}
