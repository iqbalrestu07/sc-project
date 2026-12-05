// Re-export product types to avoid duplication
export type { Product, ProductCategory, ProductFormData } from "./product";

export type CommissionType = 'fixed' | 'percentage';

export interface ServiceCategory {
  id: string;
  name: string;
  description: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface Service {
  id: string;
  name: string;
  category_id: string | null;
  description: string | null;
  duration_minutes: number;
  base_price: number;
  // Handling commission: earned when staff is PIC / mengerjakan tindakan (always)
  doctor_commission_type: CommissionType;
  doctor_commission_value: number;
  therapist_commission_type: CommissionType;
  therapist_commission_value: number;
  // Offering commission: earned only when staff offers the service and patient agrees
  doctor_offering_commission_type?: CommissionType | null;
  doctor_offering_commission_value?: number | null;
  therapist_offering_commission_type?: CommissionType | null;
  therapist_offering_commission_value?: number | null;
  // Offering price: harga situasional saat pasien menerima penawaran offering.
  // Jika null, harga offering = base_price.
  offering_price?: number | null;
  is_active: boolean;
  requires_doctor: boolean;
  slug?: string | null;
  subtitle?: string | null;
  landing_category?: string | null;
  icon_key?: string | null;
  is_featured?: boolean;
  show_on_landing?: boolean;
  sort_order?: number;
  created_at: string;
  updated_at: string;
  // Joined data
  category?: ServiceCategory;
}

export interface ServiceFormData {
  name: string;
  category_id?: string;
  description?: string;
  duration_minutes?: number;
  base_price: number;
  // Handling commission
  doctor_commission_type?: CommissionType;
  doctor_commission_value?: number;
  therapist_commission_type?: CommissionType;
  therapist_commission_value?: number;
  // Offering commission
  doctor_offering_commission_type?: CommissionType | null;
  doctor_offering_commission_value?: number | null;
  therapist_offering_commission_type?: CommissionType | null;
  therapist_offering_commission_value?: number | null;
  // Offering price
  offering_price?: number | null;
  requires_doctor?: boolean;
  slug?: string | null;
  subtitle?: string | null;
  landing_category?: string | null;
  icon_key?: string | null;
  is_featured?: boolean;
  show_on_landing?: boolean;
  sort_order?: number;
}

export interface ServiceConsumable {
  id: string;
  service_id: string;
  product_id: string;
  quantity_used: number;
  created_at: string;
}

export interface StockMovement {
  id: string;
  product_id: string;
  movement_type: 'in' | 'out' | 'adjustment';
  quantity: number;
  reason: string | null;
  reference_id: string | null;
  reference_type: string | null;
  notes: string | null;
  created_by: string | null;
  created_at: string;
}
