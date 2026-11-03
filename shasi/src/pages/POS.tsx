import { useState } from "react";
import { useLocation } from "react-router-dom";
import { PageHeader } from "@/components/layout";
import { POSInterface } from "@/components/pos";
import { useTransactions } from "@/hooks/useTransactions";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { ShoppingCart, DollarSign, TrendingUp, ChevronDown, ChevronUp } from "lucide-react";

export default function POS() {
  const { todayTransactions, todayRevenue } = useTransactions();
  const location = useLocation();
  const initialState = location.state as any;
  const initialTransactionId = initialState?.transactionId ?? null;
  const initialPatientId = initialState?.patientId ?? null;
  const [showStats, setShowStats] = useState(false);

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      minimumFractionDigits: 0,
    }).format(price);
  };

  return (
    <div className="p-3 sm:p-4 lg:p-6 pt-14 lg:pt-6 animate-fade-in max-w-[1600px] mx-auto">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 mb-3">
        <div>
          <h1 className="text-xl sm:text-2xl font-bold text-foreground tracking-tight">
            Point of Sale
          </h1>
          <p className="text-xs sm:text-sm text-muted-foreground">
            Kasir & Transaksi Pembayaran
          </p>
        </div>

        <Button
          variant="outline"
          size="sm"
          onClick={() => setShowStats(!showStats)}
          className="self-start sm:self-auto text-xs gap-1.5 h-8 px-3"
        >
          <TrendingUp className="h-3.5 w-3.5 text-primary" />
          <span>{showStats ? "Tutup Ringkasan" : "Ringkasan Hari Ini"}</span>
          {showStats ? (
            <ChevronUp className="h-3.5 w-3.5 opacity-60" />
          ) : (
            <ChevronDown className="h-3.5 w-3.5 opacity-60" />
          )}
        </Button>
      </div>

      {/* Quick Stats (Collapsible to preserve vertical space on tablet cashier) */}
      {showStats && (
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mb-4 animate-in fade-in slide-in-from-top-2 duration-200">
          <Card className="shadow-clinic">
            <CardContent className="p-3">
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-primary/10">
                  <ShoppingCart className="h-4 w-4 text-primary" />
                </div>
                <div>
                  <p className="text-xs text-muted-foreground">Transaksi Hari Ini</p>
                  <p className="text-base font-semibold">{todayTransactions.length}</p>
                </div>
              </div>
            </CardContent>
          </Card>
          <Card className="shadow-clinic">
            <CardContent className="p-3">
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-primary/10">
                  <DollarSign className="h-4 w-4 text-primary" />
                </div>
                <div>
                  <p className="text-xs text-muted-foreground">Pendapatan Hari Ini</p>
                  <p className="text-base font-semibold">{formatPrice(todayRevenue)}</p>
                </div>
              </div>
            </CardContent>
          </Card>
          <Card className="shadow-clinic">
            <CardContent className="p-3">
              <div className="flex items-center gap-3">
                <div className="p-2 rounded-lg bg-primary/10">
                  <TrendingUp className="h-4 w-4 text-primary" />
                </div>
                <div>
                  <p className="text-xs text-muted-foreground">Rata-rata Transaksi</p>
                  <p className="text-base font-semibold">
                    {todayTransactions.length > 0
                      ? formatPrice(todayRevenue / todayTransactions.length)
                      : formatPrice(0)}
                  </p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      <POSInterface
        initialTransactionId={initialTransactionId}
        initialPatientId={initialPatientId}
      />
    </div>
  );
}
