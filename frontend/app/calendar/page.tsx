'use client';

import { useState, useEffect, useRef } from 'react';
import Link from 'next/link';
import { API_URL } from '../config';

interface Event {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
}

export default function CalendarPage() {
  const [events, setEvents] = useState<Event[]>([]);
  const [loading, setLoading] = useState(true);
  const [currentDate, setCurrentDate] = useState(new Date());
  const [view, setView] = useState<'day' | 'week' | 'month'>('week');
  
  // Состояния для модального окна
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [startTimeInput, setStartTimeInput] = useState('12:00'); // Прямой ввод времени
  const [endTimeInput, setEndTimeInput] = useState('13:00');     // Прямой ввод времени
  const [selectedDay, setSelectedDay] = useState<Date | null>(null);
  const [participantsInput, setParticipantsInput] = useState('');

  const scrollContainerRef = useRef<HTMLDivElement>(null);
  const isNavigatingRef = useRef(false);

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
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const savedView = localStorage.getItem('calendar_view');
    if (savedView === 'day' || savedView === 'week' || savedView === 'month') {
      setView(savedView);
    }
    fetchEvents();
  }, [currentDate, view]);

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
  const hours = Array.from({ length: 24 }, (_, i) => i);
  const offsetDays = view === 'day' ? 1 : view === 'week' ? 7 : 30;

  const navigateTime = (direction: 'prev' | 'next') => {
    const nextDate = new Date(currentDate);
    const multiplier = direction === 'prev' ? -1 : 1;
    nextDate.setDate(currentDate.getDate() + (offsetDays * multiplier));
    setCurrentDate(nextDate);
  };

  const handleScroll = (e: React.UIEvent<HTMLDivElement>) => {
    if (view !== 'day' || isNavigatingRef.current) return;
    const target = e.currentTarget;
    const { scrollTop, clientHeight, scrollHeight } = target;

    if (scrollTop + clientHeight >= scrollHeight - 5) {
      isNavigatingRef.current = true;
      const nextDate = new Date(currentDate);
      nextDate.setDate(currentDate.getDate() + 1);
      setCurrentDate(nextDate);
      setTimeout(() => { target.scrollTop = 5; isNavigatingRef.current = false; }, 150);
    } else if (scrollTop <= 1) {
      isNavigatingRef.current = true;
      const prevDate = new Date(currentDate);
      prevDate.setDate(currentDate.getDate() - 1);
      setCurrentDate(prevDate);
      setTimeout(() => { target.scrollTop = scrollHeight - clientHeight - 5; isNavigatingRef.current = false; }, 150);
    }
  };

  // 🌟 УМНЫЙ ПОИСК: Проверяет, пересекает ли событие данный час дня
  const getEventsForCell = (day: Date, hour: number) => {
    return events.filter(event => {
      const eventStart = new Date(event.start_time);
      const eventEnd = new Date(event.end_time);
      
      const isSameDay = eventStart.getFullYear() === day.getFullYear() &&
                        eventStart.getMonth() === day.getMonth() &&
                        eventStart.getDate() === day.getDate();

      if (!isSameDay) return false;

      // Событие активно в этот час, если час находится между стартом и концом встречи
      return hour >= eventStart.getHours() && hour < eventEnd.getHours();
    });
  };

  // Открытие окна по клику на ВСЮ ячейку
  const openCreateModal = (day: Date, hour: number) => {
    setSelectedDay(day);
    const hourStr = hour < 10 ? `0${hour}:00` : `${hour}:00`;
    const nextHourStr = (hour + 1) < 10 ? `0${hour + 1}:00` : `${hour + 1}:00`;
    
    setStartTimeInput(hourStr);
    setEndTimeInput(nextHourStr);
    setIsModalOpen(true);
  };

  const handleCreateEvent = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !selectedDay) return;

    const [startH, startM] = startTimeInput.split(':').map(Number);
    const [endH, endM] = endTimeInput.split(':').map(Number);

    const startTime = new Date(selectedDay);
    startTime.setHours(startH, startM, 0, 0);

    const endTime = new Date(selectedDay);
    endTime.setHours(endH, endM, 0, 0);

    const participantsArray = participantsInput
      .split(',')
      .map(email => email.trim())
      .filter(email => email !== '');

    try {
      const response = await fetch(`${API_URL}/events`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title,
          description,
          start_time: startTime.toISOString(),
          end_time: endTime.toISOString(),
          participants: participantsArray
        }),
        credentials: 'include',
      });

      const data = await response.json();
      if (!response.ok) throw new Error(data.error || 'Ошибка при создании события');

      setIsModalOpen(false);
      setTitle('');
      setDescription('');
      setParticipantsInput('');
      fetchEvents();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const getPrevDateLabel = () => { const d = new Date(currentDate); d.setDate(currentDate.getDate() - offsetDays); return d.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }); };
  const getNextDateLabel = () => { const d = new Date(currentDate); d.setDate(currentDate.getDate() + offsetDays); return d.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }); };
  const formatDateLabel = (date: Date) => { if (view === 'day') return date.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' }); return date.toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' }); };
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
      
      {view !== 'day' && (
        <>
          <button onClick={() => navigateTime('prev')} className="fixed left-2 top-1/2 -translate-y-1/2 z-50 bg-white hover:bg-slate-50 text-slate-700 w-14 h-14 rounded-full border border-slate-200 shadow-lg flex flex-col items-center justify-center cursor-pointer transition-all hover:scale-105 group select-none hidden lg:flex">
            <span className="text-sm font-bold leading-none">◀</span>
            <span className="text-[10px] text-slate-400 font-medium mt-1 opacity-0 group-hover:opacity-100 transition-opacity whitespace-nowrap">{getPrevDateLabel()}</span>
          </button>
          <button onClick={() => navigateTime('next')} className="fixed right-2 top-1/2 -translate-y-1/2 z-50 bg-white hover:bg-slate-50 text-slate-700 w-14 h-14 rounded-full border border-slate-200 shadow-lg flex flex-col items-center justify-center cursor-pointer transition-all hover:scale-105 group select-none hidden lg:flex">
            <span className="text-sm font-bold leading-none">▶</span>
            <span className="text-[10px] text-slate-400 font-medium mt-1 opacity-0 group-hover:opacity-100 transition-opacity whitespace-nowrap">{getNextDateLabel()}</span>
          </button>
        </>
      )}

      <header className="bg-white border-b border-slate-200 h-16 flex items-center justify-between px-6 flex-shrink-0 z-40 shadow-xs">
        <div className="flex items-center gap-4">
          <Link href="/" className="text-sm font-medium text-slate-500 hover:text-slate-800 transition-colors">← В дашборд</Link>
          <span className="text-sm font-bold text-indigo-600 bg-indigo-50 px-3 py-1 rounded-xl capitalize">{formatDateLabel(currentDate)}</span>
        </div>

        <div className="bg-slate-100 p-1 rounded-xl flex border border-slate-200">
          <button onClick={() => handleViewChange('day')} className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'day' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}>День</button>
          <button onClick={() => handleViewChange('week')} className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'week' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}>Неделя</button>
          <button onClick={() => handleViewChange('month')} className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'month' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}>Месяц</button>
        </div>

        <button onClick={() => setCurrentDate(new Date())} className="px-4 py-2 border border-slate-200 bg-white rounded-xl hover:bg-slate-50 text-xs font-semibold cursor-pointer transition-colors">Сегодня</button>
      </header>

      <main className="flex-1 p-4 md:p-6 overflow-hidden flex flex-col h-[calc(100vh-64px)] lg:px-20">
        <div className="bg-white rounded-3xl border border-slate-200 shadow-xs overflow-hidden flex flex-col h-full">
          
          {view !== 'month' ? (
            <div className="flex flex-col h-full overflow-hidden min-w-[600px]">
              
              {/* Шапка дней (Зафиксирована вверху) */}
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

              {/* Почасовая сетка скролла (24 часа) */}
              <div ref={scrollContainerRef} onScroll={handleScroll} className="flex-1 overflow-y-auto divide-y divide-slate-200 scroll-smooth bg-slate-50/20">
                {hours.map((hour) => (
                  <div key={hour} className="grid h-20 flex-shrink-0" style={{ gridTemplateColumns: `100px repeat(${displayedDays.length}, minmax(0, 1fr))` }}>
                    
                    {/* Левая колонка: Время */}
                    <div className="p-2 text-right border-r border-slate-200 bg-slate-50/30 pr-4 text-xs font-bold text-slate-400 select-none flex justify-end items-start pt-3 h-full font-mono">
                      {hour < 10 ? `0${hour}` : hour}:00
                    </div>

                    {/* Ячейки дней */}
                    {displayedDays.map((day, dayIdx) => {
                      const cellEvents = getEventsForCell(day, hour);
                      
                      return (
                        <div 
                          key={dayIdx} 
                          onClick={() => openCreateModal(day, hour)}
                          className="border-r border-slate-200 last:border-0 p-0.5 relative bg-white hover:bg-slate-50/70 transition-colors h-full cursor-pointer overflow-visible select-none"
                        >
                          {/* УМНЫЙ РЕНДЕРИНГ В СТИЛЕ GOOGLE (Параллельные карточки встают рядышком) */}
                          <div className="absolute inset-1 flex gap-1 h-[calc(100%-8px)] pointer-events-auto">
                            {cellEvents.map((event) => (
                              <div 
                                key={event.id}
                                onClick={(e) => { 
                                  e.stopPropagation(); 
                                  alert(`Событие: ${event.title}\nОписание: ${event.description || 'нет'}`); 
                                }}
                                className="flex-1 bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl p-2 shadow-xs transition-all overflow-hidden z-20"
                              >
                                <p className="text-xs font-bold leading-tight truncate">{event.title}</p>
                                <p className="text-[9px] text-indigo-200 font-mono mt-0.5">
                                  {new Date(event.start_time).toLocaleTimeString('ru-RU', {hour: '2-digit', minute:'2-digit'})}
                                </p>
                              </div>
                            ))}
                          </div>
                        </div>
                      );
                    })}

                  </div>
                ))}
              </div>

            </div>
          ) : (
            // РЕЖИМ 3: ЗАГЛУШКА МЕСЯЦА
            <div className="flex-1 flex flex-col items-center justify-center p-8 text-center bg-slate-50/30">
              <span className="text-5xl">📅</span>
              <h3 className="text-lg font-bold text-slate-800 mt-4">Календарная сетка месяца</h3>
              <p className="text-sm text-slate-500 max-w-sm mt-1">Отображение всех 30 дней в виде блоков. На этапе интеграции с API выведем сюда полную месячную матрицу!</p>
            </div>
          )}

        </div>
      </main>

      {/* 🌟 МОДАЛЬНОЕ ОКНО СОЗДАНИЯ МЕРОПРИЯТИЯ */}
      {isModalOpen && (
        <div className="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4 z-50">
          <div className="bg-white w-full max-w-md p-6 rounded-3xl border border-slate-200 shadow-xl space-y-4">
            <div>
              <h3 className="font-bold text-slate-900 text-lg">Новое мероприятие</h3>
              <p className="text-xs text-indigo-600 font-medium mt-0.5">
                Дата: {selectedDay?.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' })}
              </p>
            </div>

            <form onSubmit={handleCreateEvent} className="space-y-4">
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Название встречи</label>
                <input type="text" required value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Синхронизация по бэкенду" className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" />
              </div>

              {/* Удобный и точный ввод времени начала и окончания по стандарту Google */}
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
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">Пригласить коллег (Email через запятую)</label>
                <input type="text" value={participantsInput} onChange={(e) => setParticipantsInput(e.target.value)} placeholder="colleague@example.com, manager@example.com" className="w-full px-3 py-2.5 rounded-xl border border-slate-300 text-sm focus:outline-none focus:border-indigo-500" />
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
