'use client';

interface Event {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
}

interface MonthViewProps {
  currentDate: Date;
  events: Event[];
}

export default function CalendarMonthView({ currentDate, events }: MonthViewProps) {
  const getDaysForMonth = (date: Date) => {
    const year = date.getFullYear();
    const month = date.getMonth();

    const firstDayOfMonth = new Date(year, month, 1);
    let startDayOfWeek = firstDayOfMonth.getDay();
    startDayOfWeek = startDayOfWeek === 0 ? 7 : startDayOfWeek;

    const startCalendarDate = new Date(firstDayOfMonth);
    startCalendarDate.setDate(firstDayOfMonth.getDate() - (startDayOfWeek - 1));

    const days = [];
    for (let i = 0; i < 42; i++) {
      const day = new Date(startCalendarDate);
      day.setDate(startCalendarDate.getDate() + i);
      days.push(day);
    }
    return days;
  };

  const daysInMatrix = getDaysForMonth(currentDate);
  const weekDaysShort = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];

  const getEventsForDay = (day: Date) => {
    return events.filter((event) => {
      const start = new Date(event.start_time);
      return (
        start.getFullYear() === day.getFullYear() &&
        start.getMonth() === day.getMonth() &&
        start.getDate() === day.getDate()
      );
    });
  };

  return (
    <div className="flex flex-col h-full overflow-hidden select-none">
      
      <div className="grid grid-cols-7 border-b border-slate-200 bg-slate-50/70 text-center flex-shrink-0">
        {weekDaysShort.map((day, idx) => (
          <div key={idx} className="p-3 text-xs font-bold text-slate-400 uppercase tracking-wider border-r border-slate-200 last:border-0">
            {day}
          </div>
        ))}
      </div>

      <div className="flex-1 grid grid-cols-7 grid-rows-6 divide-x divide-y divide-slate-200 border-b border-slate-200">
        {daysInMatrix.map((day, idx) => {
          const isToday = day.toDateString() === new Date().toDateString();
          const isCurrentMonth = day.getMonth() === currentDate.getMonth();
          const dayEvents = getEventsForDay(day);

          return (
            <div 
              key={idx} 
              className={`p-2 flex flex-col justify-between min-h-0 bg-white transition-colors hover:bg-slate-50/50 ${
                !isCurrentMonth ? 'bg-slate-50/30 text-slate-300' : 'text-slate-800'
              }`}
            >
              <div className="flex justify-between items-center flex-shrink-0">
                <span 
                  className={`text-xs font-bold w-6 h-6 leading-6 text-center rounded-full ${
                    isToday ? 'bg-indigo-600 text-white' : !isCurrentMonth ? 'text-slate-300' : 'text-slate-700'
                  }`}
                >
                  {day.getDate()}
                </span>
                
                {dayEvents.length > 0 && isCurrentMonth && (
                  <span className="text-[10px] bg-indigo-50 text-indigo-600 font-bold px-1.5 py-0.5 rounded-md">
                    {dayEvents.length}
                  </span>
                )}
              </div>

              <div className="flex-1 mt-1 space-y-1 overflow-y-auto max-h-[70px] pr-0.5">
                {isCurrentMonth && dayEvents.slice(0, 3).map((event) => (
                  <div 
                    key={event.id}
                    onClick={() => alert(`📌 ${event.title}\n${event.description || ''}`)}
                    className="bg-indigo-600 text-white rounded-md px-1.5 py-0.5 text-[10px] font-medium truncate cursor-pointer hover:bg-indigo-700 transition-colors"
                    title={event.title}
                  >
                    {event.title}
                  </div>
                ))}
                {dayEvents.length > 3 && isCurrentMonth && (
                  <p className="text-[9px] text-slate-400 font-semibold px-1">+ еще {dayEvents.length - 3}</p>
                )}
              </div>

            </div>
          );
        })}
      </div>

    </div>
  );
}
