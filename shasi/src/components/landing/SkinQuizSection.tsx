import { useMemo, useState } from "react";
import { Clock, Loader2, MessageCircle, RotateCcw, Sparkles } from "lucide-react";
import { useCmsContact } from "@/hooks/useCmsData";
import {
  useEvaluateSkinQuiz,
  usePublicLandingOverview,
  useSkinQuizConfig,
} from "@/hooks/usePublicLanding";
import { buildWhatsAppUrl, resolveWhatsAppNumber } from "@/lib/whatsapp";
import { trackEvent } from "@/lib/analytics";
import type {
  BookingModalPrefill,
  QuizQuestion,
  SkinQuizEvaluationResult,
} from "@/types/landing";

interface SkinQuizSectionProps {
  onBookRecommendation: (prefill: BookingModalPrefill) => void;
}

const FALLBACK_QUESTIONS: QuizQuestion[] = [
  {
    id: "fallback-q1",
    step_order: 1,
    question_text: "Apa keluhan atau target utama kulit Anda saat ini?",
    subtitle: "Pilih fokus utama kulit",
    is_active: true,
    options: [
      {
        id: "fq1-o1",
        question_id: "fallback-q1",
        label: "Kulit Kusam & Warna Tidak Merata",
        description: "Ingin wajah tampak lebih cerah, segar, dan bercahaya (glowing).",
        tag_key: "CONCERN_DULL",
        sort_order: 1,
      },
      {
        id: "fq1-o2",
        question_id: "fallback-q1",
        label: "Bekas Jerawat, Flek Hitam & Pori Besar",
        description: "Membutuhkan peremajaan lapisan kulit lebih dalam.",
        tag_key: "CONCERN_PIGMENT",
        sort_order: 2,
      },
      {
        id: "fq1-o3",
        question_id: "fallback-q1",
        label: "Garis Halus & Kulit Mulai Kendur",
        description: "Ingin mengencangkan kontur wajah dan merangsang kolagen.",
        tag_key: "CONCERN_AGING",
        sort_order: 3,
      },
      {
        id: "fq1-o4",
        question_id: "fallback-q1",
        label: "Pembentukan Kontur Tubuh",
        description: "Mengencangkan area tubuh tertentu tanpa prosedur bedah.",
        tag_key: "CONCERN_BODY",
        sort_order: 4,
      },
    ],
  },
  {
    id: "fallback-q2",
    step_order: 2,
    question_text: "Bagaimana karakter jenis kulit Anda sehari-hari?",
    subtitle: "Identifikasi karakter kulit",
    is_active: true,
    options: [
      {
        id: "fq2-o1",
        question_id: "fallback-q2",
        label: "Normal / Kombinasi",
        description: "Berminyak di area T-zone, normal di pipi.",
        tag_key: "SKIN_NORMAL",
        sort_order: 1,
      },
      {
        id: "fq2-o2",
        question_id: "fallback-q2",
        label: "Kering & Sensitif",
        description: "Mudah kemerahan atau terasa tertarik setelah cuci muka.",
        tag_key: "SKIN_SENSITIVE",
        sort_order: 2,
      },
      {
        id: "fq2-o3",
        question_id: "fallback-q2",
        label: "Berminyak / Acne-Prone",
        description: "Produksi sebum berlebih dan mudah muncul komedo.",
        tag_key: "SKIN_OILY",
        sort_order: 3,
      },
    ],
  },
];

function buildFallbackResult(tags: string[]): SkinQuizEvaluationResult {
  const hasPigment = tags.includes("CONCERN_PIGMENT");
  const hasAging = tags.includes("CONCERN_AGING");
  const hasBody = tags.includes("CONCERN_BODY");

  if (hasPigment) {
    return {
      submission_id: "",
      matched_rule_id: "fallback",
      custom_headline: "Perawatan Laser Rejuvenation",
      custom_reason:
        "Teknologi laser presisi tinggi untuk membantu menyamarkan flek hitam, bekas jerawat, dan meratakan tekstur kulit.",
      recommended_service: {
        id: "",
        name: "Perawatan Laser Rejuvenation",
        duration_minutes: 45,
        is_featured: true,
        sort_order: 1,
      },
    };
  }
  if (hasAging) {
    return {
      submission_id: "",
      matched_rule_id: "fallback",
      custom_headline: "Solusi Anti-Penuaan & Collagen Lifting",
      custom_reason:
        "Terapi stimulasi kolagen mendalam untuk membantu mengencangkan kontur wajah dan menghaluskan garis halus.",
      recommended_service: {
        id: "",
        name: "Solusi Anti-Penuaan & Lifting",
        duration_minutes: 75,
        is_featured: true,
        sort_order: 2,
      },
    };
  }
  if (hasBody) {
    return {
      submission_id: "",
      matched_rule_id: "fallback",
      custom_headline: "Pembentukan Tubuh (Body Contouring)",
      custom_reason:
        "Perawatan kontur tubuh non-invasif yang membantu mengencangkan siluet tubuh secara aman dan nyaman.",
      recommended_service: {
        id: "",
        name: "Pembentukan Tubuh",
        duration_minutes: 60,
        is_featured: false,
        sort_order: 3,
      },
    };
  }
  return {
    submission_id: "",
    matched_rule_id: "fallback",
    custom_headline: "Perawatan Wajah (Signature Glow Facial)",
    custom_reason:
      "Kombinasi eksfoliasi lembut dan serum nutrisi untuk mengangkat sel kulit mati dan mengembalikan kilau alami wajah.",
    recommended_service: {
      id: "",
      name: "Perawatan Wajah (Signature Facial)",
      duration_minutes: 60,
      is_featured: true,
      sort_order: 1,
    },
  };
}

export function SkinQuizSection({ onBookRecommendation }: SkinQuizSectionProps) {
  const { data: apiQuestions } = useSkinQuizConfig();
  const { data: overview } = usePublicLandingOverview();
  const { data: contact } = useCmsContact();
  const evaluateMutation = useEvaluateSkinQuiz();

  const isDynamicMode = Boolean(apiQuestions && apiQuestions.length > 0);
  const questions = useMemo(
    () => (isDynamicMode ? apiQuestions! : FALLBACK_QUESTIONS),
    [isDynamicMode, apiQuestions]
  );

  const [sessionToken] = useState(() =>
    typeof crypto !== "undefined" && crypto.randomUUID
      ? crypto.randomUUID()
      : `quiz-${Date.now()}`
  );
  const [stepIndex, setStepIndex] = useState(0);
  const [selectedTags, setSelectedTags] = useState<string[]>([]);
  const [selectedLabels, setSelectedLabels] = useState<string[]>([]);
  const [result, setResult] = useState<SkinQuizEvaluationResult | null>(null);

  const currentQuestion = questions[stepIndex];
  const totalSteps = questions.length;
  const whatsappNumber = resolveWhatsAppNumber(contact?.whatsapp_number);

  const handleSelectOption = async (tagKey: string, label: string) => {
    const nextTags = [...selectedTags, tagKey];
    const nextLabels = [...selectedLabels, label];
    setSelectedTags(nextTags);
    setSelectedLabels(nextLabels);

    if (stepIndex + 1 < totalSteps) {
      setStepIndex((idx) => idx + 1);
      return;
    }

    if (isDynamicMode) {
      try {
        const res = await evaluateMutation.mutateAsync({
          session_token: sessionToken,
          selected_tags: nextTags,
        });
        trackEvent("skin_quiz_complete", {
          service_name: res.recommended_service?.name || res.custom_headline,
          has_promo: Boolean(res.promo_code),
        });
        setResult(res);
        return;
      } catch {
        // Fall back gracefully if no rules exist yet in backend
      }
    }

    const fallback = buildFallbackResult(nextTags);
    const firstService = overview?.services?.[0];
    if (firstService && !fallback.recommended_service?.id) {
      fallback.recommended_service = firstService;
    }
    trackEvent("skin_quiz_complete", {
      service_name: fallback.recommended_service?.name || fallback.custom_headline,
      fallback: true,
    });
    setResult(fallback);
  };

  const resetQuiz = () => {
    setStepIndex(0);
    setSelectedTags([]);
    setSelectedLabels([]);
    setResult(null);
  };

  const waResultUrl = result
    ? `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(
        `Halo Shasi Beauty Care, saya baru menyelesaikan Analisis Kulit Cepat:\n• Rekomendasi: ${
          result.recommended_service?.name || result.custom_headline
        }\n• Kondisi: ${selectedLabels.join(", ")}\nSaya ingin konsultasi lebih lanjut.`
      )}`
    : buildWhatsAppUrl(contact?.whatsapp_number);

  return (
    <section
      id="analisis-kulit"
      className="py-20 lg:py-28 bg-burgundy-mesh text-cream-100 relative overflow-hidden"
    >
      <div className="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 relative z-10">
        <div className="text-center max-w-2xl mx-auto mb-10">
          <span className="inline-flex items-center gap-1.5 px-3.5 py-1 rounded-full bg-gold-500/15 border border-gold-400/35 text-gold-300 text-xs uppercase tracking-widest font-semibold mb-3">
            ✦ Konsultasi Interaktif ✦
          </span>
          <h2 className="font-serif text-3xl sm:text-5xl font-semibold text-cream-50">
            Temukan Perawatan Ideal Anda
          </h2>
          <p className="text-cream-200/80 text-sm sm:text-base mt-2">
            Jawab beberapa pertanyaan singkat untuk mendapatkan rekomendasi tindakan estetika yang
            paling sesuai untuk kondisi kulit Anda.
          </p>
        </div>

        {/* Interactive Quiz Card */}
        <div className="bg-burgundy-950/80 backdrop-blur-xl border border-gold-400/35 rounded-3xl p-6 sm:p-10 shadow-2xl">
          {/* Progress Stepper */}
          <div className="flex items-center justify-between mb-8 pb-4 border-b border-gold-500/20">
            <div className="flex items-center gap-3">
              <span className="px-3 py-1 rounded-full bg-gold-500 text-burgundy-950 font-bold text-xs">
                {result
                  ? "Hasil Analisis"
                  : `Langkah ${stepIndex + 1} dari ${totalSteps + 1}`}
              </span>
              <span className="text-sm font-medium text-cream-200">
                {result
                  ? "Rekomendasi Personal Anda"
                  : currentQuestion?.subtitle || "Analisis Kondisi Kulit"}
              </span>
            </div>

            <button
              type="button"
              onClick={resetQuiz}
              className="inline-flex items-center gap-1.5 text-xs text-gold-400 hover:underline cursor-pointer"
            >
              <RotateCcw className="w-3.5 h-3.5" />
              Ulangi
            </button>
          </div>

          {evaluateMutation.isPending ? (
            <div className="py-12 flex flex-col items-center justify-center gap-3 text-gold-300">
              <Loader2 className="w-8 h-8 animate-spin" />
              <p className="text-sm">Menganalisis kebutuhan kulit Anda...</p>
            </div>
          ) : result ? (
            <div className="bg-gradient-to-br from-burgundy-800 to-burgundy-900 border border-gold-400/50 rounded-2xl p-6 sm:p-7 flex flex-col md:flex-row items-start md:items-center justify-between gap-6">
              <div className="space-y-2.5 max-w-xl">
                <span className="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-gold-500/20 text-gold-300 text-xs font-semibold">
                  <Sparkles className="w-3.5 h-3.5" />
                  Rekomendasi Dokter Estetika
                  {selectedLabels.length > 0 ? ` • ${selectedLabels[selectedLabels.length - 1]}` : ""}
                </span>

                <h3 className="font-serif text-2xl sm:text-4xl font-semibold text-cream-50">
                  {result.custom_headline || result.recommended_service?.name}
                </h3>

                <p className="text-sm text-cream-200/85 leading-relaxed">{result.custom_reason}</p>

                <div className="pt-2 flex flex-wrap items-center gap-4 text-xs">
                  {result.recommended_service?.duration_minutes && (
                    <span className="inline-flex items-center gap-1.5 text-gold-300 font-semibold">
                      <Clock className="w-3.5 h-3.5" />
                      Durasi: {result.recommended_service.duration_minutes} Menit
                    </span>
                  )}
                  {result.promo_code && (
                    <span className="px-2.5 py-1 rounded-lg bg-gold-500/20 border border-gold-400/40 text-gold-300 font-mono font-bold">
                      Voucher: {result.promo_code}
                    </span>
                  )}
                </div>
              </div>

              <div className="w-full md:w-auto flex flex-col gap-2.5 shrink-0">
                <button
                  type="button"
                  data-magnetic
                  onClick={() =>
                    onBookRecommendation({
                      serviceId: result.recommended_service?.id || undefined,
                      promoCode: result.promo_code || undefined,
                      quizSubmissionId: result.submission_id || undefined,
                      notes: `Hasil Analisis Kulit: ${selectedLabels.join(", ")}`,
                    })
                  }
                  className="px-6 py-3.5 rounded-xl bg-gradient-to-r from-gold-400 to-gold-500 hover:from-gold-300 hover:to-gold-400 text-burgundy-950 font-bold text-sm shadow-gold-glow cursor-pointer"
                >
                  Reservasi Paket Ini →
                </button>

                <a
                  href={waResultUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="px-5 py-2.5 rounded-xl border border-emerald-400/45 bg-emerald-950/40 hover:bg-emerald-900/60 text-emerald-100 text-xs font-semibold flex items-center justify-center gap-2"
                >
                  <MessageCircle className="w-4 h-4 text-emerald-300" />
                  Konsultasi via WhatsApp
                </a>
              </div>
            </div>
          ) : (
            currentQuestion && (
              <div className="space-y-4">
                <h3 className="font-serif text-2xl sm:text-3xl text-gold-300">
                  {currentQuestion.question_text}
                </h3>
                <div
                  className={`grid grid-cols-1 ${
                    currentQuestion.options.length === 3 ? "sm:grid-cols-3" : "sm:grid-cols-2"
                  } gap-3.5 pt-2`}
                >
                  {currentQuestion.options.map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      onClick={() => handleSelectOption(opt.tag_key, opt.label)}
                      className="text-left p-4 rounded-2xl bg-burgundy-900/70 hover:bg-burgundy-800 border border-gold-500/25 hover:border-gold-400 transition-all cursor-pointer group"
                    >
                      <p className="font-semibold text-cream-50 group-hover:text-gold-300">
                        {opt.label}
                      </p>
                      {opt.description && (
                        <p className="text-xs text-cream-200/70 mt-1">{opt.description}</p>
                      )}
                    </button>
                  ))}
                </div>
              </div>
            )
          )}
        </div>
      </div>
    </section>
  );
}
