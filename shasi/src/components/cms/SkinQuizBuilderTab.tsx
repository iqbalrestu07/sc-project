import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  BarChart3,
  ChevronsUpDown,
  GitBranch,
  Layers,
  LayoutList,
  Loader2,
  Plus,
  Sparkles,
  Trash2,
  X,
} from "lucide-react";
import { apiClient, API_ENDPOINTS, ApiResponse } from "@/integrations/api";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Textarea } from "@/components/ui/textarea";
import { Switch } from "@/components/ui/switch";
import {
  Dialog,
  DialogContent,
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
import { useToast } from "@/hooks/use-toast";
import { useServices } from "@/hooks/useServices";
import { SkinQuizTreeView } from "./SkinQuizTreeView";
import type {
  QuizAnalytics,
  QuizQuestion,
  QuizRecommendationRule,
  QuizScenario,
} from "@/types/landing";

export function SkinQuizBuilderTab() {
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const { data: servicesData } = useServices("", 1, 100);
  const services = servicesData?.data ?? [];

  const [viewMode, setViewMode] = useState<"list" | "tree">("list");
  const [tagPickerOpen, setTagPickerOpen] = useState(false);
  const [tagSearch, setTagSearch] = useState("");
  const [scenarioDialogOpen, setScenarioDialogOpen] = useState(false);
  const [generateDialogOpen, setGenerateDialogOpen] = useState(false);
  const [selectedScenarioId, setSelectedScenarioId] = useState("");
  const [questionDialogOpen, setQuestionDialogOpen] = useState(false);
  const [optionDialogOpen, setOptionDialogOpen] = useState(false);
  const [ruleDialogOpen, setRuleDialogOpen] = useState(false);
  const [selectedQuestionId, setSelectedQuestionId] = useState("");

  const [scenarioForm, setScenarioForm] = useState({
    name: "",
    description: "",
    is_active: false,
  });

  const [generateForm, setGenerateForm] = useState({
    mode: "multi" as "multi" | "single",
    name: "Scenario Layanan Klinik",
    description: "Dibuat otomatis berdasarkan analisa layanan aktif klinik.",
    is_active: true,
  });

  const [qForm, setQForm] = useState({
    step_order: 1,
    question_text: "",
    subtitle: "",
    is_active: true,
  });

  const [optForm, setOptForm] = useState({
    label: "",
    description: "",
    tag_key: "",
    sort_order: 1,
  });

  const [ruleForm, setRuleForm] = useState({
    name: "",
    priority: 100,
    required_tags: [] as string[],
    recommended_service_id: "",
    custom_headline: "",
    custom_reason: "",
    promo_code: "",
    is_fallback: false,
    is_active: true,
  });

  const { data: scenarios = [], isLoading: scenariosLoading } = useQuery({
    queryKey: ["admin-skin-quiz-scenarios"],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<QuizScenario[]>>(
        API_ENDPOINTS.SKIN_QUIZ.SCENARIOS
      );
      return res.data ?? [];
    },
  });

  const effectiveScenarioId =
    selectedScenarioId && scenarios.some((s) => s.id === selectedScenarioId)
      ? selectedScenarioId
      : scenarios.find((s) => s.is_active)?.id ?? scenarios[0]?.id ?? "";

  const activeScenarioObj = scenarios.find((s) => s.id === effectiveScenarioId) ?? null;

  const { data: questions = [], isLoading: questionsLoading } = useQuery({
    queryKey: ["admin-skin-quiz-questions", effectiveScenarioId],
    enabled: Boolean(effectiveScenarioId),
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<QuizQuestion[]>>(
        API_ENDPOINTS.SKIN_QUIZ.QUESTIONS,
        { scenario_id: effectiveScenarioId }
      );
      return res.data ?? [];
    },
  });

  const { data: rules = [], isLoading: rulesLoading } = useQuery({
    queryKey: ["admin-skin-quiz-rules", effectiveScenarioId],
    enabled: Boolean(effectiveScenarioId),
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<QuizRecommendationRule[]>>(
        API_ENDPOINTS.SKIN_QUIZ.RULES,
        { scenario_id: effectiveScenarioId }
      );
      return res.data ?? [];
    },
  });

  const { data: analytics } = useQuery({
    queryKey: ["admin-skin-quiz-analytics"],
    queryFn: async () => {
      const res = await apiClient.get<ApiResponse<QuizAnalytics>>(
        API_ENDPOINTS.SKIN_QUIZ.ANALYTICS
      );
      return res.data ?? null;
    },
  });

  const invalidateAll = () => {
    queryClient.invalidateQueries({ queryKey: ["admin-skin-quiz-scenarios"] });
    queryClient.invalidateQueries({ queryKey: ["admin-skin-quiz-questions"] });
    queryClient.invalidateQueries({ queryKey: ["admin-skin-quiz-rules"] });
    queryClient.invalidateQueries({ queryKey: ["admin-skin-quiz-analytics"] });
    queryClient.invalidateQueries({ queryKey: ["public-skin-quiz-config"] });
  };

  const createScenario = useMutation({
    mutationFn: async () => {
      const res = await apiClient.post<ApiResponse<QuizScenario>>(
        API_ENDPOINTS.SKIN_QUIZ.SCENARIOS,
        {
          name: scenarioForm.name.trim(),
          description: scenarioForm.description.trim() || null,
          is_active: scenarioForm.is_active,
        }
      );
      return res.data;
    },
    onSuccess: (created) => {
      invalidateAll();
      setScenarioDialogOpen(false);
      setScenarioForm({ name: "", description: "", is_active: false });
      if (created?.id) setSelectedScenarioId(created.id);
      toast({ title: "Scenario quiz berhasil dibuat!" });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const generateScenarioFromServices = useMutation({
    mutationFn: async () => {
      const res = await apiClient.post<ApiResponse<QuizScenario[]>>(
        API_ENDPOINTS.SKIN_QUIZ.SCENARIO_GENERATE,
        {
          mode: generateForm.mode,
          name: generateForm.name.trim(),
          description: generateForm.description.trim(),
          is_active: generateForm.is_active,
        }
      );
      return res.data ?? [];
    },
    onSuccess: (createdList) => {
      invalidateAll();
      queryClient.invalidateQueries({ queryKey: ["services"] });
      queryClient.invalidateQueries({ queryKey: ["public-landing-overview"] });
      setGenerateDialogOpen(false);
      if (createdList.length > 0) setSelectedScenarioId(createdList[0].id);
      toast({
        title:
          createdList.length > 1
            ? `${createdList.length} scenario quiz otomatis dibuat dari layanan aktif!`
            : "Scenario & pertanyaan otomatis dibuat dari layanan aktif!",
      });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const toggleScenarioActive = useMutation({
    mutationFn: async ({ id, is_active }: { id: string; is_active: boolean }) => {
      await apiClient.patch(API_ENDPOINTS.SKIN_QUIZ.SCENARIO_STATUS(id), { is_active });
    },
    onSuccess: (_, vars) => {
      invalidateAll();
      toast({
        title: vars.is_active ? "Scenario diaktifkan untuk landing page!" : "Scenario dinonaktifkan.",
      });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const deleteScenario = useMutation({
    mutationFn: async (id: string) => {
      await apiClient.delete(API_ENDPOINTS.SKIN_QUIZ.SCENARIO_DETAIL(id));
    },
    onSuccess: () => {
      setSelectedScenarioId("");
      invalidateAll();
      toast({ title: "Scenario dihapus!" });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const createQuestion = useMutation({
    mutationFn: async () => {
      await apiClient.post(API_ENDPOINTS.SKIN_QUIZ.QUESTIONS, {
        ...qForm,
        scenario_id: effectiveScenarioId || null,
      });
    },
    onSuccess: () => {
      invalidateAll();
      setQuestionDialogOpen(false);
      setQForm({
        step_order: questions.length + 2,
        question_text: "",
        subtitle: "",
        is_active: true,
      });
      toast({ title: "Pertanyaan quiz ditambahkan!" });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const deleteQuestion = useMutation({
    mutationFn: async (id: string) => {
      await apiClient.delete(API_ENDPOINTS.SKIN_QUIZ.QUESTION_DETAIL(id));
    },
    onSuccess: () => {
      invalidateAll();
      toast({ title: "Pertanyaan dihapus!" });
    },
  });

  const createOption = useMutation({
    mutationFn: async () => {
      await apiClient.post(API_ENDPOINTS.SKIN_QUIZ.OPTIONS, {
        question_id: selectedQuestionId,
        label: optForm.label,
        description: optForm.description || null,
        tag_key: optForm.tag_key.toUpperCase(),
        sort_order: Number(optForm.sort_order) || 1,
      });
    },
    onSuccess: () => {
      invalidateAll();
      setOptionDialogOpen(false);
      setOptForm({ label: "", description: "", tag_key: "", sort_order: 1 });
      toast({ title: "Opsi jawaban ditambahkan!" });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const deleteOption = useMutation({
    mutationFn: async (id: string) => {
      await apiClient.delete(API_ENDPOINTS.SKIN_QUIZ.OPTION_DETAIL(id));
    },
    onSuccess: () => {
      invalidateAll();
      toast({ title: "Opsi dihapus!" });
    },
  });

  const createRule = useMutation({
    mutationFn: async () => {
      const required_tags = ruleForm.required_tags
        .map((t) => t.trim().toUpperCase())
        .filter(Boolean);
      await apiClient.post(API_ENDPOINTS.SKIN_QUIZ.RULES, {
        scenario_id: effectiveScenarioId || null,
        name: ruleForm.name,
        priority: Number(ruleForm.priority) || 100,
        required_tags,
        recommended_service_id: ruleForm.recommended_service_id,
        custom_headline: ruleForm.custom_headline,
        custom_reason: ruleForm.custom_reason,
        promo_code: ruleForm.promo_code.trim().toUpperCase() || null,
        is_fallback: ruleForm.is_fallback,
        is_active: ruleForm.is_active,
      });
    },
    onSuccess: () => {
      invalidateAll();
      setRuleDialogOpen(false);
      setTagPickerOpen(false);
      setTagSearch("");
      setRuleForm({
        name: "",
        priority: 100,
        required_tags: [],
        recommended_service_id: "",
        custom_headline: "",
        custom_reason: "",
        promo_code: "",
        is_fallback: false,
        is_active: true,
      });
      toast({ title: "Aturan rekomendasi ditambahkan!" });
    },
    onError: (err: Error) => toast({ variant: "destructive", title: "Error", description: err.message }),
  });

  const tagGroups = useMemo(() => {
    const qLower = tagSearch.trim().toLowerCase();
    return questions
      .map((q) => {
        const seen = new Set<string>();
        const opts = (q.options ?? [])
          .map((o) => ({
            tagKey: o.tag_key.trim().toUpperCase(),
            label: o.label,
          }))
          .filter((o) => {
            if (!o.tagKey || seen.has(o.tagKey)) return false;
            seen.add(o.tagKey);
            if (!qLower) return true;
            return (
              o.tagKey.toLowerCase().includes(qLower) ||
              o.label.toLowerCase().includes(qLower)
            );
          });
        return {
          questionId: q.id,
          stepOrder: q.step_order,
          questionText: q.question_text,
          options: opts,
        };
      })
      .filter((g) => g.options.length > 0);
  }, [questions, tagSearch]);

  const toggleRequiredTag = (tagKey: string) => {
    const norm = tagKey.trim().toUpperCase();
    if (!norm) return;
    setRuleForm((prev) => ({
      ...prev,
      required_tags: prev.required_tags.includes(norm)
        ? prev.required_tags.filter((t) => t !== norm)
        : [...prev.required_tags, norm],
    }));
  };

  const deleteRule = useMutation({
    mutationFn: async (id: string) => {
      await apiClient.delete(API_ENDPOINTS.SKIN_QUIZ.RULE_DETAIL(id));
    },
    onSuccess: () => {
      invalidateAll();
      toast({ title: "Aturan rekomendasi dihapus!" });
    },
  });

  return (
    <div className="space-y-6">
      {/* Analytics Summary */}
      {analytics && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <BarChart3 className="h-4 w-4 text-primary" />
              Skin Quiz Analytics
            </CardTitle>
            <CardDescription>Ringkasan partisipasi kuis dan konversi menjadi reservasi</CardDescription>
          </CardHeader>
          <CardContent className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="p-4 rounded-lg border bg-muted/20">
              <p className="text-xs text-muted-foreground">Total Pengisian Quiz</p>
              <p className="text-2xl font-bold mt-1">{analytics.total_submissions}</p>
            </div>
            <div className="p-4 rounded-lg border bg-muted/20">
              <p className="text-xs text-muted-foreground">Konversi ke Booking</p>
              <p className="text-2xl font-bold mt-1">{analytics.converted_bookings}</p>
            </div>
            <div className="p-4 rounded-lg border bg-muted/20">
              <p className="text-xs text-muted-foreground">Conversion Rate</p>
              <p className="text-2xl font-bold mt-1">{analytics.conversion_rate_pct.toFixed(1)}%</p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Quiz Scenarios Container */}
      <Card>
        <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <CardTitle className="flex items-center gap-2 text-base">
              <Layers className="h-4 w-4 text-primary" />
              Quiz Scenarios (Wadah Skenario Quiz)
            </CardTitle>
            <CardDescription>
              Kelola beberapa skenario quiz dan pilih skenario mana yang aktif di landing page.
            </CardDescription>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button size="sm" variant="outline" onClick={() => setGenerateDialogOpen(true)}>
              <Sparkles className="h-4 w-4 mr-2" />
              Generate dari Layanan
            </Button>
            <Button size="sm" onClick={() => setScenarioDialogOpen(true)}>
              <Plus className="h-4 w-4 mr-2" />
              Scenario Baru
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {scenariosLoading ? (
            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
          ) : scenarios.length > 0 ? (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              {scenarios.map((sc) => {
                const isSelected = sc.id === effectiveScenarioId;
                return (
                  <div
                    key={sc.id}
                    onClick={() => setSelectedScenarioId(sc.id)}
                    className={`rounded-lg border p-3.5 cursor-pointer transition-colors ${
                      isSelected
                        ? "border-primary bg-primary/5"
                        : "hover:border-muted-foreground/40 bg-card"
                    }`}
                  >
                    <div className="flex items-start justify-between gap-3">
                      <div className="min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <p className="font-semibold text-sm truncate">{sc.name}</p>
                          <Badge variant={sc.is_active ? "default" : "secondary"}>
                            {sc.is_active ? "Aktif" : "Nonaktif"}
                          </Badge>
                        </div>
                        {sc.description && (
                          <p className="text-xs text-muted-foreground mt-1 line-clamp-2">
                            {sc.description}
                          </p>
                        )}
                        <p className="text-[11px] text-muted-foreground mt-2">
                          {sc.question_count ?? 0} pertanyaan • {sc.rule_count ?? 0} aturan
                        </p>
                      </div>
                      <div
                        className="flex items-center gap-2 shrink-0"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <Switch
                          checked={sc.is_active}
                          disabled={toggleScenarioActive.isPending}
                          onCheckedChange={(checked) =>
                            toggleScenarioActive.mutate({ id: sc.id, is_active: checked })
                          }
                          aria-label={`Aktifkan scenario ${sc.name}`}
                        />
                        <Button
                          variant="ghost"
                          size="icon"
                          className="h-8 w-8 text-destructive"
                          disabled={deleteScenario.isPending}
                          onClick={() => deleteScenario.mutate(sc.id)}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          ) : (
            <p className="text-sm text-muted-foreground">
              Belum ada scenario quiz. Klik &ldquo;Generate dari Layanan&rdquo; untuk membuat otomatis dari layanan klinik Anda.
            </p>
          )}
        </CardContent>
      </Card>

      {/* View Mode Switcher */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-lg border bg-card px-4 py-3">
        <div>
          <p className="text-sm font-semibold">
            {activeScenarioObj ? activeScenarioObj.name : "Detail Scenario Quiz"}
          </p>
          <p className="text-xs text-muted-foreground">
            Pilih tampilan daftar terpisah atau Tree View untuk melihat alur quiz secara menyeluruh.
          </p>
        </div>
        <div className="inline-flex items-center rounded-md border bg-muted/40 p-1 self-start sm:self-auto">
          <Button
            type="button"
            size="sm"
            variant={viewMode === "list" ? "default" : "ghost"}
            className="h-8 px-3 text-xs gap-1.5"
            onClick={() => setViewMode("list")}
          >
            <LayoutList className="h-3.5 w-3.5" />
            List View
          </Button>
          <Button
            type="button"
            size="sm"
            variant={viewMode === "tree" ? "default" : "ghost"}
            className="h-8 px-3 text-xs gap-1.5"
            onClick={() => setViewMode("tree")}
          >
            <GitBranch className="h-3.5 w-3.5" />
            Tree View
          </Button>
        </div>
      </div>

      {viewMode === "tree" ? (
        <SkinQuizTreeView
          scenario={activeScenarioObj}
          questions={questions}
          rules={rules}
          isLoading={questionsLoading || rulesLoading}
          onAddQuestion={() => setQuestionDialogOpen(true)}
          onAddOption={(questionId) => {
            setSelectedQuestionId(questionId);
            setOptionDialogOpen(true);
          }}
          onAddRule={() => setRuleDialogOpen(true)}
          onDeleteQuestion={(id) => deleteQuestion.mutate(id)}
          onDeleteOption={(id) => deleteOption.mutate(id)}
          onDeleteRule={(id) => deleteRule.mutate(id)}
        />
      ) : (
        <>
          {/* Questions & Options */}
          <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle>
              Pertanyaan &amp; Opsi Skin Quiz
              {activeScenarioObj ? ` — ${activeScenarioObj.name}` : ""}
            </CardTitle>
            <CardDescription>
              Atur langkah pertanyaan yang tampil pada section Analisis Kulit Cepat
            </CardDescription>
          </div>
          <Button
            size="sm"
            disabled={!effectiveScenarioId}
            onClick={() => setQuestionDialogOpen(true)}
          >
            <Plus className="h-4 w-4 mr-2" />
            Tambah Pertanyaan
          </Button>
        </CardHeader>
        <CardContent>
          {questionsLoading ? (
            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
          ) : questions.length > 0 ? (
            <div className="space-y-4">
              {questions.map((q) => (
                <div key={q.id} className="border rounded-lg p-4 space-y-3">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <span className="text-xs font-semibold text-primary">
                        Langkah {q.step_order}
                      </span>
                      <h4 className="font-semibold">{q.question_text}</h4>
                      {q.subtitle && <p className="text-xs text-muted-foreground">{q.subtitle}</p>}
                    </div>
                    <div className="flex items-center gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => {
                          setSelectedQuestionId(q.id);
                          setOptionDialogOpen(true);
                        }}
                      >
                        <Plus className="h-3.5 w-3.5 mr-1" />
                        Opsi
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        onClick={() => deleteQuestion.mutate(q.id)}
                      >
                        <Trash2 className="h-4 w-4 text-destructive" />
                      </Button>
                    </div>
                  </div>

                  {q.options && q.options.length > 0 && (
                    <div className="grid sm:grid-cols-2 gap-2 pt-2 border-t">
                      {q.options.map((opt) => (
                        <div
                          key={opt.id}
                          className="flex items-start justify-between gap-2 p-2.5 rounded border bg-muted/20 text-xs"
                        >
                          <div className="space-y-0.5 min-w-0">
                            <p className="font-medium">{opt.label}</p>
                            {opt.description && (
                              <p className="text-[11px] text-muted-foreground leading-snug">
                                {opt.description}
                              </p>
                            )}
                            <p className="font-mono text-[10px] text-muted-foreground/80 pt-0.5">
                              Tag: {opt.tag_key}
                            </p>
                          </div>
                          <Button
                            size="icon"
                            variant="ghost"
                            className="shrink-0"
                            onClick={() => deleteOption.mutate(opt.id)}
                          >
                            <Trash2 className="h-3.5 w-3.5 text-destructive" />
                          </Button>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              ))}
            </div>
          ) : (
            <p className="text-sm text-muted-foreground text-center py-6">
              Belum ada pertanyaan quiz di database (landing page memakai quiz default hingga Anda
              menambahkan pertanyaan di sini).
            </p>
          )}
        </CardContent>
      </Card>

      {/* Recommendation Rules */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <div>
            <CardTitle>Aturan Rekomendasi Layanan</CardTitle>
            <CardDescription>
              Cocokkan kombinasi tag jawaban klien dengan layanan klinik yang direkomendasikan
            </CardDescription>
          </div>
          <Button size="sm" disabled={!effectiveScenarioId} onClick={() => setRuleDialogOpen(true)}>
            <Plus className="h-4 w-4 mr-2" />
            Tambah Aturan
          </Button>
        </CardHeader>
        <CardContent>
          {rulesLoading ? (
            <Loader2 className="h-5 w-5 animate-spin text-muted-foreground" />
          ) : rules.length > 0 ? (
            <div className="space-y-3">
              {rules.map((rule) => (
                <div
                  key={rule.id}
                  className="flex items-start justify-between gap-4 border rounded-lg p-4 text-sm"
                >
                  <div className="space-y-1">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="font-semibold">{rule.name}</span>
                      <span className="text-xs px-2 py-0.5 rounded bg-muted">
                        Priority: {rule.priority}
                      </span>
                      {rule.is_fallback && (
                        <span className="text-xs px-2 py-0.5 rounded bg-amber-100 text-amber-800">
                          Fallback
                        </span>
                      )}
                    </div>
                    <p className="text-xs text-muted-foreground">
                      Tags:{" "}
                      <span className="font-mono">
                        {rule.required_tags.length > 0 ? rule.required_tags.join(", ") : "(none)"}
                      </span>{" "}
                      → <strong>{rule.service?.name || rule.recommended_service_id}</strong>
                      {rule.promo_code ? (
                        <span className="ml-2 font-mono text-[11px] px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800">
                          Promo: {rule.promo_code}
                        </span>
                      ) : null}
                    </p>
                    {rule.custom_headline && (
                      <p className="text-xs font-medium text-foreground pt-1">
                        {rule.custom_headline}
                      </p>
                    )}
                    {rule.custom_reason && (
                      <p className="text-xs text-muted-foreground leading-relaxed">
                        {rule.custom_reason}
                      </p>
                    )}
                  </div>
                  <Button
                    size="icon"
                    variant="ghost"
                    onClick={() => deleteRule.mutate(rule.id)}
                  >
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                </div>
              ))}
            </div>
          ) : (
            <p className="text-sm text-muted-foreground text-center py-6">
              Belum ada aturan rekomendasi. Tambahkan minimal 1 aturan (disarankan 1 aturan
              Fallback).
            </p>
          )}
        </CardContent>
      </Card>
        </>
      )}

      {/* Dialogs */}
      <Dialog open={questionDialogOpen} onOpenChange={setQuestionDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Tambah Pertanyaan Quiz</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <Label>Urutan Langkah</Label>
              <Input
                type="number"
                min={1}
                value={qForm.step_order}
                onChange={(e) => setQForm({ ...qForm, step_order: Number(e.target.value) })}
              />
            </div>
            <div className="space-y-2">
              <Label>Pertanyaan *</Label>
              <Input
                value={qForm.question_text}
                onChange={(e) => setQForm({ ...qForm, question_text: e.target.value })}
                placeholder="Apa keluhan utama kulit Anda?"
              />
            </div>
            <div className="space-y-2">
              <Label>Subjudul Langkah</Label>
              <Input
                value={qForm.subtitle}
                onChange={(e) => setQForm({ ...qForm, subtitle: e.target.value })}
                placeholder="Pilih Fokus Utama Kulit"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setQuestionDialogOpen(false)}>
              Batal
            </Button>
            <Button
              onClick={() => createQuestion.mutate()}
              disabled={createQuestion.isPending || !qForm.question_text.trim()}
            >
              Simpan
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={optionDialogOpen} onOpenChange={setOptionDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Tambah Opsi Jawaban</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-2">
              <Label>Label Jawaban *</Label>
              <Input
                value={optForm.label}
                onChange={(e) => setOptForm({ ...optForm, label: e.target.value })}
                placeholder="Flek Hitam & Bekas Jerawat"
              />
            </div>
            <div className="space-y-2">
              <Label>Tag Key *</Label>
              <Input
                value={optForm.tag_key}
                onChange={(e) => setOptForm({ ...optForm, tag_key: e.target.value.toUpperCase() })}
                placeholder="CONCERN_PIGMENT"
                className="font-mono uppercase"
              />
            </div>
            <div className="space-y-2">
              <Label>Deskripsi Singkat</Label>
              <Input
                value={optForm.description}
                onChange={(e) => setOptForm({ ...optForm, description: e.target.value })}
                placeholder="Membutuhkan peremajaan lapisan kulit lebih dalam."
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setOptionDialogOpen(false)}>
              Batal
            </Button>
            <Button
              onClick={() => createOption.mutate()}
              disabled={createOption.isPending || !optForm.label.trim() || !optForm.tag_key.trim()}
            >
              Simpan
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={ruleDialogOpen} onOpenChange={setRuleDialogOpen}>
        <DialogContent className="sm:max-w-[560px]">
          <DialogHeader>
            <DialogTitle>Tambah Aturan Rekomendasi</DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <Label>Nama Aturan *</Label>
                <Input
                  value={ruleForm.name}
                  onChange={(e) => setRuleForm({ ...ruleForm, name: e.target.value })}
                  placeholder="Rule Flek & Sensitif"
                />
              </div>
              <div className="space-y-2">
                <Label>Prioritas (kecil = lebih tinggi)</Label>
                <Input
                  type="number"
                  min={1}
                  value={ruleForm.priority}
                  onChange={(e) => setRuleForm({ ...ruleForm, priority: Number(e.target.value) })}
                />
              </div>
            </div>

            <div className="space-y-2">
              <Label>Required Tags (Pilih Multiple dari Opsi Quiz)</Label>
              <Popover open={tagPickerOpen} onOpenChange={setTagPickerOpen} modal={true}>
                <PopoverTrigger asChild>
                  <Button
                    type="button"
                    variant="outline"
                    role="combobox"
                    aria-expanded={tagPickerOpen}
                    className="w-full justify-between font-normal"
                  >
                    <span className="truncate">
                      {ruleForm.required_tags.length > 0
                        ? `${ruleForm.required_tags.length} tag dipilih`
                        : "Pilih tag jawaban dari daftar opsi..."}
                    </span>
                    <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent
                  align="start"
                  className="w-[460px] max-w-[calc(100vw-3rem)] p-3 space-y-2"
                  onWheel={(e) => e.stopPropagation()}
                >
                  <Input
                    value={tagSearch}
                    onChange={(e) => setTagSearch(e.target.value)}
                    placeholder="Cari label opsi atau tag key..."
                    className="h-8 text-xs"
                  />
                  <div className="max-h-60 overflow-y-auto space-y-3 pr-1">
                    {tagGroups.length > 0 ? (
                      tagGroups.map((group) => (
                        <div key={group.questionId} className="space-y-1">
                          <p className="text-[11px] font-semibold text-muted-foreground px-1">
                            Langkah {group.stepOrder}: {group.questionText}
                          </p>
                          {group.options.map((opt) => {
                            const checked = ruleForm.required_tags.includes(opt.tagKey);
                            return (
                              <label
                                key={opt.tagKey}
                                className="flex items-start gap-2.5 rounded-md px-2 py-1.5 text-xs hover:bg-muted/60 cursor-pointer"
                              >
                                <Checkbox
                                  checked={checked}
                                  onCheckedChange={() => toggleRequiredTag(opt.tagKey)}
                                  className="mt-0.5"
                                />
                                <div className="min-w-0 flex-1">
                                  <p className="font-medium leading-snug">{opt.label}</p>
                                  <p className="font-mono text-[10px] text-muted-foreground">
                                    {opt.tagKey}
                                  </p>
                                </div>
                              </label>
                            );
                          })}
                        </div>
                      ))
                    ) : (
                      <p className="text-xs text-muted-foreground text-center py-3">
                        Tidak ada opsi tag yang cocok.
                      </p>
                    )}
                  </div>
                  {tagSearch.trim() &&
                    !ruleForm.required_tags.includes(tagSearch.trim().toUpperCase()) && (
                      <Button
                        type="button"
                        size="sm"
                        variant="secondary"
                        className="w-full h-7 text-xs font-mono"
                        onClick={() => {
                          toggleRequiredTag(tagSearch);
                          setTagSearch("");
                        }}
                      >
                        + Tambah tag custom: {tagSearch.trim().toUpperCase()}
                      </Button>
                    )}
                </PopoverContent>
              </Popover>

              {ruleForm.required_tags.length > 0 && (
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {ruleForm.required_tags.map((tag) => (
                    <Badge
                      key={tag}
                      variant="secondary"
                      className="font-mono text-[11px] gap-1 pr-1"
                    >
                      {tag}
                      <button
                        type="button"
                        onClick={() => toggleRequiredTag(tag)}
                        className="rounded-full hover:bg-muted-foreground/20 p-0.5 cursor-pointer"
                        aria-label={`Hapus tag ${tag}`}
                      >
                        <X className="h-3 w-3" />
                      </button>
                    </Badge>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-2">
              <Label>Layanan Rekomendasi *</Label>
              <Select
                value={ruleForm.recommended_service_id}
                onValueChange={(val) => setRuleForm({ ...ruleForm, recommended_service_id: val })}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Pilih layanan klinik" />
                </SelectTrigger>
                <SelectContent>
                  {services.map((svc) => (
                    <SelectItem key={svc.id} value={svc.id}>
                      {svc.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label>Headline Hasil *</Label>
              <Input
                value={ruleForm.custom_headline}
                onChange={(e) => setRuleForm({ ...ruleForm, custom_headline: e.target.value })}
                placeholder="Perawatan Laser Rejuvenation"
              />
            </div>

            <div className="space-y-2">
              <Label>Alasan / Penjelasan *</Label>
              <Textarea
                value={ruleForm.custom_reason}
                onChange={(e) => setRuleForm({ ...ruleForm, custom_reason: e.target.value })}
                placeholder="Cocok untuk membantu menyamarkan noda hitam..."
              />
            </div>

            <div className="grid grid-cols-2 gap-3 items-center">
              <div className="space-y-2">
                <Label>Kode Promo (Opsional)</Label>
                <Input
                  value={ruleForm.promo_code}
                  onChange={(e) =>
                    setRuleForm({ ...ruleForm, promo_code: e.target.value.toUpperCase() })
                  }
                  placeholder="SHASI20"
                  className="font-mono uppercase"
                />
              </div>
              <div className="flex items-center justify-between pt-5">
                <Label>Aturan Fallback</Label>
                <Switch
                  checked={ruleForm.is_fallback}
                  onCheckedChange={(checked) => setRuleForm({ ...ruleForm, is_fallback: checked })}
                />
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRuleDialogOpen(false)}>
              Batal
            </Button>
            <Button
              onClick={() => createRule.mutate()}
              disabled={
                createRule.isPending ||
                !ruleForm.name.trim() ||
                !ruleForm.recommended_service_id ||
                !ruleForm.custom_headline.trim()
              }
            >
              Simpan Aturan
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {/* Create Scenario Dialog */}
      <Dialog open={scenarioDialogOpen} onOpenChange={setScenarioDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Buat Scenario Quiz Baru</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label>Nama Scenario *</Label>
              <Input
                value={scenarioForm.name}
                onChange={(e) => setScenarioForm({ ...scenarioForm, name: e.target.value })}
                placeholder="Contoh: Scenario Promo Lebaran / Fokus Acne"
              />
            </div>
            <div className="space-y-2">
              <Label>Deskripsi (Opsional)</Label>
              <Textarea
                value={scenarioForm.description}
                onChange={(e) => setScenarioForm({ ...scenarioForm, description: e.target.value })}
                placeholder="Catatan singkat tujuan scenario ini..."
              />
            </div>
            <div className="flex items-center justify-between">
              <Label>Langsung Aktifkan Scenario Ini</Label>
              <Switch
                checked={scenarioForm.is_active}
                onCheckedChange={(checked) =>
                  setScenarioForm({ ...scenarioForm, is_active: checked })
                }
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setScenarioDialogOpen(false)}>
              Batal
            </Button>
            <Button
              onClick={() => createScenario.mutate()}
              disabled={createScenario.isPending || !scenarioForm.name.trim()}
            >
              Simpan Scenario
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Generate Scenario From Services Dialog */}
      <Dialog open={generateDialogOpen} onOpenChange={setGenerateDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Generate Quiz dari Layanan Klinik</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            <p className="text-xs text-muted-foreground">
              Sistem akan menganalisa seluruh layanan aktif di halaman Services, membuat pertanyaan,
              opsi, serta aturan rekomendasi 1-per-1, sekaligus mengaktifkan toggle Landing Catalog
              pada layanan terkait.
            </p>
            <div className="space-y-2">
              <Label>Mode Generate</Label>
              <Select
                value={generateForm.mode}
                onValueChange={(val: "multi" | "single") =>
                  setGenerateForm({ ...generateForm, mode: val })
                }
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="multi">
                    Banyak Scenario Otomatis (Lengkap + Per Kategori Layanan)
                  </SelectItem>
                  <SelectItem value="single">1 Scenario Gabungan</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {generateForm.mode === "single" && (
              <>
                <div className="space-y-2">
                  <Label>Nama Scenario *</Label>
                  <Input
                    value={generateForm.name}
                    onChange={(e) => setGenerateForm({ ...generateForm, name: e.target.value })}
                  />
                </div>
                <div className="space-y-2">
                  <Label>Deskripsi</Label>
                  <Textarea
                    value={generateForm.description}
                    onChange={(e) => setGenerateForm({ ...generateForm, description: e.target.value })}
                  />
                </div>
              </>
            )}
            <div className="flex items-center justify-between">
              <Label>Langsung Aktifkan Scenario Ini</Label>
              <Switch
                checked={generateForm.is_active}
                onCheckedChange={(checked) =>
                  setGenerateForm({ ...generateForm, is_active: checked })
                }
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setGenerateDialogOpen(false)}>
              Batal
            </Button>
            <Button
              onClick={() => generateScenarioFromServices.mutate()}
              disabled={
                generateScenarioFromServices.isPending ||
                (generateForm.mode === "single" && !generateForm.name.trim())
              }
            >
              {generateScenarioFromServices.isPending && (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              )}
              Generate Sekarang
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
