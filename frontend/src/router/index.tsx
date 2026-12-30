import { lazy } from 'react'
import { Navigate, createBrowserRouter, useLocation } from 'react-router-dom'
import { AppLayout } from '@/components/layout/AppLayout'
import { LoginPage } from '@/pages/login/LoginPage'
import { NotFoundPage } from '@/pages/NotFoundPage'
import { isLoggedIn } from '@/api/auth'
import type { ReactNode } from 'react'

// Route-level code splitting: keep /login (and the layout shell) eager, and
// load each authenticated page on demand. This trims the initial JS bundle
// for every page except the one the user opens first.
const HomePage = lazy(() => import('@/pages/home/HomePage').then((m) => ({ default: m.HomePage })))
const UsersPage = lazy(() =>
  import('@/pages/users/UsersPage').then((m) => ({ default: m.UsersPage })),
)
const UserDetailPage = lazy(() =>
  import('@/pages/users/UserDetailPage').then((m) => ({ default: m.UserDetailPage })),
)
const RolesPage = lazy(() =>
  import('@/pages/roles/RolesPage').then((m) => ({ default: m.RolesPage })),
)
const DepartmentsPage = lazy(() =>
  import('@/pages/departments/DepartmentsPage').then((m) => ({ default: m.DepartmentsPage })),
)
const DepartmentDetailPage = lazy(() =>
  import('@/pages/departments/DepartmentDetailPage').then((m) => ({
    default: m.DepartmentDetailPage,
  })),
)
const OrdersPage = lazy(() =>
  import('@/pages/orders/OrdersPage').then((m) => ({ default: m.OrdersPage })),
)
const ItemsPage = lazy(() =>
  import('@/pages/items/ItemsPage').then((m) => ({ default: m.ItemsPage })),
)
const ItemDetailPage = lazy(() =>
  import('@/pages/items/ItemDetailPage').then((m) => ({ default: m.ItemDetailPage })),
)
const WarehousesPage = lazy(() =>
  import('@/pages/warehouses/WarehousesPage').then((m) => ({ default: m.WarehousesPage })),
)
const WarehouseDetailPage = lazy(() =>
  import('@/pages/warehouses/WarehouseDetailPage').then((m) => ({
    default: m.WarehouseDetailPage,
  })),
)
const CategoriesPage = lazy(() =>
  import('@/pages/categories/CategoriesPage').then((m) => ({ default: m.CategoriesPage })),
)
const CategoryDetailPage = lazy(() =>
  import('@/pages/categories/CategoryDetailPage').then((m) => ({
    default: m.CategoryDetailPage,
  })),
)
const ProfilePage = lazy(() =>
  import('@/pages/profile/ProfilePage').then((m) => ({ default: m.ProfilePage })),
)
const AboutPage = lazy(() =>
  import('@/pages/about/AboutPage').then((m) => ({ default: m.AboutPage })),
)

/** Route guard: redirects to /login (with a `from` param) when no session. */
function RequireAuth({ children }: { children: ReactNode }) {
  const location = useLocation()
  if (!isLoggedIn()) {
    const from = encodeURIComponent(location.pathname + location.search)
    return <Navigate to={`/login?from=${from}`} replace />
  }
  return <>{children}</>
}

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/',
    element: (
      <RequireAuth>
        <AppLayout />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <HomePage /> },
      { path: 'users', element: <UsersPage /> },
      { path: 'users/:id', element: <UserDetailPage /> },
      { path: 'roles', element: <RolesPage /> },
      { path: 'departments', element: <DepartmentsPage /> },
      { path: 'departments/:id', element: <DepartmentDetailPage /> },
      { path: 'orders', element: <OrdersPage /> },
      { path: 'items', element: <ItemsPage /> },
      { path: 'items/:id', element: <ItemDetailPage /> },
      { path: 'warehouses', element: <WarehousesPage /> },
      { path: 'warehouses/:id', element: <WarehouseDetailPage /> },
      { path: 'categories', element: <CategoriesPage /> },
      { path: 'categories/:id', element: <CategoryDetailPage /> },
      { path: 'profile', element: <ProfilePage /> },
      { path: 'about', element: <AboutPage /> },
      // The procurement flow lives on the unified /orders page; these legacy
      // nav entries alias there so existing links keep working.
      { path: 'purchasing', element: <OrdersPage /> },
      { path: 'inbound', element: <OrdersPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])
