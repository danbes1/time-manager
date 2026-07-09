'use client';

import { useState, useEffect } from 'react';
import { API_URL } from '../config';

import CalendarHeader from './Header';
import CalendarHourGrid from './HourGrid';
import CalendarEventLayer from './EventLayer';
import CalendarMonthView from './MonthView';

interface Event {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
}

interface Contact {
  id: number;
  first_name: string;
  last_name?: string;
  email?: string;
}

export default function CalendarPage() {
  const [events, setEvents] = useState<Event[]>([]);
  const [loading, setLoading] = useState(true);
  const [currentDate, setCurrentDate] = useState(new Date());
  const [view, setView] = useState<'day' | 'week' | 'month'>('week');

  const [availableContacts, setAvailableContacts] = useState<Contact[]>([]);
  const [selectedEmails, setSelectedEmails] = useState<string[]>([]);

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [startTimeInput, setStartTimeInput] = useState('12:00');
  const [endTimeInput, setEndTimeInput] = useState('13:00');
  const [selectedDay, setSelectedDay] = useState<Date | null>(null);

  const hours = Array.from({ length: 24 }, (_, i) => i);

  const fetchEvents = async () => {
    try {
      const response = await fetch(`${API_URL}/events`, {
        method: 'GET',
        credentials: 'include',
      });
      if (response.status === 401) {
        window.location.href = '/login';
        return;
      }
      if (!response.ok) throw new Error('Не удалось загрузить календарь');
      const data = await response.json();
      setEvents(data || []);
    } catch (err: any) {
      console.error(err.message);
    }
  };

  const fetchContacts = async () => {
    try {
      const response = await fetch(`${API_URL}/contacts`, {
        method: 'GET',
        credentials: 'include',
      });
      if (response.ok) {
        const data = await response.json();
        setAvailableContacts((data || []).filter((c: Contact) => c.email));
      }
    } catch (err) {
      console.error("Ошибка загрузки контактов для инпута:", err);
    }
  };

  useEffect(() => {
    const savedView = localStorage.getItem('calendar_view');
    if (savedView === 'day' || savedView === 'week' || savedView === 'month') {
      setView(savedView as 'day' | 'week' | 'month');
    }
    
    Promise.all([fetchEvents(), fetchContacts()]).then(() => {
      setLoading(false);
    });
  }, [currentDate, view]);

  const handleViewChange = (newView: 'day' | 'week' | 'month') => {
    setView(newView);
    localStorage.setItem('calendar_view', newView);
  };

  const getDaysOfWeek = (date: Date) => {
    const currentDay = date.getDay();
    const distanceToMonday = currentDay === 0 ? -6 : 1 - currentDay;
    const monday = new Date(date);
    monday.setDate(date.getDate() + distanceToMonday);

    const days = [];
    for (let i = 0; i < 7; i++) {
      const day = new Date(monday);
      day.setDate(monday.getDate() + i);
      days.push(day);
    }
    return days;
  };

  const daysOfWeek = getDaysOfWeek(currentDate);
  const offsetDays = view === 'day' ? 1 : view === 'week' ? 7 : 30;

  const handleNavigate = (direction: 'prev' | 'next') => {
    const nextDate = new Date(currentDate);
    const multiplier = direction === 'prev' ? -1 : 1;
    nextDate.setDate(currentDate.getDate() + (offsetDays * multiplier));
    setCurrentDate(nextDate);
  };

  const handleCellClick = (day: Date, hour: number) => {
    const cleanDay = new Date(day.getFullYear(), day.getMonth(), day.getDate());
    setSelectedDay(cleanDay);
    
    const hourStr = hour < 10 ? `0${hour}:00` : `${hour}:00`;
    const nextHourStr = (hour + 1) < 10 ? `0${hour + 1}:00` : `${hour + 1}:00`;
    
    setStartTimeInput(hourStr);
    setEndTimeInput(nextHourStr);
    setSelectedEmails([]);
    setIsModalOpen(true);
  };

  const handleCreateEvent = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !selectedDay) return;

    const [startH, startM] = startTimeInput.split(':').map(Number);
    const [endH, endM] = endTimeInput.split(':').map(Number);

    const startTime = new Date(selectedDay.getFullYear(), selectedDay.getMonth(), selectedDay.getDate(), startH, startM);
    const endTime = new Date(selectedDay.getFullYear(), selectedDay.getMonth(), selectedDay.getDate(), endH, endM);

    try {
      const response = await fetch(`${API_URL}/events`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title,
          description,
          start_time: startTime.toISOString(),
          end_time: endTime.toISOString(),
          participants: selectedEmails
        }),
        credentials: 'include',
      });

      const data = await response.json();
      if (!response.ok) throw new Error(data.error || 'Ошибка при создании события');

      setIsModalOpen(false);
      setTitle('');
      setDescription('');
      setSelectedEmails([]);
      fetchEvents();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const toggleParticipant = (email: string) => {
    if (selectedEmails.includes(email)) {
      setSelectedEmails(selectedEmails.filter(e => e !== email));
    } else {
      setSelectedEmails([...selectedEmails, email]);
    }
  };

  const formatDateLabel = (date: Date) => {
    if (view === 'day') {
      return date.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' });
    }
    return date.toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' });
  };

  const displayedDays = view === 'day' ? [currentDate] : daysOfWeek;

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-slate-50">
        <div className="animate-spin rounded-full h-10 w-8 border-4 border-indigo-600 border-t-transparent"></div>
      </div>
    );
  }

  return (
    <div className="h-screen max-h-screen bg-slate-50 flex flex-col overflow-hidden relative">
      
      <CalendarHeader 
        view={view}
        onViewChange={handleViewChange}
        dateLabel={formatDateLabel(currentDate)}
        onNavigate={handleNavigate}
        onToday={() => setCurrentDate(new Date())}
      />

      <main className="flex-1 p-4 md:p-6 overflow-hidden flex flex-col h-[calc(100vh-64px)] lg:px-20">
        <div className="bg-white rounded-3xl border border-slate-200 shadow-xs overflow-hidden flex flex-col h-full">
          
          {view !== 'month' ? (
            <div className="flex flex-col h-full overflow-hidden min-w-[600px] relative">
              
              <div className="grid border-b border-slate-200 bg-slate-50/70 text-center flex-shrink-0" style={{ gridTemplateColumns: `100px repeat(${displayedDays.length}, minmax(0, 1fr))` }}>
                <div className="p-4 border-r border-slate-200 bg-slate-100/30"></div>
                {displayedDays.map((day, idx) => {
                  const isToday = day.toDateString() === new Date().toDateString();
                  return (
                    <div key={idx} className={`p-4 border-r border-slate-200 last:border-0 ${isToday ? 'bg-indigo-50/30' : ''}`}>
                      <p className="text-xs font-semibold text-slate-400 uppercase tracking-wider">{day.toLocaleDateString('ru-RU', { weekday: 'short' })}</p>
                      <p className={`text-base font-bold mt-0.5 inline-block w-7 h-7 leading-7 rounded-full ${isToday ? 'bg-indigo-600 text-white' : 'text-slate-800'}`}>{day.getDate()}</p>
                    </div>
                  );
                })}
              </div>
              <div className="flex-1 overflow-y-auto relative bg-slate-50/10">
                
                <CalendarHourGrid hours={hours} columnsCount={displayedDays.length} />

                <CalendarEventLayer 
                  displayedDays={displayedDays}
                  hours={hours}
                  events={events}
                  onCellClick={handleCellClick}
                />

              </div>

            </div>
          ) : (
            <CalendarMonthView 
              currentDate={currentDate}
              events={events}
            />
          )}

        </div>
      </main>

      {isModalOpen && (
        <div className="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4 z-50">
          <div className="bg-white w-full max-w-md p-6 rounded-3xl border border-slate-200 shadow-xl space-y-4">
            <div>
              <h3 className="font-bold text-slate-900 text-lg">Новое мероприятие</h3>
              <p className="text-xs text-indigo-600 font-medium mt-0.5">Дата: {selectedDay?.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })}</p>
            </div>
            <form onSubmit={handleCreateEvent} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Название встречи</label>
                <input type="text" required value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Синхронизация по бэкенду" className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Начало</label>
                  <input type="time" required value={startTimeInput} onChange={(e) => setStartTimeInput(e.target.value)} className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm bg-white focus:outline-none focus:border-indigo-500 font-mono" />
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Окончание</label>
                  <input type="time" required value={endTimeInput} onChange={(e) => setEndTimeInput(e.target.value)} className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm bg-white focus:outline-none focus:border-indigo-500 font-mono" />
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Описание / Повестка</label>
                <textarea value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Обсуждаем структуру БД и CardDAV..." rows={2} className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" />
              </div>

              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Пригласить коллег из адресной книги</label>
                
                {availableContacts.length > 0 ? (
                  <div className="flex flex-wrap gap-1.5 max-h-24 overflow-y-auto border border-slate-200 p-2.5 rounded-xl bg-slate-50/50 mt-1">
                    {availableContacts.map((contact) => {
                      const isSelected = selectedEmails.includes(contact.email!);
                      return (
                        <button
                          key={contact.id}
                          type="button"
                          onClick={() => toggleParticipant(contact.email!)}
                          className={`text-xs px-2.5 py-1 rounded-lg border font-medium transition-all cursor-pointer ${
                            isSelected 
                              ? 'bg-indigo-600 text-white border-indigo-600 shadow-2xs' 
                              : 'bg-white text-slate-600 border-slate-200 hover:bg-slate-50'
                          }`}
                        >
                          👤 {contact.first_name} {contact.last_name || ''}
                        </button>
                      );
                    })}
                  </div>
                ) : (
                  <p className="text-xs text-slate-400 mt-1">В вашей адресной книге пока нет контактов с email-адресами.</p>
                )}
                
                {selectedEmails.length > 0 && (
                  <p className="text-[10px] text-indigo-600 font-semibold mt-1">Выбрано участников: {selectedEmails.length}</p>
                )}
              </div>

              <div className="flex gap-2 pt-2">
                <button type="button" onClick={() => setIsModalOpen(false)} className="w-1/2 border border-slate-300 py-2.5 rounded-xl text-sm font-medium hover:bg-slate-50 cursor-pointer">Отмена</button>
                <button type="submit" className="w-1/2 bg-indigo-600 hover:bg-indigo-700 text-white py-2.5 rounded-xl text-sm font-medium cursor-pointer transition-colors">Запланировать</button>
              </div>
            </form>
          </div>
        </div>
      )}

    </div>
  );
}
