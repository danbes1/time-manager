'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { API_URL } from '../config';

interface Participant {
  email: string;
  status: string;
}

interface Event {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
  participants?: Participant[];
}

export default function CalendarPage() {
  const [events, setEvents] = useState<Event[]>([]);
  const [loading, setLoading] = useState(true);
  const [currentDate, setCurrentDate] = useState(new Date());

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
  const hours = Array.from({ length: 13 }, (_, i) => i + 8);

  useEffect(() => {
    setEvents([]);
    setLoading(false);
  }, [currentDate]);

  const formatDateLabel = (date: Date) => {
    return date.toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' });
  };

  return (
    <div className="min-h-screen bg-slate-50 flex flex-col">
      {/* Шапка календаря */}
      <header className="bg-white border-b border-slate-200 h-16 flex items-center justify-between px-6 sticky top-0 z-40">
        <div className="flex items-center gap-4">
          <Link href="/" className="text-sm font-medium text-slate-500 hover:text-slate-800 transition-colors">
            ← В дашборд
          </Link>
          <h1 className="text-xl font-bold text-slate-900">Календарь мероприятий</h1>
          <span className="text-sm font-medium text-indigo-600 bg-indigo-50 px-3 py-1 rounded-full capitalize">
            {formatDateLabel(currentDate)}
          </span>
        </div>
        <div className="flex gap-2">
          <button 
            onClick={() => {
              const prev = new Date(currentDate);
              prev.setDate(currentDate.getDate() - 7);
              setCurrentDate(prev);
            }}
            className="p-2 border border-slate-200 rounded-xl hover:bg-slate-50 text-sm font-medium cursor-pointer transition-colors"
          >
            ◀ Назад
          </button>
          <button 
            onClick={() => setCurrentDate(new Date())}
            className="p-2 border border-slate-200 rounded-xl hover:bg-slate-50 text-sm font-medium cursor-pointer transition-colors"
          >
            Сегодня
          </button>
          <button 
            onClick={() => {
              const next = new Date(currentDate);
              next.setDate(currentDate.getDate() + 7);
              setCurrentDate(next);
            }}
            className="p-2 border border-slate-200 rounded-xl hover:bg-slate-50 text-sm font-medium cursor-pointer transition-colors"
          >
            Вперед ▶
          </button>
        </div>
      </header>

      <main className="flex-1 p-6 max-w-7xl w-full mx-auto overflow-auto">
        <div className="bg-white rounded-3xl border border-slate-200 shadow-xs overflow-hidden min-w-[800px]">
          
          <div className="grid grid-cols-8 border-b border-slate-100 bg-slate-50/70 text-center">
            <div className="p-4 border-r border-slate-100"></div>
            {daysOfWeek.map((day, idx) => {
              const isToday = day.toDateString() === new Date().toDateString();
              return (
                <div key={idx} className={`p-4 border-r border-slate-100 last:border-0 ${isToday ? 'bg-indigo-50/50' : ''}`}>
                  <p className="text-xs font-semibold text-slate-400 uppercase tracking-wider">
                    {day.toLocaleDateString('ru-RU', { weekday: 'short' })}
                  </p>
                  <p className={`text-lg font-bold mt-0.5 inline-block w-8 h-8 leading-8 rounded-full ${isToday ? 'bg-indigo-600 text-white' : 'text-slate-800'}`}>
                    {day.getDate()}
                  </p>
                </div>
              );
            })}
          </div>

          <div className="divide-y divide-slate-100">
            {hours.map((hour) => (
              <div key={hour} className="grid grid-cols-8 h-20 group">
                
                <div className="p-2 text-right border-r border-slate-100 pr-4 text-xs font-semibold text-slate-400 relative -top-3 select-none">
                  {hour}:00
                </div>

                {daysOfWeek.map((_, dayIdx) => (
                  <div 
                    key={dayIdx} 
                    className="border-r border-slate-100 last:border-0 p-1 relative bg-white group-hover:bg-slate-50/30 transition-colors"
                  >
                    <button className="absolute inset-0 w-full h-full opacity-0 group-hover:opacity-100 flex items-center justify-center text-slate-300 hover:text-indigo-600 hover:bg-indigo-50/40 text-xl font-light transition-all cursor-pointer">
                      +
                    </button>
                    
                  </div>
                ))}

              </div>
            ))}
          </div>

        </div>
      </main>
    </div>
  );
}
