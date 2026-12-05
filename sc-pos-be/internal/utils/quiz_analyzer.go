package utils

import (
	"fmt"
	"strings"
)

// QuizServiceInput holds the minimal service metadata needed to analyze
// treatments and build tailored Skin Quiz scenarios.
type QuizServiceInput struct {
	ID              string
	Name            string
	CategoryName    string
	Description     string
	DurationMinutes int
}

// GeneratedQuizOption describes one option in a generated quiz question.
type GeneratedQuizOption struct {
	Label       string
	Description string
	TagKey      string
	SortOrder   int
}

// GeneratedQuizQuestion describes a generated quiz step and its options.
type GeneratedQuizQuestion struct {
	StepOrder    int
	QuestionText string
	Subtitle     string
	Options      []GeneratedQuizOption
}

// GeneratedQuizRule describes a generated recommendation rule for a service.
type GeneratedQuizRule struct {
	Name                 string
	Priority             int
	RequiredTags         []string
	RecommendedServiceID string
	CustomHeadline       string
	CustomReason         string
	IsFallback           bool
	LandingCategory      string
	DefaultSubtitle      string
}

// GeneratedQuizPlan is the complete quiz structure derived from clinic services.
type GeneratedQuizPlan struct {
	ScenarioName        string
	ScenarioDescription string
	ActivateByDefault   bool
	Questions           []GeneratedQuizQuestion
	Rules               []GeneratedQuizRule
}

type serviceCluster struct {
	key             string
	area            string // "face" | "body" | "foot" | "hair" | "general"
	tagKey          string
	optionLabel     string
	optionDesc      string
	landingCategory string
	defaultSubtitle string
	reasonTemplate  string
}

var knownClusters = map[string]serviceCluster{
	"facial_glow": {
		key:             "facial_glow",
		area:            "face",
		tagKey:          "CONCERN_FACIAL_GLOW",
		optionLabel:     "Wajah: Kusam, Kering & Kurang Glowing",
		optionDesc:      "Membersihkan wajah, menghidrasi kulit, dan mengembalikan kilau cerah alami.",
		landingCategory: "wajah_kulit",
		defaultSubtitle: "Hidrasi Mendalam & Pencerahan Wajah",
		reasonTemplate:  "Untuk keluhan wajah kusam atau kering, %s membantu menghidrasi lapisan kulit wajah, mengangkat sel kulit mati, dan membuat wajah tampak lebih cerah serta segar.",
	},
	"facial_acne": {
		key:             "facial_acne",
		area:            "face",
		tagKey:          "CONCERN_FACIAL_ACNE",
		optionLabel:     "Wajah: Jerawat Aktif, Komedo & Minyak Berlebih",
		optionDesc:      "Membersihkan pori tersumbat, meredakan jerawat, dan mengontrol minyak di wajah.",
		landingCategory: "wajah_kulit",
		defaultSubtitle: "Perawatan Jerawat & Kontrol Sebum",
		reasonTemplate:  "Untuk kulit wajah berjerawat atau rentan komedo, %s diformulasikan untuk membersihkan pori secara mendalam, meredakan kemerahan, dan menyeimbangkan sebum.",
	},
	"laser": {
		key:             "laser",
		area:            "face",
		tagKey:          "CONCERN_LASER_REJUV",
		optionLabel:     "Wajah: Laser, Pori Besar, Flek Hitam & Bekas Jerawat",
		optionDesc:      "Teknologi laser/cahaya presisi untuk mengecilkan pori, menyamarkan noda, dan meremajakan tekstur wajah.",
		landingCategory: "laser_anti_aging",
		defaultSubtitle: "Perawatan Laser & Peremajaan Kulit",
		reasonTemplate:  "Untuk mengatasi pori besar, flek hitam, atau bekas jerawat di wajah, %s bekerja menargetkan lapisan kulit agar tampak lebih bersih, halus, dan merata.",
	},
	"aging": {
		key:             "aging",
		area:            "face",
		tagKey:          "CONCERN_AGING_LIFTING",
		optionLabel:     "Wajah: Garis Halus, Kerutan & Pengencangan (Anti-Aging)",
		optionDesc:      "Mengencangkan kontur wajah, merangsang kolagen, dan menjaga elastisitas kulit.",
		landingCategory: "laser_anti_aging",
		defaultSubtitle: "Anti-Aging, Lifting & Stimulasi Kolagen",
		reasonTemplate:  "Untuk tanda penuaan dan kebutuhan pengencangan wajah, %s membantu menstimulasi kolagen serta meningkatkan kekencangan dan elastisitas kulit.",
	},
	"body_wellness": {
		key:             "body_wellness",
		area:            "body",
		tagKey:          "CONCERN_BODY_WELLNESS",
		optionLabel:     "Tubuh: Bekam, Detoks, Pegal & Perawatan Badan",
		optionDesc:      "Melancarkan peredaran darah, detoksifikasi tubuh, meredakan pegal, atau membentuk kontur tubuh.",
		landingCategory: "pembentukan_tubuh",
		defaultSubtitle: "Bekam, Detoks & Perawatan Tubuh",
		reasonTemplate:  "Untuk pemulihan kebugaran tubuh, detoksifikasi, atau relaksasi otot badan, %s membantu melancarkan sirkulasi serta mengurangi rasa pegal dan ketegangan.",
	},
	"foot_care": {
		key:             "foot_care",
		area:            "foot",
		tagKey:          "CONCERN_FOOT_CARE",
		optionLabel:     "Kaki: Perawatan Kaki, Tumit Kering & Refleksi",
		optionDesc:      "Merawat kebersihan dan kelembutan kaki, mengatasi tumit pecah-pecah, serta meredakan lelah pada kaki.",
		landingCategory: "perawatan_kaki",
		defaultSubtitle: "Foot Care, Tumit Halus & Refleksi",
		reasonTemplate:  "Khusus untuk kesehatan dan kenyamanan area kaki, %s membantu melembutkan kulit kaki/tumit serta meredakan pegal setelah beraktivitas.",
	},
	"hair_scalp": {
		key:             "hair_scalp",
		area:            "hair",
		tagKey:          "CONCERN_HAIR_SCALP",
		optionLabel:     "Rambut & Kulit Kepala: Rontok, Ketombe & Relaksasi",
		optionDesc:      "Menutrisi kulit kepala, memperkuat akar rambut, dan menyegarkan area kepala.",
		landingCategory: "wajah_kulit",
		defaultSubtitle: "Perawatan Rambut & Kulit Kepala",
		reasonTemplate:  "Untuk menjaga kesehatan kulit kepala dan kekuatan akar rambut, %s memberikan nutrisi intensif sekaligus efek relaksasi yang nyaman.",
	},
	"consultation": {
		key:             "consultation",
		area:            "general",
		tagKey:          "CONCERN_CONSULTATION",
		optionLabel:     "Belum Yakin — Ingin Konsultasi & Analisa Dokter Dahulu",
		optionDesc:      "Konsultasi langsung bersama tim klinik untuk menentukan rencana perawatan paling tepat.",
		landingCategory: "wajah_kulit",
		defaultSubtitle: "Konsultasi & Analisa Medis",
		reasonTemplate:  "Langkah terbaik sebelum tindakan intensif: %s membantu menganalisa kondisi kulit atau tubuh Anda secara menyeluruh untuk hasil yang aman dan optimal.",
	},
	"general_wellness": {
		key:             "general_wellness",
		area:            "general",
		tagKey:          "CONCERN_GENERAL_CARE",
		optionLabel:     "Perawatan Spesifik & Relaksasi Klinik",
		optionDesc:      "Perawatan pilihan sesuai kebutuhan pribadi Anda di klinik.",
		landingCategory: "wajah_kulit",
		defaultSubtitle: "Perawatan Khusus Klinik",
		reasonTemplate:  "Sesuai preferensi kunjungan Anda, %s menjadi pilihan perawatan yang tepat untuk membantu menjaga kesehatan dan kenyamanan Anda.",
	},
}

var clusterOrder = []string{
	"facial_glow",
	"facial_acne",
	"laser",
	"aging",
	"body_wellness",
	"foot_care",
	"hair_scalp",
	"consultation",
	"general_wellness",
}

func classifyServiceCluster(svc QuizServiceInput) string {
	nameLower := strings.ToLower(strings.TrimSpace(svc.Name))
	catLower := strings.ToLower(strings.TrimSpace(svc.CategoryName))
	descLower := strings.ToLower(strings.TrimSpace(svc.Description))
	text := strings.TrimSpace(nameLower + " " + catLower + " " + descLower)

	isExplicitFace := containsAny(nameLower, "wajah", "face", "facial", "muka")

	// 1. Foot treatments (explicit anatomical match first)
	if containsAny(text, "kaki", "foot", "pedicure", "pedikur", "tumit", "heel", "refleksi", "reflexology", "callus", "kapalan") {
		return "foot_care"
	}

	// 2. Body treatments & Bekam (unless explicitly "bekam wajah" / "totok wajah")
	if !isExplicitFace && containsAny(text, "bekam", "cupping", "hijamah", "tubuh", "body", "badan", "punggung", "massage", "pijat", "urut", "lulur", "slimming", "contour", "cavitation", "lemak", "sauna") {
		return "body_wellness"
	}
	if !isExplicitFace && containsAny(catLower, "body", "tubuh", "wellness", "spa", "bekam") {
		return "body_wellness"
	}

	// 3. Hair & Scalp
	if containsAny(text, "rambut", "hair", "scalp", "kulit kepala", "ketombe", "creambath") {
		return "hair_scalp"
	}

	// 4. Laser & Pigmentation/Pore Rejuvenation
	if containsAny(text, "laser", "blackdoll", "blackdool", "carbon", "ipl", "pico", "ndyag", "flek", "melasma", "pori", "scar", "bopeng", "cauter") {
		return "laser"
	}

	// 5. Anti-Aging, Lifting & Injections
	if containsAny(text, "anti-aging", "anti aging", "aging", "lifting", "hifu", "rf", "setrika wajah", "botox", "filler", "thread", "tanam benang", "kolagen", "collagen", "skin booster", "dna salmon", "injection", "injeksi", "kerut", "rejuve") {
		return "aging"
	}

	// 6. Acne & Sebum Control (Face)
	if containsAny(text, "acne", "jerawat", "komedo", "blemish", "salicylic", "peeling", "beruntusan", "sebum", "ekstraksi") {
		return "facial_acne"
	}

	// 7. Medical Consultation
	if containsAny(text, "consult", "konsul", "analisa", "medical check") {
		return "consultation"
	}

	// 8. Facial / Glow / Hydration / Brightening
	if containsAny(text, "facial", "wajah", "face", "totok", "hydrat", "glow", "bright", "whiten", "oxy", "vit c", "vitamin c", "detox wajah", "microderm", "derma", "meso", "serum", "masker") {
		return "facial_glow"
	}

	// 9. Explicit fallback that does NOT wrongly claim facial glow
	return "general_wellness"
}

func inferSecondaryTag(svc QuizServiceInput, clusterKey string) string {
	text := strings.ToLower(svc.Name + " " + svc.Description)
	if clusterKey == "body_wellness" || clusterKey == "foot_care" {
		if containsAny(text, "bekam", "detox", "detoks", "cupping", "hijamah") {
			return "COND_RELAX_RECOVERY"
		}
		if containsAny(text, "sensit", "lembut", "hydrat", "lembap", "tumit") {
			return "SKIN_SENSITIVE"
		}
		return "SKIN_NORMAL"
	}
	switch {
	case containsAny(text, "sensit", "hydrat", "soothing", "calm", "dry", "kering", "oxy", "gentle"):
		return "SKIN_SENSITIVE"
	case containsAny(text, "acne", "jerawat", "oil", "sebum", "blackdoll", "blackdool", "carbon", "peeling", "pori", "komedo"):
		return "SKIN_OILY"
	default:
		return "SKIN_NORMAL"
	}
}

func inferDurationTag(svc QuizServiceInput) string {
	if svc.DurationMinutes > 0 && svc.DurationMinutes <= 45 {
		return "PREF_EXPRESS"
	}
	return "PREF_RELAX"
}

func containsAny(haystack string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(haystack, n) {
			return true
		}
	}
	return false
}

func buildRulesForClusterServices(grouped map[string][]QuizServiceInput) ([]GeneratedQuizOption, []GeneratedQuizRule) {
	step1Options := make([]GeneratedQuizOption, 0, len(clusterOrder)+1)
	rules := make([]GeneratedQuizRule, 0, 24)
	optSort := 1
	rulePriority := 10
	fallbackAssigned := false

	skinVariants := []string{"SKIN_NORMAL", "SKIN_SENSITIVE", "SKIN_OILY"}

	var firstFace, firstBody, firstFoot *QuizServiceInput

	for _, ck := range clusterOrder {
		clusterSvcs := grouped[ck]
		if len(clusterSvcs) == 0 {
			continue
		}
		meta := knownClusters[ck]
		if meta.area == "face" && firstFace == nil {
			s := clusterSvcs[0]
			firstFace = &s
		}
		if meta.area == "body" && firstBody == nil {
			s := clusterSvcs[0]
			firstBody = &s
		}
		if meta.area == "foot" && firstFoot == nil {
			s := clusterSvcs[0]
			firstFoot = &s
		}

		step1Options = append(step1Options, GeneratedQuizOption{
			Label:       meta.optionLabel,
			Description: meta.optionDesc,
			TagKey:      meta.tagKey,
			SortOrder:   optSort,
		})
		optSort++

		for idx, svc := range clusterSvcs {
			tags := []string{meta.tagKey}
			priority := rulePriority
			if len(clusterSvcs) > 1 {
				if idx == 0 {
					priority = rulePriority + 50
				} else {
					secTag := inferSecondaryTag(svc, ck)
					if idx > 1 && secTag == inferSecondaryTag(clusterSvcs[idx-1], ck) {
						secTag = skinVariants[idx%len(skinVariants)]
					}
					tags = append(tags, secTag, inferDurationTag(svc))
				}
			}

			isFallback := !fallbackAssigned && idx == 0 && (ck == "facial_glow" || ck == "consultation")
			if isFallback {
				fallbackAssigned = true
			}

			rules = append(rules, GeneratedQuizRule{
				Name:                 fmt.Sprintf("Rekomendasi: %s", svc.Name),
				Priority:             priority,
				RequiredTags:         tags,
				RecommendedServiceID: svc.ID,
				CustomHeadline:       fmt.Sprintf("Rekomendasi Terbaik: %s", svc.Name),
				CustomReason:         fmt.Sprintf(meta.reasonTemplate, svc.Name),
				IsFallback:           isFallback,
				LandingCategory:      meta.landingCategory,
				DefaultSubtitle:      meta.defaultSubtitle,
			})
			rulePriority += 10
		}
	}

	// Add Combination option & rule when clinic offers multiple anatomical areas
	if firstFace != nil && (firstBody != nil || firstFoot != nil) {
		var comboPartnerNames []string
		if firstBody != nil {
			comboPartnerNames = append(comboPartnerNames, firstBody.Name)
		}
		if firstFoot != nil {
			comboPartnerNames = append(comboPartnerNames, firstFoot.Name)
		}
		partnerDesc := strings.Join(comboPartnerNames, " / ")

		step1Options = append(step1Options, GeneratedQuizOption{
			Label:       "Kombinasi Menyeluruh: Perawatan Wajah + Tubuh / Kaki",
			Description: fmt.Sprintf("Gabungkan perawatan wajah (%s) dengan relaksasi tubuh/kaki (%s).", firstFace.Name, partnerDesc),
			TagKey:      "CONCERN_COMBO_FULL",
			SortOrder:   optSort,
		})

		rules = append(rules, GeneratedQuizRule{
			Name:                 fmt.Sprintf("Kombinasi: %s + %s", firstFace.Name, partnerDesc),
			Priority:             5,
			RequiredTags:         []string{"CONCERN_COMBO_FULL"},
			RecommendedServiceID: firstFace.ID,
			CustomHeadline:       fmt.Sprintf("Paket Kombinasi: %s + %s", firstFace.Name, partnerDesc),
			CustomReason:         fmt.Sprintf("Untuk kesegaran menyeluruh dari wajah hingga tubuh/kaki, kami merekomendasikan memulai sesi dengan %s lalu dilanjutkan dengan %s. Tulis 'Paket Kombinasi' di catatan booking saat reservasi.", firstFace.Name, partnerDesc),
			IsFallback:           false,
			LandingCategory:      "wajah_kulit",
			DefaultSubtitle:      "Kombinasi Perawatan Menyeluruh",
		})
	}

	if !fallbackAssigned && len(rules) > 0 {
		rules[0].IsFallback = true
	}
	return step1Options, rules
}

// BuildServiceQuizPlan analyzes active clinic services and generates one
// comprehensive Skin Quiz plan covering face, body/bekam, foot, and combinations.
func BuildServiceQuizPlan(services []QuizServiceInput) GeneratedQuizPlan {
	if len(services) == 0 {
		return GeneratedQuizPlan{
			ScenarioName:        "Scenario Default",
			ScenarioDescription: "Scenario bawaan Skin Quiz.",
			ActivateByDefault:   true,
			Questions: []GeneratedQuizQuestion{
				{
					StepOrder:    1,
					QuestionText: "Apa keluhan atau target utama kulit Anda saat ini?",
					Subtitle:     "Pilih fokus utama kulit",
					Options: []GeneratedQuizOption{
						{Label: knownClusters["facial_glow"].optionLabel, Description: knownClusters["facial_glow"].optionDesc, TagKey: knownClusters["facial_glow"].tagKey, SortOrder: 1},
						{Label: knownClusters["laser"].optionLabel, Description: knownClusters["laser"].optionDesc, TagKey: knownClusters["laser"].tagKey, SortOrder: 2},
					},
				},
				{
					StepOrder:    2,
					QuestionText: "Bagaimana kondisi & sensitivitas kulit Anda sehari-hari?",
					Subtitle:     "Identifikasi karakter kulit",
					Options: []GeneratedQuizOption{
						{Label: "Normal / Kombinasi", Description: "Berminyak di area T-zone, normal di pipi.", TagKey: "SKIN_NORMAL", SortOrder: 1},
						{Label: "Kering & Sensitif", Description: "Mudah kemerahan atau terasa tertarik setelah cuci muka.", TagKey: "SKIN_SENSITIVE", SortOrder: 2},
						{Label: "Berminyak / Acne-Prone", Description: "Produksi sebum berlebih dan mudah muncul komedo.", TagKey: "SKIN_OILY", SortOrder: 3},
					},
				},
			},
			Rules: nil,
		}
	}

	grouped := make(map[string][]QuizServiceInput)
	for _, svc := range services {
		ck := classifyServiceCluster(svc)
		grouped[ck] = append(grouped[ck], svc)
	}

	step1Options, rules := buildRulesForClusterServices(grouped)

	questions := []GeneratedQuizQuestion{
		{
			StepOrder:    1,
			QuestionText: "Area & fokus perawatan apa yang paling Anda butuhkan saat ini?",
			Subtitle:     "Pilih sesuai kebutuhan wajah, tubuh/bekam, kaki, atau kombinasi",
			Options:      step1Options,
		},
		{
			StepOrder:    2,
			QuestionText: "Bagaimana kondisi kulit atau tubuh Anda saat ini?",
			Subtitle:     "Membantu memilihkan perawatan yang paling nyaman dan sesuai",
			Options: []GeneratedQuizOption{
				{Label: "Normal / Perawatan Rutin", Description: "Kondisi seimbang, fokus menjaga kesehatan dan kebersihan.", TagKey: "SKIN_NORMAL", SortOrder: 1},
				{Label: "Kering, Sensitif / Butuh Kelembapan", Description: "Mudah kemerahan, terasa kering, atau tumit/kulit kasar.", TagKey: "SKIN_SENSITIVE", SortOrder: 2},
				{Label: "Berminyak, Komedo / Berjerawat", Description: "Produksi minyak berlebih atau pori mudah tersumbat.", TagKey: "SKIN_OILY", SortOrder: 3},
				{Label: "Pegal, Lelah & Butuh Pemulihan / Detoks", Description: "Badan atau kaki terasa lelah dan butuh relaksasi maksimal.", TagKey: "COND_RELAX_RECOVERY", SortOrder: 4},
			},
		},
		{
			StepOrder:    3,
			QuestionText: "Preferensi durasi kunjungan yang Anda inginkan?",
			Subtitle:     "Menyesuaikan waktu luang Anda di klinik",
			Options: []GeneratedQuizOption{
				{Label: "Cepat & Praktis (≤ 45 Menit)", Description: "Cocok untuk jadwal padat namun tetap maksimal.", TagKey: "PREF_EXPRESS", SortOrder: 1},
				{Label: "Intensif & Relaksasi (≥ 60 Menit)", Description: "Perawatan menyeluruh dengan waktu relaksasi lebih lama.", TagKey: "PREF_RELAX", SortOrder: 2},
			},
		},
	}

	return GeneratedQuizPlan{
		ScenarioName:        "Konsultasi Lengkap — Wajah, Tubuh & Kaki",
		ScenarioDescription: "Scenario utama yang memetakan kebutuhan wajah, tubuh/bekam, kaki, dan paket kombinasi secara akurat.",
		ActivateByDefault:   true,
		Questions:           questions,
		Rules:               rules,
	}
}

func buildFocusedScenario(
	name, desc string,
	svcs []QuizServiceInput,
	clusterKey string,
	q1Text, q1Sub string,
	q2Text, q2Sub string,
	q2Opts []GeneratedQuizOption,
) GeneratedQuizPlan {
	opts := make([]GeneratedQuizOption, 0, len(svcs))
	rules := make([]GeneratedQuizRule, 0, len(svcs))

	for idx, svc := range svcs {
		svcCluster := classifyServiceCluster(svc)
		svcMeta := knownClusters[svcCluster]
		tag := fmt.Sprintf("CONCERN_%s_F%d", strings.ToUpper(clusterKey), idx+1)
		optDesc := strings.TrimSpace(svc.Description)
		if optDesc == "" {
			optDesc = fmt.Sprintf("Durasi ±%d menit — %s", svc.DurationMinutes, svcMeta.defaultSubtitle)
		}
		opts = append(opts, GeneratedQuizOption{
			Label:       svc.Name,
			Description: optDesc,
			TagKey:      tag,
			SortOrder:   idx + 1,
		})
		rules = append(rules, GeneratedQuizRule{
			Name:                 fmt.Sprintf("Fokus %s", svc.Name),
			Priority:             (idx + 1) * 10,
			RequiredTags:         []string{tag},
			RecommendedServiceID: svc.ID,
			CustomHeadline:       fmt.Sprintf("Rekomendasi Terbaik: %s", svc.Name),
			CustomReason:         fmt.Sprintf(svcMeta.reasonTemplate, svc.Name),
			IsFallback:           idx == 0,
			LandingCategory:      svcMeta.landingCategory,
			DefaultSubtitle:      svcMeta.defaultSubtitle,
		})
	}

	return GeneratedQuizPlan{
		ScenarioName:        name,
		ScenarioDescription: desc,
		ActivateByDefault:   false,
		Questions: []GeneratedQuizQuestion{
			{
				StepOrder:    1,
				QuestionText: q1Text,
				Subtitle:     q1Sub,
				Options:      opts,
			},
			{
				StepOrder:    2,
				QuestionText: q2Text,
				Subtitle:     q2Sub,
				Options:      q2Opts,
			},
		},
		Rules: rules,
	}
}

// BuildMultiScenarioQuizPlans creates a suite of tailored quiz scenarios
// analyzed from the clinic's active services across Face, Body/Bekam, Foot, and Combinations.
func BuildMultiScenarioQuizPlans(services []QuizServiceInput) []GeneratedQuizPlan {
	mainPlan := BuildServiceQuizPlan(services)
	plans := []GeneratedQuizPlan{mainPlan}
	if len(services) == 0 {
		return plans
	}

	grouped := make(map[string][]QuizServiceInput)
	for _, svc := range services {
		ck := classifyServiceCluster(svc)
		grouped[ck] = append(grouped[ck], svc)
	}

	// Collect face services strictly (excluding body & foot!)
	var faceSvcs []QuizServiceInput
	for _, ck := range []string{"facial_glow", "facial_acne", "laser", "aging", "consultation"} {
		faceSvcs = append(faceSvcs, grouped[ck]...)
	}
	if len(faceSvcs) > 0 {
		plans = append(plans, buildFocusedScenario(
			"Fokus Perawatan Wajah (Facial, Laser, Acne & Anti-Aging)",
			"Scenario khusus perawatan wajah—mulai dari glowing, jerawat, laser pori/flek, hingga anti-aging.",
			faceSvcs,
			"facial_glow",
			"Perawatan wajah mana yang paling sesuai dengan target kulit Anda?",
			"Pilih fokus perawatan wajah",
			"Bagaimana tipe kulit wajah Anda sehari-hari?",
			"Membantu penyesuaian formula wajah",
			[]GeneratedQuizOption{
				{Label: "Normal / Kombinasi", Description: "Berminyak di T-zone, normal di pipi.", TagKey: "SKIN_NORMAL", SortOrder: 1},
				{Label: "Kering & Sensitif", Description: "Mudah kemerahan atau terasa tertarik.", TagKey: "SKIN_SENSITIVE", SortOrder: 2},
				{Label: "Berminyak / Acne-Prone", Description: "Mudah berkomedo dan berjerawat.", TagKey: "SKIN_OILY", SortOrder: 3},
			},
		))
	}

	// Dedicated Body & Bekam Scenario
	bodySvcs := grouped["body_wellness"]
	if len(bodySvcs) > 0 {
		plans = append(plans, buildFocusedScenario(
			"Fokus Perawatan Tubuh & Bekam",
			"Scenario khusus terapi bekam, detoksifikasi tubuh, relaksasi otot, dan perawatan badan.",
			bodySvcs,
			"body_wellness",
			"Layanan tubuh atau terapi bekam mana yang Anda butuhkan?",
			"Pilih fokus pemulihan tubuh & bekam",
			"Apa keluhan utama tubuh Anda saat ini?",
			"Menyesuaikan intensitas terapi tubuh",
			[]GeneratedQuizOption{
				{Label: "Pegal, Lelah & Sirkulasi Kurang Lancar", Description: "Butuh terapi bekam atau relaksasi otot punggung/badan.", TagKey: "COND_RELAX_RECOVERY", SortOrder: 1},
				{Label: "Detoksifikasi & Kebugaran Rutin", Description: "Menjaga stamina, kebugaran, dan kebersihan tubuh.", TagKey: "SKIN_NORMAL", SortOrder: 2},
				{Label: "Pengencangan & Kontur Tubuh", Description: "Fokus merawat kekencangan area tubuh tertentu.", TagKey: "PREF_RELAX", SortOrder: 3},
			},
		))
	}

	// Dedicated Foot Care Scenario
	footSvcs := grouped["foot_care"]
	if len(footSvcs) > 0 {
		plans = append(plans, buildFocusedScenario(
			"Fokus Perawatan Kaki (Foot Care & Refleksi)",
			"Scenario khusus kesehatan kaki, tumit halus, perawatan kuku, dan relaksasi kaki.",
			footSvcs,
			"foot_care",
			"Perawatan kaki mana yang paling Anda butuhkan?",
			"Pilih fokus perawatan kaki",
			"Apa kondisi kaki Anda saat ini?",
			"Menyesuaikan fokus tindakan di area kaki",
			[]GeneratedQuizOption{
				{Label: "Tumit Kering, Kasar / Pecah-Pecah", Description: "Butuh perawatan kelembapan dan penghalusan tumit.", TagKey: "SKIN_SENSITIVE", SortOrder: 1},
				{Label: "Kaki Pegal & Lelah Seharian", Description: "Butuh pijat refleksi dan relaksasi kaki.", TagKey: "COND_RELAX_RECOVERY", SortOrder: 2},
				{Label: "Perawatan Kebersihan & Kuku Rutin", Description: "Menjaga kaki tetap bersih, sehat, dan terawat.", TagKey: "SKIN_NORMAL", SortOrder: 3},
			},
		))
	}

	// Dedicated Combination Scenario (when clinic has >= 2 areas among Face, Body, Foot)
	if len(faceSvcs) > 0 && (len(bodySvcs) > 0 || len(footSvcs) > 0) {
		var comboOpts []GeneratedQuizOption
		var comboRules []GeneratedQuizRule
		sortIdx := 1

		if len(bodySvcs) > 0 {
			comboOpts = append(comboOpts, GeneratedQuizOption{
				Label:       fmt.Sprintf("Kombinasi Wajah + Tubuh (%s & %s)", faceSvcs[0].Name, bodySvcs[0].Name),
				Description: "Wajah tampil cerah terawat sekaligus tubuh segar dengan terapi bekam/body treatment.",
				TagKey:      "CONCERN_COMBO_FACE_BODY",
				SortOrder:   sortIdx,
			})
			comboRules = append(comboRules, GeneratedQuizRule{
				Name:                 fmt.Sprintf("Kombinasi Wajah + Tubuh: %s & %s", faceSvcs[0].Name, bodySvcs[0].Name),
				Priority:             10,
				RequiredTags:         []string{"CONCERN_COMBO_FACE_BODY"},
				RecommendedServiceID: faceSvcs[0].ID,
				CustomHeadline:       fmt.Sprintf("Paket Kombinasi: %s + %s", faceSvcs[0].Name, bodySvcs[0].Name),
				CustomReason:         fmt.Sprintf("Kombinasi ideal untuk wajah dan kebugaran tubuh: awali dengan %s untuk kulit wajah, lalu lanjutkan %s untuk relaksasi & detoks tubuh.", faceSvcs[0].Name, bodySvcs[0].Name),
				IsFallback:           true,
				LandingCategory:      "wajah_kulit",
				DefaultSubtitle:      "Kombinasi Wajah & Tubuh",
			})
			sortIdx++
		}

		if len(footSvcs) > 0 {
			comboOpts = append(comboOpts, GeneratedQuizOption{
				Label:       fmt.Sprintf("Kombinasi Wajah + Kaki (%s & %s)", faceSvcs[0].Name, footSvcs[0].Name),
				Description: "Perawatan wajah sekaligus memanjakan dan merawat kesehatan kaki Anda.",
				TagKey:      "CONCERN_COMBO_FACE_FOOT",
				SortOrder:   sortIdx,
			})
			comboRules = append(comboRules, GeneratedQuizRule{
				Name:                 fmt.Sprintf("Kombinasi Wajah + Kaki: %s & %s", faceSvcs[0].Name, footSvcs[0].Name),
				Priority:             20,
				RequiredTags:         []string{"CONCERN_COMBO_FACE_FOOT"},
				RecommendedServiceID: faceSvcs[0].ID,
				CustomHeadline:       fmt.Sprintf("Paket Kombinasi: %s + %s", faceSvcs[0].Name, footSvcs[0].Name),
				CustomReason:         fmt.Sprintf("Perawatan lengkap atas hingga bawah: padukan %s untuk wajah dengan %s agar kaki kembali halus dan rileks.", faceSvcs[0].Name, footSvcs[0].Name),
				IsFallback:           len(comboRules) == 0,
				LandingCategory:      "wajah_kulit",
				DefaultSubtitle:      "Kombinasi Wajah & Kaki",
			})
			sortIdx++
		}

		if len(bodySvcs) > 0 && len(footSvcs) > 0 {
			comboOpts = append(comboOpts, GeneratedQuizOption{
				Label:       fmt.Sprintf("Kombinasi Tubuh + Kaki (%s & %s)", bodySvcs[0].Name, footSvcs[0].Name),
				Description: "Fokus relaksasi total dari badan/bekam hingga perawatan kaki.",
				TagKey:      "CONCERN_COMBO_BODY_FOOT",
				SortOrder:   sortIdx,
			})
			comboRules = append(comboRules, GeneratedQuizRule{
				Name:                 fmt.Sprintf("Kombinasi Tubuh + Kaki: %s & %s", bodySvcs[0].Name, footSvcs[0].Name),
				Priority:             30,
				RequiredTags:         []string{"CONCERN_COMBO_BODY_FOOT"},
				RecommendedServiceID: bodySvcs[0].ID,
				CustomHeadline:       fmt.Sprintf("Paket Relaksasi: %s + %s", bodySvcs[0].Name, footSvcs[0].Name),
				CustomReason:         fmt.Sprintf("Pilihan tepat untuk pemulihan fisik menyeluruh: kombinasikan %s dengan %s dalam satu kunjungan klinik.", bodySvcs[0].Name, footSvcs[0].Name),
				IsFallback:           false,
				LandingCategory:      "pembentukan_tubuh",
				DefaultSubtitle:      "Kombinasi Tubuh & Kaki",
			})
		}

		plans = append(plans, GeneratedQuizPlan{
			ScenarioName:        "Fokus Paket Kombinasi (Wajah, Tubuh & Kaki)",
			ScenarioDescription: "Scenario khusus untuk klien yang ingin menggabungkan perawatan wajah, tubuh/bekam, dan kaki dalam satu kunjungan.",
			ActivateByDefault:   false,
			Questions: []GeneratedQuizQuestion{
				{
					StepOrder:    1,
					QuestionText: "Kombinasi perawatan mana yang paling Anda inginkan hari ini?",
					Subtitle:     "Pilih kombinasi sesuai kebutuhan Anda",
					Options:      comboOpts,
				},
				{
					StepOrder:    2,
					QuestionText: "Apa tujuan utama Anda mengambil paket kombinasi?",
					Subtitle:     "Menyesuaikan urutan & kenyamanan sesi",
					Options: []GeneratedQuizOption{
						{Label: "Tampil Segar untuk Acara Spesial", Description: "Fokus hasil maksimal di wajah sekaligus tubuh rileks.", TagKey: "SKIN_NORMAL", SortOrder: 1},
						{Label: "Me-Time & Pemulihan Setelah Lelah Beraktivitas", Description: "Mengutamakan relaksasi tubuh, bekam, dan kaki.", TagKey: "COND_RELAX_RECOVERY", SortOrder: 2},
					},
				},
			},
			Rules: comboRules,
		})
	}

	return plans
}
