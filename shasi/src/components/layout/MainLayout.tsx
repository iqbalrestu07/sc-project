import { ReactNode, useState } from "react";
import { Sidebar } from "./Sidebar";
import { cn } from "@/lib/utils";
import { ErrorBoundary } from "@/components/ui/error-boundary";
import { useClinicSettings } from "@/hooks/useClinicSettings";
import { useDynamicFavicon } from "@/hooks/useDynamicFavicon";

interface MainLayoutProps {
  children: ReactNode;
  onSignOut?: () => void;
}

export function MainLayout({ children, onSignOut }: MainLayoutProps) {
  const { settings } = useClinicSettings();
  useDynamicFavicon(settings?.favicon_url);

  const [collapsed, setCollapsed] = useState(() => {
    return typeof window !== "undefined" && localStorage.getItem("sidebar_collapsed") === "true";
  });

  const handleToggleCollapse = () => {
    setCollapsed((prev) => {
      const next = !prev;
      localStorage.setItem("sidebar_collapsed", String(next));
      return next;
    });
  };

  return (
    <div className="min-h-screen bg-background">
      <Sidebar
        onSignOut={onSignOut}
        collapsed={collapsed}
        onToggleCollapse={handleToggleCollapse}
      />
      <main className={cn(
        "transition-all duration-300",
        collapsed ? "lg:pl-[72px]" : "lg:pl-64"
      )}>
        <div className="min-h-screen">
          <ErrorBoundary>
            {children}
          </ErrorBoundary>
        </div>
      </main>
    </div>
  );
}
