export interface PublicLandingService {
  id: string;
  slug?: string | null;
  name: string;
  subtitle?: string | null;
  landing_category?: string | null;
  category_name?: string | null;
  description?: string | null;
  duration_minutes: number;
  icon_key?: string | null;
  is_featured: boolean;
  sort_order: number;
}

export interface PromotionItem {
  id: string;
  title: string;
  subtitle?: string | null;
  description?: string | null;
  banner_image_url?: string | null;
  terms_conditions?: string | null;
  promo_code: string;
  discount_type: "percentage" | "fixed_amount";
  discount_value: number;
  starts_at: string;
  ends_at: string;
  is_active: boolean;
  created_at?: string;
  updated_at?: string;
}

export interface PublicLandingOverview {
  services: PublicLandingService[];
  promotions: PromotionItem[];
  clinic_slots: string[];
}

export interface QuizOption {
  id: string;
  question_id: string;
  label: string;
  description?: string | null;
  icon_name?: string | null;
  tag_key: string;
  sort_order: number;
}

export interface QuizScenario {
  id: string;
  name: string;
  description?: string | null;
  is_active: boolean;
  question_count?: number;
  rule_count?: number;
  created_at?: string;
  updated_at?: string;
}

export interface QuizQuestion {
  id: string;
  scenario_id?: string | null;
  step_order: number;
  question_text: string;
  subtitle?: string | null;
  is_active: boolean;
  options: QuizOption[];
}

export interface QuizRecommendationRule {
  id: string;
  scenario_id?: string | null;
  name: string;
  priority: number;
  required_tags: string[];
  recommended_service_id: string;
  custom_headline: string;
  custom_reason: string;
  promo_code?: string | null;
  is_fallback: boolean;
  is_active: boolean;
  service?: PublicLandingService | null;
}

export interface SkinQuizEvaluationResult {
  submission_id: string;
  matched_rule_id: string;
  custom_headline: string;
  custom_reason: string;
  promo_code?: string | null;
  recommended_service?: PublicLandingService | null;
}

export interface QuizAnalytics {
  total_submissions: number;
  converted_bookings: number;
  conversion_rate_pct: number;
  top_tags: { tag_key: string; count: number }[];
  top_recommended_services: {
    service_id: string;
    service_name: string;
    count: number;
  }[];
}

export interface AvailableSlotItem {
  time: string;
  label: string;
  available: boolean;
}

export interface PublicBookingPayload {
  service_id: string;
  quiz_submission_id?: string | null;
  promo_code?: string | null;
  patient_name: string;
  patient_phone: string;
  preferred_date: string;
  preferred_time: string;
  notes?: string | null;
}

export interface PublicBookingTicket {
  id: string;
  booking_code: string;
  service_id: string;
  service_name: string;
  duration_minutes: number;
  preferred_date: string;
  preferred_time: string;
  scheduled_at: string;
  patient_name: string;
  patient_phone: string;
  promo_code?: string | null;
  notes?: string | null;
  status: string;
}

export interface BookingModalPrefill {
  serviceId?: string;
  promoCode?: string;
  notes?: string;
  quizSubmissionId?: string;
}
