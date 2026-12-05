import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Pencil, Plus, Trash2 } from "lucide-react";
import { apiClient, API_ENDPOINTS, ApiResponse } from "@/integrations/api";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { Switch } from "@/components/ui/switch";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { ScrollArea } from "@/components/ui/scroll-area";
import { useToast } from "@/hooks/use-toast";
import { ImageUpload } from "./ImageUpload";
import type { PromotionItem } from "@/types/landing";

interface PromoFormState {
  title: string;
  subtitle: string;
  description: string;
  promo_code: string;
  discount_type: "percentage" | "fixed_amount";
  discount_value: number;
  starts_at: string;
  ends_at: string;
  terms_conditions: string;
  banner_image_url: string | null;
  is_active: boolean;
}

const EMPTY_FORM: PromoFormState = {
  title: "",
  subtitle: "",
  description: "",
  promo_code: "",
  discount_type: "percentage",
  discount_value: 20,
  starts_at: "",
  ends_at: "",
  terms_conditions: "",
  banner_image_url: null,
  is_active: true,
};

function toDateInputValue(iso?: string): string {
  if (!iso) return "";
  return iso.slice(0, 10);
}

function toJakartaIso(dateStr: string, endOfDay = false): string {
  if (!dateStr) return new Date().toISOString();
  return `${dateStr}T${endOfDay ? "23:59:59" : "00:00:00"}+07:00`;
}

export function PromotionsTab() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<PromotionItem | null>(null);
  const [form, setForm] = useState<PromoFormState>(EMPTY_FORM);

  const { data: promotions = [], isLoading } = useQuery({
    queryKey: ["admin-promotions"],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<PromotionItem[]>>(API_ENDPOINTS.PROMOTIONS.LIST);
      return res.data ?? [];
    },
  });

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ["admin-promotions"] });
    queryClient.invalidateQueries({ queryKey: ["public-landing-overview"] });
  };

  const savePromo = useMutation({
    mutationFn: async (state: PromoFormState) => {
      const payload = {
        title: state.title.trim(),
        subtitle: state.subtitle.trim() || null,
        description: state.description.trim() || null,
        promo_code: state.promo_code.trim().toUpperCase(),
        discount_type: state.discount_type,
        discount_value: Number(state.discount_value) || 0,
        starts_at: toJakartaIso(state.starts_at, false),
        ends_at: toJakartaIso(state.ends_at, true),
        terms_conditions: state.terms_conditions.trim() || null,
        banner_image_url: state.banner_image_url,
        is_active: state.is_active,
      };
      if (editing) {
        await apiClient.put(API_ENDPOINTS.PROMOTIONS.UPDATE(editing.id), payload);
      } else {
        await apiClient.post(API_ENDPOINTS.PROMOTIONS.CREATE, payload);
      }
    },
    onSuccess: () => {
      invalidate();
      setDialogOpen(false);
      setEditing(null);
      setForm(EMPTY_FORM);
      toast({ title: editing ? "Promo diperbarui!" : "Promo berhasil dibuat!" });
    },
    onError: (err: Error) => {
      toast({ variant: "destructive", title: "Error", description: err.message });
    },
  });

  const toggleActive = useMutation({
    mutationFn: async (promo: PromotionItem) => {
      await apiClient.put(API_ENDPOINTS.PROMOTIONS.UPDATE(promo.id), {
        ...promo,
        is_active: !promo.is_active,
      });
    },
    onSuccess: invalidate,
    onError: (err: Error) => {
      toast({ variant: "destructive", title: "Error", description: err.message });
    },
  });

  const deletePromo = useMutation({
    mutationFn: async (id: string) => {
      await apiClient.delete(API_ENDPOINTS.PROMOTIONS.DELETE(id));
    },
    onSuccess: () => {
      invalidate();
      toast({ title: "Promo dihapus!" });
    },
    onError: (err: Error) => {
      toast({ variant: "destructive", title: "Error", description: err.message });
    },
  });

  const openCreate = () => {
    setEditing(null);
    setForm(EMPTY_FORM);
    setDialogOpen(true);
  };

  const openEdit = (promo: PromotionItem) => {
    setEditing(promo);
    setForm({
      title: promo.title,
      subtitle: promo.subtitle ?? "",
      description: promo.description ?? "",
      promo_code: promo.promo_code,
      discount_type: promo.discount_type,
      discount_value: promo.discount_value,
      starts_at: toDateInputValue(promo.starts_at),
      ends_at: toDateInputValue(promo.ends_at),
      terms_conditions: promo.terms_conditions ?? "",
      banner_image_url: promo.banner_image_url ?? null,
      is_active: promo.is_active,
    });
    setDialogOpen(true);
  };

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <div>
          <CardTitle>Promotions &amp; Voucher Codes</CardTitle>
          <CardDescription>
            Kelola promo aktif yang tampil di landing page beserta kode voucher reservasi online
          </CardDescription>
        </div>
        <Button size="sm" onClick={openCreate}>
          <Plus className="h-4 w-4 mr-2" />
          Add Promotion
        </Button>
      </CardHeader>

      <CardContent>
        {isLoading ? (
          <div className="py-8 flex justify-center">
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          </div>
        ) : promotions.length > 0 ? (
          <div className="space-y-3">
            {promotions.map((promo) => (
              <div
                key={promo.id}
                className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-4 border rounded-lg"
              >
                <div className="space-y-1">
                  <div className="flex items-center gap-2 flex-wrap">
                    <h4 className="font-semibold">{promo.title}</h4>
                    <span className="font-mono text-xs px-2 py-0.5 rounded bg-muted font-bold">
                      {promo.promo_code}
                    </span>
                    <span className="text-xs text-muted-foreground">
                      {promo.discount_type === "percentage"
                        ? `${promo.discount_value}% OFF`
                        : `Rp ${promo.discount_value.toLocaleString("id-ID")} OFF`}
                    </span>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    {toDateInputValue(promo.starts_at)} s/d {toDateInputValue(promo.ends_at)}
                  </p>
                </div>

                <div className="flex items-center gap-2">
                  <Switch
                    checked={promo.is_active}
                    onCheckedChange={() => toggleActive.mutate(promo)}
                  />
                  <Button variant="ghost" size="icon" onClick={() => openEdit(promo)}>
                    <Pencil className="h-4 w-4" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon"
                    onClick={() => deletePromo.mutate(promo.id)}
                  >
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-muted-foreground text-center py-8">
            Belum ada promo terstruktur. Tambahkan promo baru agar countdown &amp; voucher aktif di
            landing page.
          </p>
        )}
      </CardContent>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent className="sm:max-w-[600px] max-h-[90vh]">
          <DialogHeader>
            <DialogTitle>{editing ? "Edit Promotion" : "Add New Promotion"}</DialogTitle>
            <DialogDescription>
              Atur detail promo, kode voucher, dan periode aktifnya.
            </DialogDescription>
          </DialogHeader>
          <ScrollArea className="max-h-[60vh]">
            <div className="grid gap-4 py-4 pr-4">
              <ImageUpload
                value={form.banner_image_url}
                onChange={(url) => setForm({ ...form, banner_image_url: url })}
                label="Promotion Banner Image (Opsional)"
                folder="promotions"
              />
              <div className="grid sm:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label>Promotion Title *</Label>
                  <Input
                    value={form.title}
                    onChange={(e) => setForm({ ...form, title: e.target.value })}
                    placeholder="Shasi Anniversary Glow"
                  />
                </div>
                <div className="space-y-2">
                  <Label>Kode Voucher *</Label>
                  <Input
                    value={form.promo_code}
                    onChange={(e) => setForm({ ...form, promo_code: e.target.value.toUpperCase() })}
                    placeholder="SHASI20"
                    className="font-mono uppercase"
                  />
                </div>
              </div>

              <div className="grid sm:grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label>Tipe Diskon</Label>
                  <Select
                    value={form.discount_type}
                    onValueChange={(val: "percentage" | "fixed_amount") =>
                      setForm({ ...form, discount_type: val })
                    }
                  >
                    <SelectTrigger>
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="percentage">Persentase (%)</SelectItem>
                      <SelectItem value="fixed_amount">Nominal (IDR)</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <Label>Nilai Diskon</Label>
                  <Input
                    type="number"
                    min={0}
                    value={form.discount_value}
                    onChange={(e) => setForm({ ...form, discount_value: Number(e.target.value) })}
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label>Subtitle</Label>
                <Input
                  value={form.subtitle}
                  onChange={(e) => setForm({ ...form, subtitle: e.target.value })}
                  placeholder="Berlaku untuk paket Facial & Laser"
                />
              </div>

              <div className="space-y-2">
                <Label>Description</Label>
                <Textarea
                  value={form.description}
                  onChange={(e) => setForm({ ...form, description: e.target.value })}
                  placeholder="Deskripsi penawaran promo..."
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="space-y-2">
                  <Label>Tanggal Mulai *</Label>
                  <Input
                    type="date"
                    value={form.starts_at}
                    onChange={(e) => setForm({ ...form, starts_at: e.target.value })}
                  />
                </div>
                <div className="space-y-2">
                  <Label>Tanggal Berakhir *</Label>
                  <Input
                    type="date"
                    value={form.ends_at}
                    onChange={(e) => setForm({ ...form, ends_at: e.target.value })}
                  />
                </div>
              </div>

              <div className="space-y-2">
                <Label>Syarat &amp; Ketentuan</Label>
                <Input
                  value={form.terms_conditions}
                  onChange={(e) => setForm({ ...form, terms_conditions: e.target.value })}
                  placeholder="Berlaku untuk kunjungan pertama"
                />
              </div>

              <div className="flex items-center justify-between">
                <Label>Aktif</Label>
                <Switch
                  checked={form.is_active}
                  onCheckedChange={(checked) => setForm({ ...form, is_active: checked })}
                />
              </div>
            </div>
          </ScrollArea>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              Cancel
            </Button>
            <Button
              onClick={() => savePromo.mutate(form)}
              disabled={
                savePromo.isPending ||
                !form.title.trim() ||
                !form.promo_code.trim() ||
                !form.starts_at ||
                !form.ends_at
              }
            >
              {savePromo.isPending && <Loader2 className="h-4 w-4 animate-spin mr-2" />}
              {editing ? "Update Promotion" : "Create Promotion"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </Card>
  );
}
