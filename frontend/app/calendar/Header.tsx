'use client';

import Link from 'next/link';

interface HeaderProps {
  view: 'day' | 'week' | 'month';
  onViewChange: (view: 'day' | 'week' | 'month') => void;
  dateLabel: string;
  onNavigate: (direction: 'prev' | 'next') => void;
  onToday: () => void;
}

export default function CalendarHeader({
  view,
  onViewChange,
  dateLabel,
  onNavigate,
  onToday,
}: HeaderProps) {
  return (
    <header className="bg-white border-b border-slate-200 h-16 flex items-center justify-between px-6 flex-shrink-0 z-45 shadow-xs select-none">
      
      <div className="flex items-center gap-4">
        <Link href="/" className="text-sm font-medium text-slate-500 hover:text-slate-800 transition-colors">
          ← В дашборд
        </Link>
        <span className="text-sm font-bold text-indigo-600 bg-indigo-50 px-3 py-1 rounded-xl capitalize">
          {dateLabel}
        </span>
      </div>

      <div className="bg-slate-100 p-1 rounded-xl flex border border-slate-200">
        <button 
          onClick={() => onViewChange('day')}
          className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'day' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}
        >
          День
        </button>
        <button 
          onClick={() => onViewChange('week')}
          className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'week' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}
        >
          Неделя
        </button>
        <button 
          onClick={() => onViewChange('month')}
          className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-all ${view === 'month' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-500 hover:text-slate-800'}`}
        >
          Месяц
        </button>
      </div>

      <div className="flex items-center gap-1.5">
        <button 
          onClick={() => onNavigate('prev')}
          className="w-9 h-9 border border-slate-200 bg-white rounded-xl hover:bg-slate-50 text-xs font-bold flex items-center justify-center cursor-pointer transition-colors shadow-2xs"
          title="Назад"
        >
          ◀
        </button>
        <button 
          onClick={onToday}
          className="h-9 px-4 border border-slate-200 bg-white rounded-xl hover:bg-slate-50 text-xs font-semibold flex items-center justify-center cursor-pointer transition-colors shadow-2xs"
        >
          Сегодня
        </button>
        <button 
          onClick={() => onNavigate('next')}
          className="w-9 h-9 border border-slate-200 bg-white rounded-xl hover:bg-slate-50 text-xs font-bold flex items-center justify-center cursor-pointer transition-colors shadow-2xs"
          title="Вперед"
        >
          ▶
        </button>
      </div>

    </header>
  );
}
