'use client';

interface Event {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
}

interface EventLayerProps {
  displayedDays: Date[];
  hours: number[];
  events: Event[];
  onCellClick: (day: Date, hour: number) => void;
}

export default function CalendarEventLayer({
  displayedDays,
  hours,
  events,
  onCellClick,
}: EventLayerProps) {
  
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

  const getEventVerticalStyles = (event: Event) => {
    const start = new Date(event.start_time);
    const end = new Date(event.end_time);

    const startMinutes = start.getHours() * 60 + start.getMinutes();
    const endMinutes = end.getHours() * 60 + end.getMinutes();
    const durationMinutes = Math.max(5, endMinutes - startMinutes);

    const hourHeight = 80;
    const top = (startMinutes / 60) * hourHeight;
    const height = (durationMinutes / 60) * hourHeight;

    return { top, height };
  };

  const layoutEvents = (dayEvents: Event[]) => {
    const sorted = [...dayEvents].sort(
      (a, b) => new Date(a.start_time).getTime() - new Date(b.start_time).getTime()
    );

    const groups: Event[][] = [];
    
    sorted.forEach((event) => {
      let placed = false;
      for (const group of groups) {
        const match = group.some((e) => {
          const eStart = new Date(e.start_time).getTime();
          const eEnd = new Date(e.end_time).getTime();
          const curStart = new Date(event.start_time).getTime();
          const curEnd = new Date(event.end_time).getTime();
          return curStart < eEnd && curEnd > eStart;
        });
        
        if (match) {
          group.push(event);
          placed = true;
          break;
        }
      }
      if (!placed) {
        groups.push([event]);
      }
    });

    const stylesMap = new Map<number, { width: string; left: string }>();

    groups.forEach((group) => {
      const columns: Event[][] = [];
      
      group.forEach((event) => {
        let colIdx = 0;
        while (true) {
          if (!columns[colIdx]) {
            columns[colIdx] = [];
          }
          const hasOverlap = columns[colIdx].some((e) => {
            return new Date(event.start_time).getTime() < new Date(e.end_time).getTime() &&
                   new Date(event.end_time).getTime() > new Date(e.start_time).getTime();
          });
          if (!hasOverlap) {
            columns[colIdx].push(event);
            break;
          }
          colIdx++;
        }
      });

      const totalCols = columns.length;
      columns.forEach((col, colIdx) => {
        col.forEach((event) => {
          const width = 100 / totalCols;
          const left = colIdx * width;
          stylesMap.set(event.id, {
            width: `${width - 2}%`,
            left: `${left}%`,
          });
        });
      });
    });

    return stylesMap;
  };

  return (
    <div 
      className="absolute inset-0 top-0 left-[100px] pointer-events-auto grid" 
      style={{ gridTemplateColumns: `repeat(${displayedDays.length}, minmax(0, 1fr))` }}
    >
      {displayedDays.map((day, dayIdx) => {
        const dayEvents = getEventsForDay(day);
        const horizontalStyles = layoutEvents(dayEvents);

        return (
          <div key={dayIdx} className="relative h-full border-r border-slate-200 last:border-0">
            
            {hours.map((hour) => (
              <div 
                key={hour} 
                onClick={() => onCellClick(day, hour)} 
                className="h-20 hover:bg-indigo-50/10 transition-colors border-b border-transparent cursor-pointer relative group flex items-center justify-center text-slate-300 text-lg font-light"
              >
                <span className="opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none">+</span>
              </div>
            ))}

            {dayEvents.map((event) => {
              const vert = getEventVerticalStyles(event);
              const horiz = horizontalStyles.get(event.id) || { width: '96%', left: '0%' };

              return (
                <div 
                  key={event.id}
                  onClick={(e) => { 
                    e.stopPropagation(); 
                    alert(`📌 Событие: ${event.title}\nОписание: ${event.description || 'нет'}`); 
                  }}
                  style={{
                    top: `${vert.top}px`,
                    height: `${vert.height}px`,
                    width: horiz.width,
                    left: horiz.left,
                  }}
                  className="absolute bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl p-2 shadow-xs transition-all overflow-hidden z-20 cursor-pointer flex flex-col justify-start border border-white/10"
                  title={event.description}
                >
                  <p className="text-xs font-bold leading-tight truncate">{event.title}</p>
                  <p className="text-[9px] text-indigo-200 font-mono mt-0.5">
                    {new Date(event.start_time).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })} - {new Date(event.end_time).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' })}
                  </p>
                </div>
              );
            })}

          </div>
        );
      })}
    </div>
  );
}
