import { Suspense, lazy } from "react";
import { Toaster } from "@/components/ui/toaster";
import { Toaster as Sonner } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { BrowserRouter, Routes, Route, Navigate, useLocation } from "react-router-dom";
import { AuthProvider, useAuth } from "@/contexts/AuthContext";
import { ProtectedRoute } from "@/components/auth/ProtectedRoute";
import { MainLayout } from "@/components/layout";
import { ErrorBoundary } from "@/components/ui/error-boundary";
import { isDashboardDomain, isPublicDomain, getDashboardUrl } from "@/lib/domain";
import { getDefaultRoute } from "@/lib/routes";

// Lazy-loaded pages for route-level code splitting
const LandingPage = lazy(() => import("./pages/LandingPage"));
const Auth = lazy(() => import("./pages/Auth"));
const Onboarding = lazy(() => import("./pages/Onboarding"));
const Dashboard = lazy(() => import("./pages/Dashboard"));
const Patients = lazy(() => import("./pages/Patients"));
const PatientDetail = lazy(() => import("./pages/PatientDetail"));
const Appointments = lazy(() => import("./pages/Appointments"));
const Queue = lazy(() => import("./pages/Queue"));
const Services = lazy(() => import("./pages/Services"));
const Products = lazy(() => import("./pages/Products"));
const POS = lazy(() => import("./pages/POS"));
const Commissions = lazy(() => import("./pages/Commissions"));
const Transactions = lazy(() => import("./pages/Transactions"));
const Messaging = lazy(() => import("./pages/Messaging/index"));
const Staff = lazy(() => import("./pages/Staff"));
const Members = lazy(() => import("./pages/Members"));
const SettingsPage = lazy(() => import("./pages/Settings"));
const CmsManagement = lazy(() => import("./pages/CmsManagement"));
const Categories = lazy(() => import("./pages/Categories"));
const RBACManagement = lazy(() => import("./pages/RBACManagement"));
const StockOpname = lazy(() => import("./pages/StockOpname"));
const ConsumableItems = lazy(() => import("./pages/ConsumableItems/index"));
const ImportExcel = lazy(() => import("./pages/ImportExcel"));
const Reports = lazy(() => import("./pages/Reports"));
const NotFound = lazy(() => import("./pages/NotFound"));

const PageLoader = () => (
  <div className="min-h-screen flex items-center justify-center bg-background">
    <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
  </div>
);

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 2 * 60 * 1000,
      gcTime: 10 * 60 * 1000,
      retry: (failureCount, error) => {
        const status =
          (error as any)?.statusCode || (error as any)?.response?.status;
        if (status && status >= 400 && status < 500) return false;
        return failureCount < 3;
      },
      refetchOnWindowFocus: false,
    },
  },
});

function RootRoute() {
  const { user, role, isLoading } = useAuth();

  if (isDashboardDomain()) {
    if (isLoading) {
      return (
        <div className="min-h-screen flex items-center justify-center bg-background">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
        </div>
      );
    }
    if (user) {
      return <Navigate to={getDefaultRoute(role)} replace />;
    }
    return <Navigate to="/admin/login" replace />;
  }

  return <LandingPage />;
}

function AdminLoginRoute() {
  const { user, role, isLoading } = useAuth();
  const location = useLocation();

  // If visited from the public marketing domain in production, redirect to dashboard domain
  if (isPublicDomain()) {
    window.location.replace(getDashboardUrl(location.pathname + location.search));
    return null;
  }

  if (isLoading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
      </div>
    );
  }

  // If already authenticated on the dashboard domain, redirect to default app route
  if (user) {
    return <Navigate to={getDefaultRoute(role)} replace />;
  }

  return <Auth />;
}

function PublicOrgRoute() {
  // On the dashboard subdomain, do not render marketing landing page
  if (isDashboardDomain()) {
    return <NotFound />;
  }
  return <LandingPage />;
}

function AppRoutes() {
  const { signOut } = useAuth();

  return (
    <Suspense fallback={<PageLoader />}>
      <Routes>
      {/* Public / Dashboard Root */}
      <Route path="/" element={<RootRoute />} />
      <Route path="/admin/login" element={<AdminLoginRoute />} />
      <Route path="/auth" element={<Navigate to="/admin/login" replace />} />
      <Route path="/login" element={<Navigate to="/admin/login" replace />} />

      {/* Onboarding — requires auth but no org */}
      <Route path="/onboarding" element={
        <ProtectedRoute>
          <Onboarding />
        </ProtectedRoute>
      } />

      {/* Protected routes with sidebar layout */}
      <Route path="/dashboard" element={
        <ProtectedRoute requirePermission="reports:read">
          <MainLayout onSignOut={signOut}><Dashboard /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/patients" element={
        <ProtectedRoute requirePermission="patients:read">
          <MainLayout onSignOut={signOut}><Patients /></MainLayout>
        </ProtectedRoute>
      } />
      <Route path="/patients/:id" element={
        <ProtectedRoute requirePermission="patients:read">
          <MainLayout onSignOut={signOut}><PatientDetail /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/appointments" element={
        <ProtectedRoute requirePermission="appointments:read">
          <MainLayout onSignOut={signOut}><Appointments /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/queue" element={
        <ProtectedRoute requirePermission="appointments:read">
          <MainLayout onSignOut={signOut}><Queue /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/services" element={
        <ProtectedRoute requirePermission="services:read">
          <MainLayout onSignOut={signOut}><Services /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/products" element={
        <ProtectedRoute requirePermission="products:read">
          <MainLayout onSignOut={signOut}><Products /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/categories" element={
        <ProtectedRoute requirePermission="categories:read">
          <MainLayout onSignOut={signOut}><Categories /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/stock-opname" element={
        <ProtectedRoute requirePermission="products:write">
          <MainLayout onSignOut={signOut}><StockOpname /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/consumable-items" element={
        <ProtectedRoute requirePermission="consumables:read">
          <MainLayout onSignOut={signOut}><ConsumableItems /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/pos" element={
        <ProtectedRoute requirePermission="transactions:write">
          <MainLayout onSignOut={signOut}><POS /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/transactions" element={
        <ProtectedRoute requirePermission="transactions:read">
          <MainLayout onSignOut={signOut}><Transactions /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/commissions" element={
        <ProtectedRoute requirePermission="commissions:read">
          <MainLayout onSignOut={signOut}><Commissions /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/staff" element={
        <ProtectedRoute requirePermission="staff:read">
          <MainLayout onSignOut={signOut}><Staff /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/members" element={
        <ProtectedRoute requirePermission="organization:write">
          <MainLayout onSignOut={signOut}><Members /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/messaging" element={
        <ProtectedRoute>
          <MainLayout onSignOut={signOut}><Messaging /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/rbac" element={
        <ProtectedRoute requirePermission="rbac:read">
          <MainLayout onSignOut={signOut}><RBACManagement /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/cms" element={
        <ProtectedRoute requirePermission="cms:read">
          <MainLayout onSignOut={signOut}><CmsManagement /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/settings" element={
        <ProtectedRoute requirePermission="settings:read">
          <MainLayout onSignOut={signOut}><SettingsPage /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/import-excel" element={
        <ProtectedRoute requirePermission="products:write">
          <MainLayout onSignOut={signOut}><ImportExcel /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/reports" element={
        <ProtectedRoute requirePermission="reports:read">
          <MainLayout onSignOut={signOut}><Reports /></MainLayout>
        </ProtectedRoute>
      } />

      <Route path="/:orgSlug" element={<PublicOrgRoute />} />

      {/* Catch-all */}
      <Route path="*" element={<NotFound />} />
    </Routes>
    </Suspense>
  );
}

const App = () => (
  <QueryClientProvider client={queryClient}>
    <TooltipProvider>
      <Toaster />
      <Sonner />
      <BrowserRouter>
        <AuthProvider>
          <ErrorBoundary>
            <AppRoutes />
          </ErrorBoundary>
        </AuthProvider>
      </BrowserRouter>
    </TooltipProvider>
  </QueryClientProvider>
);

export default App;
