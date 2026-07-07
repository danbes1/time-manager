'use client';

interface HourGridProps {
  hours: number[];
  columnsCount: number;
}

export default function CalendarHourGrid({ hours, columnsCount }: HourGridProps) {
  return (
    <div className="divide-y divide-slate-200 pointer-events-none select-none">
      {hours.map((hour) => (
        <div 
          key={hour} 
          className="grid h-20" 
          style={{ gridTemplateColumns: `100px repeat(${columnsCount}, minmax(0, 1fr))` }}
        >
          <div className="p-2 text-right border-r border-slate-200 bg-slate-50/50 pr-4 text-xs font-bold text-slate-400 flex justify-end items-start pt-3 h-full font-mono">
            {hour < 10 ? `0${hour}` : hour}:00
          </div>
          
          {Array.from({ length: columnsCount }).map((_, idx) => (
            <div key={idx} className="border-r border-slate-200 last:border-0 h-full"></div>
          ))}
        </div>
      ))}
    </div>
  );
}
