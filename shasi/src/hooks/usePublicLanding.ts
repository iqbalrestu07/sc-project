import { useMutation, useQuery } from "@tanstack/react-query";
import { useParams } from "react-router-dom";
import { apiClient, API_ENDPOINTS } from "@/integrations/api";
import type {
  AvailableSlotItem,
  PublicBookingPayload,
  PublicBookingTicket,
  PublicLandingOverview,
  QuizQuestion,
  SkinQuizEvaluationResult,
} from "@/types/landing";

function usePublicOrgSlug() {
  return useParams<{ orgSlug?: string }>().orgSlug;
}

export function usePublicLandingOverview() {
  const orgSlug = usePublicOrgSlug();

  return useQuery({
    queryKey: ["public-landing-overview", orgSlug ?? "default"],
    queryFn: async (): Promise<PublicLandingOverview> => {
      const res = await apiClient.get<{ data: PublicLandingOverview }>(
        API_ENDPOINTS.PUBLIC.LANDING_OVERVIEW,
        orgSlug ? { org: orgSlug } : undefined
      );
      return (
        res.data ?? {
          services: [],
          promotions: [],
          clinic_slots: [
            "09:00",
            "10:00",
            "11:00",
            "12:00",
            "13:00",
            "14:00",
            "15:00",
            "16:00",
            "17:00",
            "18:00",
            "19:00",
            "20:00",
          ],
        }
      );
    },
    staleTime: 60 * 1000,
  });
}

export function useSkinQuizConfig() {
  const orgSlug = usePublicOrgSlug();

  return useQuery({
    queryKey: ["public-skin-quiz-config", orgSlug ?? "default"],
    queryFn: async (): Promise<QuizQuestion[]> => {
      const res = await apiClient.get<{ data: QuizQuestion[] }>(
        API_ENDPOINTS.PUBLIC.SKIN_QUIZ_CONFIG,
        orgSlug ? { org: orgSlug } : undefined
      );
      return res.data ?? [];
    },
    staleTime: 60 * 1000,
  });
}

export function useEvaluateSkinQuiz() {
  const orgSlug = usePublicOrgSlug();

  return useMutation({
    mutationFn: async (payload: {
      session_token?: string;
      selected_tags: string[];
    }): Promise<SkinQuizEvaluationResult> => {
      const url = orgSlug
        ? `${API_ENDPOINTS.PUBLIC.SKIN_QUIZ_EVALUATE}?org=${encodeURIComponent(orgSlug)}`
        : API_ENDPOINTS.PUBLIC.SKIN_QUIZ_EVALUATE;
      const res = await apiClient.post<{ data: SkinQuizEvaluationResult }>(url, payload);
      return res.data;
    },
  });
}

export function useAvailableSlots(date: string, serviceId?: string, enabled = true) {
  const orgSlug = usePublicOrgSlug();

  return useQuery({
    queryKey: ["public-available-slots", orgSlug ?? "default", date, serviceId ?? ""],
    enabled: enabled && Boolean(date),
    queryFn: async (): Promise<AvailableSlotItem[]> => {
      const params: Record<string, string> = { date };
      if (serviceId) params.service_id = serviceId;
      if (orgSlug) params.org = orgSlug;
      const res = await apiClient.get<{ data: AvailableSlotItem[] }>(
        API_ENDPOINTS.PUBLIC.AVAILABLE_SLOTS,
        params
      );
      return res.data ?? [];
    },
  });
}

export function useCreatePublicBooking() {
  const orgSlug = usePublicOrgSlug();

  return useMutation({
    mutationFn: async (payload: PublicBookingPayload): Promise<PublicBookingTicket> => {
      const url = orgSlug
        ? `${API_ENDPOINTS.PUBLIC.BOOKINGS}?org=${encodeURIComponent(orgSlug)}`
        : API_ENDPOINTS.PUBLIC.BOOKINGS;
      const res = await apiClient.post<{ data: PublicBookingTicket }>(url, payload);
      return res.data;
    },
  });
}
