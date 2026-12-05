import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import * as z from "zod";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  FormDescription,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { Switch } from "@/components/ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Service, ServiceFormData } from "@/types/service";
import { useCreateService, useUpdateService, useServiceCategories } from "@/hooks/useServices";
import { useEffect, useState } from "react";
import { Separator } from "@/components/ui/separator";
import { ServiceConsumableGroupsEditor } from "./ServiceConsumableGroupsEditor";

const commissionTypeEnum = z.enum(["fixed", "percentage"]);

const serviceSchema = z.object({
  name: z.string().min(1, "Name is required").max(100, "Name is too long"),
  category_id: z.string().optional(),
  description: z.string().max(500, "Description is too long").optional(),
  duration_minutes: z.coerce.number().min(5, "Duration must be at least 5 minutes").max(480, "Duration must be at most 480 minutes"),
  base_price: z.coerce.number().min(0.01, "Base price is required and must be greater than 0"),
  // Handling commission (PIC / mengerjakan tindakan)
  doctor_commission_type: commissionTypeEnum,
  doctor_commission_value: z.coerce.number().min(0, "Commission value cannot be negative"),
  therapist_commission_type: commissionTypeEnum,
  therapist_commission_value: z.coerce.number().min(0, "Commission value cannot be negative"),
  // Offering commission (menawarkan dan pasien setuju — opsional)
  doctor_offering_commission_type: commissionTypeEnum.optional().nullable(),
  doctor_offering_commission_value: z.coerce.number().min(0).optional().nullable(),
  therapist_offering_commission_type: commissionTypeEnum.optional().nullable(),
  therapist_offering_commission_value: z.coerce.number().min(0).optional().nullable(),
  // Offering price: harga situasional saat pasien menerima penawaran offering (opsional)
  offering_price: z.coerce.number().min(0).optional().nullable(),
  requires_doctor: z.boolean().optional(),
  show_on_landing: z.boolean().optional(),
  is_featured: z.boolean().optional(),
  landing_category: z.string().optional().nullable(),
  subtitle: z.string().max(255).optional().nullable(),
  slug: z.string().max(120).optional().nullable(),
  sort_order: z.coerce.number().int().min(0).optional(),
});

interface ServiceFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  service?: Service | null;
}

export function ServiceFormDialog({ open, onOpenChange, service }: ServiceFormDialogProps) {
  const createService = useCreateService();
  const updateService = useUpdateService();
  const { data: categories = [] } = useServiceCategories();
  const isEditing = !!service;

  // After a new service is created we keep the dialog open to let the admin
  // configure consumable groups. newServiceId holds the freshly-created service id.
  const [newServiceId, setNewServiceId] = useState<string | null>(null);

  const form = useForm<ServiceFormData>({
    resolver: zodResolver(serviceSchema),
    defaultValues: {
      name: "",
      category_id: "",
      description: "",
      duration_minutes: 30,
      base_price: 0,
      doctor_commission_type: "percentage",
      doctor_commission_value: 0,
      therapist_commission_type: "percentage",
      therapist_commission_value: 0,
      doctor_offering_commission_type: null,
      doctor_offering_commission_value: null,
      therapist_offering_commission_type: null,
      therapist_offering_commission_value: null,
      offering_price: null,
      requires_doctor: false,
      show_on_landing: false,
      is_featured: false,
      landing_category: "wajah_kulit",
      subtitle: "",
      slug: "",
      sort_order: 0,
    },
  });

  // Reset newServiceId whenever the dialog closes
  useEffect(() => {
    if (!open) setNewServiceId(null);
  }, [open]);

  // Trigger only when the dialog opens to avoid infinite loops from
  // form.reset() triggering re-renders that invalidate the deps.
  useEffect(() => {
    if (!open) return;

    if (service) {
      form.reset({
        name: service.name,
        category_id: service.category_id || "",
        description: service.description || "",
        duration_minutes: service.duration_minutes,
        base_price: service.base_price,
        doctor_commission_type: service.doctor_commission_type,
        doctor_commission_value: service.doctor_commission_value,
        therapist_commission_type: service.therapist_commission_type,
        therapist_commission_value: service.therapist_commission_value,
        doctor_offering_commission_type: service.doctor_offering_commission_type ?? null,
        doctor_offering_commission_value: service.doctor_offering_commission_value ?? null,
        therapist_offering_commission_type: service.therapist_offering_commission_type ?? null,
        therapist_offering_commission_value: service.therapist_offering_commission_value ?? null,
        offering_price: service.offering_price ?? null,
        requires_doctor: service.requires_doctor,
        show_on_landing: service.show_on_landing ?? false,
        is_featured: service.is_featured ?? false,
        landing_category: service.landing_category ?? "wajah_kulit",
        subtitle: service.subtitle ?? "",
        slug: service.slug ?? "",
        sort_order: service.sort_order ?? 0,
      });
    } else {
      form.reset({
        name: "",
        category_id: "",
        description: "",
        duration_minutes: 30,
        base_price: 0,
        doctor_commission_type: "percentage",
        doctor_commission_value: 0,
        therapist_commission_type: "percentage",
        therapist_commission_value: 0,
        doctor_offering_commission_type: null,
        doctor_offering_commission_value: null,
        therapist_offering_commission_type: null,
        therapist_offering_commission_value: null,
        offering_price: null,
        requires_doctor: false,
        show_on_landing: false,
        is_featured: false,
        landing_category: "wajah_kulit",
        subtitle: "",
        slug: "",
        sort_order: 0,
      });
    }
  }, [open]); // eslint-disable-line react-hooks/exhaustive-deps

  const onSubmit = async (data: ServiceFormData) => {
    try {
      if (isEditing && service) {
        await updateService.mutateAsync({ id: service.id, data });
        onOpenChange(false);
        form.reset();
      } else {
        const created = await createService.mutateAsync(data);
        // Keep dialog open so admin can add consumable groups right away
        setNewServiceId(created?.id ?? null);
        form.reset();
      }
    } catch (error) {
      // Error handled in mutation
    }
  };

  const isPending = createService.isPending || updateService.isPending;

  const formatCurrency = (value: number) => {
    return new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      minimumFractionDigits: 0,
    }).format(value);
  };

  const doctorCommissionType = form.watch("doctor_commission_type");
  const therapistCommissionType = form.watch("therapist_commission_type");
  const doctorOfferingType = form.watch("doctor_offering_commission_type");
  const therapistOfferingType = form.watch("therapist_offering_commission_type");

  // The service id to pass to the consumable editor:
  // - editing: use existing service.id
  // - just created: use newServiceId
  const consumableServiceId = service?.id ?? newServiceId;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-2xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? "Edit Service" : newServiceId ? "Service Berhasil Dibuat" : "Add New Service"}
          </DialogTitle>
        </DialogHeader>

        {/* After create: show success message + consumable editor, hide the form */}
        {newServiceId && !isEditing && (
          <div className="text-sm text-muted-foreground bg-muted/30 rounded-lg px-4 py-3 mb-2">
            Service berhasil disimpan. Sekarang kamu bisa menambahkan kebutuhan produk habis pakai
            di bawah, atau klik <strong>Selesai</strong> untuk menutup.
          </div>
        )}

        <Form {...form}>
          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="space-y-6"
            style={{ display: newServiceId && !isEditing ? "none" : undefined }}
          >
            {/* Basic Info */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>Service Name *</FormLabel>
                    <FormControl>
                      <Input placeholder="e.g. Facial Hydrating Treatment" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="category_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Category</FormLabel>
                    <Select onValueChange={field.onChange} value={field.value}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="Select category" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {categories.map((cat) => (
                          <SelectItem key={cat.id} value={cat.id}>
                            {cat.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="duration_minutes"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Duration (minutes)</FormLabel>
                    <FormControl>
                      <Input type="number" min={5} max={480} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="base_price"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>Base Price (IDR) *</FormLabel>
                    <FormControl>
                      <Input type="number" min={0} placeholder="0" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="offering_price"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>Harga Offering (IDR)</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        min={0}
                        placeholder="Kosongkan jika sama dengan base price"
                        value={field.value ?? ""}
                        onChange={(e) => field.onChange(e.target.value === "" ? null : Number(e.target.value))}
                      />
                    </FormControl>
                    <p className="text-xs text-muted-foreground">
                      Harga situasional saat pasien ditawari oleh terapis dan menerima.
                      Jika kosong, harga offering = base price.
                    </p>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="description"
                render={({ field }) => (
                  <FormItem className="md:col-span-2">
                    <FormLabel>Description</FormLabel>
                    <FormControl>
                      <Textarea placeholder="Describe this service..." rows={2} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Therapist Commission — Handling */}
            <div className="space-y-4 border-t pt-4">
              <div>
                <h3 className="text-sm font-semibold">Komisi Terapis</h3>
                <p className="text-xs text-muted-foreground">Handling: diberikan saat terapis mengerjakan tindakan (selalu)</p>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="therapist_commission_type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Tipe Handling</FormLabel>
                      <Select onValueChange={field.onChange} value={field.value}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Select type" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="percentage">Persentase (%)</SelectItem>
                          <SelectItem value="fixed">Nominal (IDR)</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="therapist_commission_value"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nilai Handling {therapistCommissionType === "percentage" ? "(%)" : "(IDR)"}
                      </FormLabel>
                      <FormControl>
                        <Input type="number" min={0} placeholder="0" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
              {/* Therapist Offering Commission */}
              <p className="text-xs text-muted-foreground mt-2">Offering: diberikan saat terapis menawarkan tindakan dan pasien setuju (opsional)</p>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="therapist_offering_commission_type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Tipe Offering</FormLabel>
                      <Select
                        onValueChange={(v) => field.onChange(v === "none" ? null : v)}
                        value={field.value ?? "none"}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Tidak ada" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="none">Tidak ada</SelectItem>
                          <SelectItem value="percentage">Persentase (%)</SelectItem>
                          <SelectItem value="fixed">Nominal (IDR)</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="therapist_offering_commission_value"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nilai Offering {therapistOfferingType === "percentage" ? "(%)" : "(IDR)"}
                      </FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          min={0}
                          placeholder="0"
                          disabled={!therapistOfferingType}
                          value={field.value ?? ""}
                          onChange={(e) => field.onChange(e.target.value === "" ? null : Number(e.target.value))}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </div>

            {/* Doctor Commission — Handling */}
            <div className="space-y-4 border-t pt-4">
              <div>
                <h3 className="text-sm font-semibold">Komisi Dokter</h3>
                <p className="text-xs text-muted-foreground">Handling: diberikan saat dokter mengerjakan tindakan (selalu)</p>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="doctor_commission_type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Tipe Handling</FormLabel>
                      <Select onValueChange={field.onChange} value={field.value}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Select type" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="percentage">Persentase (%)</SelectItem>
                          <SelectItem value="fixed">Nominal (IDR)</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="doctor_commission_value"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nilai Handling {doctorCommissionType === "percentage" ? "(%)" : "(IDR)"}
                      </FormLabel>
                      <FormControl>
                        <Input type="number" min={0} placeholder="0" {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
              {/* Doctor Offering Commission */}
              <p className="text-xs text-muted-foreground mt-2">Offering: diberikan saat dokter menawarkan tindakan dan pasien setuju (opsional)</p>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="doctor_offering_commission_type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Tipe Offering</FormLabel>
                      <Select
                        onValueChange={(v) => field.onChange(v === "none" ? null : v)}
                        value={field.value ?? "none"}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Tidak ada" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="none">Tidak ada</SelectItem>
                          <SelectItem value="percentage">Persentase (%)</SelectItem>
                          <SelectItem value="fixed">Nominal (IDR)</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="doctor_offering_commission_value"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>
                        Nilai Offering {doctorOfferingType === "percentage" ? "(%)" : "(IDR)"}
                      </FormLabel>
                      <FormControl>
                        <Input
                          type="number"
                          min={0}
                          placeholder="0"
                          disabled={!doctorOfferingType}
                          value={field.value ?? ""}
                          onChange={(e) => field.onChange(e.target.value === "" ? null : Number(e.target.value))}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </div>

            {/* Settings */}
            <div className="border-t pt-4 space-y-4">
              <FormField
                control={form.control}
                name="requires_doctor"
                render={({ field }) => (
                  <FormItem className="flex flex-row items-center justify-between rounded-lg border p-4">
                    <div className="space-y-0.5">
                      <FormLabel className="text-base">Requires Doctor</FormLabel>
                      <FormDescription>
                        Enable if this service must be performed by a doctor
                      </FormDescription>
                    </div>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                      />
                    </FormControl>
                  </FormItem>
                )}
              />

              {/* Landing Page Display Settings */}
              <div className="rounded-lg border p-4 space-y-4 bg-muted/20">
                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm font-semibold">Landing Page Catalog</p>
                    <p className="text-xs text-muted-foreground">
                      Tampilkan layanan ini di landing page publik &amp; form reservasi online (tanpa harga).
                    </p>
                  </div>
                  <FormField
                    control={form.control}
                    name="show_on_landing"
                    render={({ field }) => (
                      <FormItem>
                        <FormControl>
                          <Switch
                            checked={Boolean(field.value)}
                            onCheckedChange={field.onChange}
                          />
                        </FormControl>
                      </FormItem>
                    )}
                  />
                </div>

                {form.watch("show_on_landing") && (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t">
                    <FormField
                      control={form.control}
                      name="landing_category"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Kategori Landing</FormLabel>
                          <Select
                            onValueChange={field.onChange}
                            value={field.value || "wajah_kulit"}
                          >
                            <FormControl>
                              <SelectTrigger>
                                <SelectValue placeholder="Pilih kategori" />
                              </SelectTrigger>
                            </FormControl>
                            <SelectContent>
                              <SelectItem value="wajah_kulit">Perawatan Wajah</SelectItem>
                              <SelectItem value="laser_anti_aging">Laser &amp; Anti-Aging</SelectItem>
                              <SelectItem value="pembentukan_tubuh">Tubuh &amp; Wellness</SelectItem>
                              <SelectItem value="perawatan_kaki">Perawatan Kaki</SelectItem>
                            </SelectContent>
                          </Select>
                          <FormMessage />
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="sort_order"
                      render={({ field }) => (
                        <FormItem>
                          <FormLabel>Urutan Tampil</FormLabel>
                          <FormControl>
                            <Input type="number" min={0} {...field} value={field.value ?? 0} />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />

                    <FormField
                      control={form.control}
                      name="subtitle"
                      render={({ field }) => (
                        <FormItem className="sm:col-span-2">
                          <FormLabel>Subtitle Landing</FormLabel>
                          <FormControl>
                            <Input
                              placeholder="e.g. Signature Deep Cleansing & Glow"
                              {...field}
                              value={field.value ?? ""}
                            />
                          </FormControl>
                          <FormMessage />
                        </FormItem>
                      )}
                    />
                  </div>
                )}
              </div>
            </div>

            <div className="flex justify-end gap-3 pt-4">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={isPending}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={isPending}>
                {isPending ? "Saving..." : isEditing ? "Update Service" : "Add Service"}
              </Button>
            </div>
          </form>
        </Form>

        {/* Consumable Groups Editor — visible when editing OR right after creating a new service */}
        {consumableServiceId && (
          <>
            <Separator className="my-2" />
            <ServiceConsumableGroupsEditor serviceId={consumableServiceId} />
            {/* "Selesai" button shown only in post-create state */}
            {newServiceId && !isEditing && (
              <div className="flex justify-end pt-2">
                <Button onClick={() => onOpenChange(false)}>Selesai</Button>
              </div>
            )}
          </>
        )}
      </DialogContent>
    </Dialog>
  );
}
