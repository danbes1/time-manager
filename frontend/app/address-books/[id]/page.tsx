'use client';

import { useEffect, useState } from 'react';
import { API_URL } from '../../config';
import Link from 'next/link';

interface Contact {
  id: number;
  first_name: string;
  last_name?: string;
  phone?: string;
  email?: string;
  company?: string;
}

export default function AddressBookPage({ params }: { params: { id: string } }) {
  const [contacts, setContacts] = useState<Contact[]>([]);
  const [loading, setLoading] = useState(true);
  const [vcardText, setVcardText] = useState('');
  const [importLoading, setImportLoading] = useState(false);

  const fetchContacts = async () => {
    try {
      const response = await fetch(`${API_URL}/address-books/${params.id}/contacts`, {
        method: 'GET',
        credentials: 'include',
      });
      if (!response.ok) throw new Error('Ошибка загрузки контактов');
      const data = await response.json();
      setContacts(data || []);
    } catch (err: any) {
      alert(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchContacts();
  }, [params.id]);

  const handleImport = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!vcardText.trim()) return;

    setImportLoading(true);
    try {
      const response = await fetch(`${API_URL}/address-books/${params.id}/contacts/import`, {
        method: 'POST',
        headers: { 'Content-Type': 'text/plain' },
        body: vcardText,
        credentials: 'include',
      });

      const data = await response.json();
      if (!response.ok) throw new Error(data.error || 'Ошибка импорта');

      setVcardText('');
      fetchContacts();
    } catch (err: any) {
      alert(err.message);
    } finally {
      setImportLoading(false);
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
          <div className="flex items-center gap-4">
            <Link href="/" className="text-sm font-medium text-slate-500 hover:text-slate-800 transition-colors">
              ← Назад
            </Link>
            <h1 className="text-xl font-bold text-slate-900">Контакты книги #{params.id}</h1>
          </div>
        </div>
      </header>

      <main className="max-w-5xl mx-auto px-4 py-8 grid grid-cols-1 md:grid-cols-3 gap-8">
        
        <div className="md:col-span-1">
          <div className="bg-white p-6 rounded-2xl border border-slate-200 shadow-xs sticky top-24">
            <h3 className="font-bold text-slate-900 text-lg mb-1">Импорт vCard</h3>
            <p className="text-xs text-slate-500 mb-4">Вставьте текстовый блок контакта в формате vCard (RFC 6350)</p>

            <form onSubmit={handleImport} className="space-y-4">
              <div>
                <textarea 
                  required value={vcardText} onChange={(e) => setVcardText(e.target.value)} 
                  placeholder={"BEGIN:VCARD\nVERSION:3.0\nFN:Иван Иванов\nTEL:+79991234567\nEND:VCARD"} 
                  rows={8}
                  className="w-full p-3 rounded-xl border border-slate-300 text-xs font-mono focus:outline-none focus:border-indigo-500" 
                />
              </div>
              <button 
                type="submit" disabled={importLoading}
                className="w-full bg-indigo-600 hover:bg-indigo-700 disabled:bg-indigo-400 text-white font-medium py-2.5 rounded-xl text-sm transition-colors cursor-pointer"
              >
                {importLoading ? 'Импорт...' : 'Распознать и импортировать'}
              </button>
            </form>
          </div>
        </div>

        <div className="md:col-span-2 space-y-4">
          <h2 className="text-lg font-bold text-slate-800">Список контактов ({contacts.length})</h2>

          {contacts.length > 0 ? (
            <div className="bg-white rounded-2xl border border-slate-200 overflow-hidden shadow-xs">
              <table className="w-full text-left border-collapse">
                <thead>
                  <tr className="border-b border-slate-100 bg-slate-50 text-xs font-semibold text-slate-400 uppercase tracking-wider">
                    <th className="p-4">Имя</th>
                    <th className="p-4">Телефон</th>
                    <th className="p-4">Email</th>
                    <th className="p-4">Компания</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 text-sm">
                  {contacts.map((c) => (
                    <tr key={c.id} className="hover:bg-slate-50/50 transition-colors">
                      <td className="p-4 font-medium text-slate-900">{c.first_name} {c.last_name}</td>
                      <td className="p-4 text-slate-600 font-mono text-xs">{c.phone || '—'}</td>
                      <td className="p-4 text-slate-500">{c.email || '—'}</td>
                      <td className="p-4 text-slate-500">{c.company || '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <div className="text-center py-16 bg-white rounded-2xl border border-slate-200">
              <span className="text-4xl">📇</span>
              <p className="text-slate-500 font-medium mt-3">В этой книге пока нет контактов</p>
              <p className="text-xs text-slate-400 mt-1">Используйте форму слева, чтобы импортировать первый vCard.</p>
            </div>
          )}
        </div>

      </main>
    </div>
  );
}
