import { Outlet, createRootRoute } from '@tanstack/react-router'

import { AuthProvider } from '@/context/auth-context'

export const Route = createRootRoute({
  component: RootLayout,
  errorComponent: ({ error }) => {
    return (
      <div className="flex flex-col items-center justify-center min-h-screen p-4 space-y-4">
        <h1 className="text-2xl font-bold text-red-600">Não foi possível abrir esta página</h1>
        <p className="text-gray-600">{error.message}</p>
        <button
          onClick={() => window.location.reload()}
          className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
        >
          Recarregar
        </button>
      </div>
    )
  },
})

function RootLayout() {
  return (
    <AuthProvider>
      <Outlet />
    </AuthProvider>
  )
}
