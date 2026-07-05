export default function Home() {
  return (
    <main class="flex min-h-screen flex-col items-center justify-center p-6 bg-slate-50">
      <div class="w-full max-w-md bg-white p-8 rounded-3xl border border-slate-200 shadow-sm text-center">
        <span class="text-5xl">⚡</span>
        <h1 class="text-2xl font-bold text-slate-900 mt-4">Фронтенд Next.js готов!</h1>
        <p class="text-sm text-slate-500 mt-2">
          Базовый каркас собран на App Router и Tailwind CSS.
        </p>
        
        <div class="mt-6 pt-6 border-t border-slate-100 flex flex-col gap-2">
          <button class="bg-indigo-600 hover:bg-indigo-700 text-white font-medium py-2.5 px-4 rounded-xl text-sm transition-colors cursor-pointer">
            Перейти к авторизации
          </button>
        </div>
      </div>
    </main>
  )
}
