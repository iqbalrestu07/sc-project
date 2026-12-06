import { useMemo, useState } from "react";
import {
  AlertTriangle,
  ArrowRight,
  ChevronDown,
  ChevronRight,
  GitBranch,
  HelpCircle,
  Loader2,
  Plus,
  Sparkles,
  Tag,
  Trash2,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import type {
  QuizQuestion,
  QuizRecommendationRule,
  QuizScenario,
} from "@/types/landing";

interface SkinQuizTreeViewProps {
  scenario: QuizScenario | null;
  questions: QuizQuestion[];
  rules: QuizRecommendationRule[];
  isLoading: boolean;
  onAddQuestion: () => void;
  onAddOption: (questionId: string) => void;
  onAddRule: () => void;
  onDeleteQuestion: (id: string) => void;
  onDeleteOption: (id: string) => void;
  onDeleteRule: (id: string) => void;
}

export function SkinQuizTreeView({
  scenario,
  questions,
  rules,
  isLoading,
  onAddQuestion,
  onAddOption,
  onAddRule,
  onDeleteQuestion,
  onDeleteOption,
  onDeleteRule,
}: SkinQuizTreeViewProps) {
  const [collapsedNodes, setCollapsedNodes] = useState<Record<string, boolean>>({});

  const allOptionTags = useMemo(() => {
    const set = new Set<string>();
    questions.forEach((q) => {
      q.options?.forEach((opt) => set.add(opt.tag_key.toUpperCase()));
    });
    return set;
  }, [questions]);

  const rulesByTag = useMemo(() => {
    const map = new Map<string, QuizRecommendationRule[]>();
    rules.forEach((rule) => {
      rule.required_tags.forEach((t) => {
        const key = t.toUpperCase();
        const existing = map.get(key) ?? [];
        existing.push(rule);
        map.set(key, existing);
      });
    });
    return map;
  }, [rules]);

  const isCollapsed = (key: string) => Boolean(collapsedNodes[key]);
  const toggleNode = (key: string) =>
    setCollapsedNodes((prev) => ({ ...prev, [key]: !prev[key] }));

  const expandAll = () => setCollapsedNodes({});
  const collapseAll = () => {
    const next: Record<string, boolean> = {
      "branch-questions": true,
      "branch-rules": true,
    };
    questions.forEach((q) => {
      next[`q-${q.id}`] = true;
    });
    setCollapsedNodes(next);
  };

  if (isLoading) {
    return (
      <Card>
        <CardContent className="py-10 flex justify-center">
          <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 border-b bg-muted/20">
        <div>
          <CardTitle className="flex items-center gap-2 text-base">
            <GitBranch className="h-4 w-4 text-primary" />
            Tree View Alur Quiz &amp; Rekomendasi
          </CardTitle>
          <CardDescription>
            Visualisasi hierarki skenario → pertanyaan → opsi tag → layanan rekomendasi.
          </CardDescription>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button size="sm" variant="ghost" onClick={expandAll}>
            Expand Semua
          </Button>
          <Button size="sm" variant="ghost" onClick={collapseAll}>
            Collapse Semua
          </Button>
          <Button size="sm" variant="outline" disabled={!scenario} onClick={onAddQuestion}>
            <Plus className="h-3.5 w-3.5 mr-1.5" />
            Pertanyaan
          </Button>
          <Button size="sm" disabled={!scenario} onClick={onAddRule}>
            <Plus className="h-3.5 w-3.5 mr-1.5" />
            Aturan
          </Button>
        </div>
      </CardHeader>

      <CardContent className="pt-5 space-y-5">
        {/* Root Node: Scenario */}
        <div className="rounded-lg border bg-card p-3.5">
          <div className="flex items-center justify-between gap-2 flex-wrap">
            <div className="flex items-center gap-2">
              <Sparkles className="h-4 w-4 text-primary shrink-0" />
              <span className="font-semibold text-sm">
                {scenario ? scenario.name : "Belum ada scenario dipilih"}
              </span>
              {scenario && (
                <Badge variant={scenario.is_active ? "default" : "secondary"}>
                  {scenario.is_active ? "Aktif di Landing Page" : "Nonaktif"}
                </Badge>
              )}
            </div>
            <span className="text-xs text-muted-foreground">
              {questions.length} Langkah • {rules.length} Aturan Rekomendasi
            </span>
          </div>
          {scenario?.description && (
            <p className="text-xs text-muted-foreground mt-1.5 pl-6">{scenario.description}</p>
          )}
        </div>

        {/* Branch 1: Questions -> Options -> Connected Rules */}
        <div className="pl-2 sm:pl-4 border-l-2 border-primary/25 space-y-3">
          <button
            type="button"
            onClick={() => toggleNode("branch-questions")}
            className="flex items-center gap-2 text-sm font-semibold hover:text-primary transition-colors cursor-pointer"
          >
            {isCollapsed("branch-questions") ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <ChevronDown className="h-4 w-4" />
            )}
            <HelpCircle className="h-4 w-4 text-primary" />
            <span>Alur Pertanyaan &amp; Opsi Jawaban ({questions.length})</span>
          </button>

          {!isCollapsed("branch-questions") && (
            <div className="pl-4 sm:pl-6 space-y-3">
              {questions.length === 0 ? (
                <p className="text-xs text-muted-foreground italic">
                  Belum ada pertanyaan pada scenario ini.
                </p>
              ) : (
                questions.map((q) => {
                  const qKey = `q-${q.id}`;
                  const qCollapsed = isCollapsed(qKey);
                  return (
                    <div key={q.id} className="border-l-2 border-muted pl-4 space-y-2">
                      <div className="rounded-lg border bg-muted/15 p-3 flex items-start justify-between gap-3">
                        <button
                          type="button"
                          onClick={() => toggleNode(qKey)}
                          className="flex items-start gap-2 text-left flex-1 cursor-pointer"
                        >
                          {qCollapsed ? (
                            <ChevronRight className="h-4 w-4 mt-0.5 shrink-0 text-muted-foreground" />
                          ) : (
                            <ChevronDown className="h-4 w-4 mt-0.5 shrink-0 text-muted-foreground" />
                          )}
                          <div>
                            <div className="flex items-center gap-2 flex-wrap">
                              <Badge variant="outline" className="text-[11px]">
                                Langkah {q.step_order}
                              </Badge>
                              <span className="font-semibold text-sm">{q.question_text}</span>
                            </div>
                            {q.subtitle && (
                              <p className="text-xs text-muted-foreground mt-0.5">{q.subtitle}</p>
                            )}
                          </div>
                        </button>
                        <div className="flex items-center gap-1 shrink-0">
                          <Button
                            size="sm"
                            variant="outline"
                            className="h-7 px-2 text-xs"
                            onClick={() => onAddOption(q.id)}
                          >
                            <Plus className="h-3 w-3 mr-1" />
                            Opsi
                          </Button>
                          <Button
                            size="icon"
                            variant="ghost"
                            className="h-7 w-7 text-destructive"
                            onClick={() => onDeleteQuestion(q.id)}
                          >
                            <Trash2 className="h-3.5 w-3.5" />
                          </Button>
                        </div>
                      </div>

                      {/* Options leaves */}
                      {!qCollapsed && (
                        <div className="pl-4 sm:pl-6 border-l border-dashed border-muted-foreground/30 space-y-2">
                          {(!q.options || q.options.length === 0) ? (
                            <p className="text-xs text-muted-foreground italic py-1">
                              Belum ada opsi jawaban untuk langkah ini.
                            </p>
                          ) : (
                            q.options.map((opt) => {
                              const matchedRules = rulesByTag.get(opt.tag_key.toUpperCase()) ?? [];
                              const isPrimaryConcern = opt.tag_key.toUpperCase().startsWith("CONCERN_");
                              return (
                                <div
                                  key={opt.id}
                                  className="rounded-md border bg-background p-2.5 flex items-start justify-between gap-3 text-xs"
                                >
                                  <div className="space-y-1 min-w-0">
                                    <div className="flex items-center gap-2 flex-wrap">
                                      <Tag className="h-3 w-3 text-primary shrink-0" />
                                      <span className="font-medium">{opt.label}</span>
                                      <span className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-muted text-muted-foreground">
                                        {opt.tag_key}
                                      </span>
                                    </div>
                                    {opt.description && (
                                      <p className="text-[11px] text-muted-foreground pl-5">
                                        {opt.description}
                                      </p>
                                    )}
                                    <div className="pl-5 pt-0.5 flex items-center gap-1.5 flex-wrap">
                                      {matchedRules.length > 0 ? (
                                        matchedRules.map((r) => (
                                          <span
                                            key={r.id}
                                            className="inline-flex items-center gap-1 text-[11px] px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-800 border border-emerald-200"
                                          >
                                            <ArrowRight className="h-3 w-3" />
                                            {r.service?.name || r.name}
                                          </span>
                                        ))
                                      ) : isPrimaryConcern ? (
                                        <span className="inline-flex items-center gap-1 text-[11px] px-2 py-0.5 rounded-full bg-amber-50 text-amber-800 border border-amber-200">
                                          <AlertTriangle className="h-3 w-3" />
                                          Belum terhubung ke rule rekomendasi
                                        </span>
                                      ) : (
                                        <span className="text-[11px] text-muted-foreground/75">
                                          Tag pendukung (filter kombinasi / fallback)
                                        </span>
                                      )}
                                    </div>
                                  </div>
                                  <Button
                                    size="icon"
                                    variant="ghost"
                                    className="h-7 w-7 text-destructive shrink-0"
                                    onClick={() => onDeleteOption(opt.id)}
                                  >
                                    <Trash2 className="h-3.5 w-3.5" />
                                  </Button>
                                </div>
                              );
                            })
                          )}
                        </div>
                      )}
                    </div>
                  );
                })
              )}
            </div>
          )}
        </div>

        {/* Branch 2: Recommendation Rules -> Target Service */}
        <div className="pl-2 sm:pl-4 border-l-2 border-emerald-500/35 space-y-3">
          <button
            type="button"
            onClick={() => toggleNode("branch-rules")}
            className="flex items-center gap-2 text-sm font-semibold hover:text-primary transition-colors cursor-pointer"
          >
            {isCollapsed("branch-rules") ? (
              <ChevronRight className="h-4 w-4" />
            ) : (
              <ChevronDown className="h-4 w-4" />
            )}
            <Sparkles className="h-4 w-4 text-emerald-600" />
            <span>Pemetaan Aturan Rekomendasi → Layanan ({rules.length})</span>
          </button>

          {!isCollapsed("branch-rules") && (
            <div className="pl-4 sm:pl-6 space-y-2.5">
              {rules.length === 0 ? (
                <p className="text-xs text-muted-foreground italic">
                  Belum ada aturan rekomendasi pada scenario ini.
                </p>
              ) : (
                rules.map((rule) => {
                  const missingTags = rule.required_tags.filter(
                    (t) => !allOptionTags.has(t.toUpperCase())
                  );
                  return (
                    <div
                      key={rule.id}
                      className="rounded-lg border bg-background p-3 flex items-start justify-between gap-3 text-xs"
                    >
                      <div className="space-y-1.5 min-w-0">
                        <div className="flex items-center gap-2 flex-wrap">
                          <Badge variant="outline" className="text-[10px]">
                            Priority {rule.priority}
                          </Badge>
                          <span className="font-semibold text-sm">{rule.name}</span>
                          {rule.is_fallback && (
                            <Badge className="bg-amber-100 text-amber-800 hover:bg-amber-100 text-[10px]">
                              Fallback
                            </Badge>
                          )}
                          {rule.promo_code && (
                            <Badge className="bg-emerald-100 text-emerald-800 hover:bg-emerald-100 font-mono text-[10px]">
                              Promo: {rule.promo_code}
                            </Badge>
                          )}
                        </div>

                        <div className="flex items-center gap-1.5 flex-wrap">
                          {rule.required_tags.length > 0 ? (
                            rule.required_tags.map((tag) => (
                              <span
                                key={tag}
                                className="font-mono text-[10px] px-1.5 py-0.5 rounded bg-muted border"
                              >
                                {tag}
                              </span>
                            ))
                          ) : (
                            <span className="text-muted-foreground italic">(tanpa tag)</span>
                          )}
                          <ArrowRight className="h-3.5 w-3.5 text-emerald-600 mx-1" />
                          <strong className="text-foreground">
                            {rule.service?.name || rule.recommended_service_id}
                          </strong>
                        </div>

                        {rule.custom_headline && (
                          <p className="font-medium text-foreground">{rule.custom_headline}</p>
                        )}
                        {rule.custom_reason && (
                          <p className="text-muted-foreground leading-relaxed">
                            {rule.custom_reason}
                          </p>
                        )}
                        {missingTags.length > 0 && (
                          <p className="text-[11px] text-amber-700 flex items-center gap-1">
                            <AlertTriangle className="h-3 w-3" />
                            Tag belum ada di opsi pertanyaan: {missingTags.join(", ")}
                          </p>
                        )}
                      </div>

                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-7 w-7 text-destructive shrink-0"
                        onClick={() => onDeleteRule(rule.id)}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  );
                })
              )}
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  );
}
