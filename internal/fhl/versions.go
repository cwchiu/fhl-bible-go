package fhl

// BibleVersion describes one FHL Bible translation.
type BibleVersion struct {
	Code     string `json:"code"`     // FHL version parameter value
	Name     string `json:"name"`     // Human-readable translation name
	Category string `json:"category"` // Grouping for display (中文譯本, 英文, 原文, ...)
}

// KnownVersions lists the FHL translation codes shown on https://bible.fhl.net/index.html
// (94 versions, captured 2026-12-20) plus the "org" alias. Rare or partial
// translations are listed as-is with no special handling.
// The default version used by qb.php is "nstrunv" (not in the homepage list).
// "org" is a CLI alias that selects the original-language text automatically:
// BHS Hebrew (bhs) for Old Testament books (1–39) and interlinear Greek
// (interubs4) for New Testament books (40–66).
// "cbol" (原文直譯) is grouped under 中文譯本 because its text is a Chinese rendering.
var KnownVersions = []BibleVersion{
	{"unv", "和合本", "中文譯本"},
	{"rcuv", "和合本2010", "中文譯本"},
	{"tcv95", "現代中文譯本1995版", "中文譯本"},
	{"tcv2019", "現代中文譯本2019版", "中文譯本"},
	{"wcb", "環球", "中文譯本"},
	{"ncv", "新譯本", "中文譯本"},
	{"csb", "中文標準譯本", "中文譯本"},
	{"recover", "恢復本", "中文譯本"},
	{"lcc", "呂振中譯本", "中文譯本"},
	{"ofm", "思高譯本", "中文譯本"},
	{"cnet", "CNET", "中文譯本"},
	{"cccbst", "四福音書共同譯本", "中文譯本"},
	{"wlun", "深文理和合本", "珍本"},
	{"ddv", "委辦譯本", "珍本"},
	{"nt1864", "新遺詔聖經", "珍本"},
	{"mor1823", "新遺詔聖經", "珍本"},
	{"cumv", "官話和合本", "珍本"},
	{"pmb", "北京官話譯本", "珍本"},
	{"cuwv", "文理和合本", "珍本"},
	{"cuwve", "淺文理和合本", "珍本"},
	{"cwang", "王元德官話", "珍本"},
	{"orthdox", "俄羅斯正教文理譯本", "珍本"},
	{"basset", "白日昇徐約翰文理譯本", "珍本"},
	{"mormil", "神天聖書", "珍本"},
	{"wdv", "委辦譯本", "珍本"},
	{"ssewb", "施約瑟淺文理聖經", "珍本"},
	{"marwb", "馬殊曼－拉撒文理譯本", "珍本"},
	{"goddwb", "高德文理譯本", "珍本"},
	{"hudsonwb", "胡德邁文理譯本", "珍本"},
	{"deanwb", "粦為仁文理譯本", "珍本"},
	{"cmxuhsb", "徐匯新譯福音", "珍本"},
	{"cwangdmm", "王多默聖史宗徒行實", "珍本"},
	{"cwmgbm", "四人小組譯本", "珍本"},
	{"cwfaubsb", "聖保祿書翰並數位宗徒涵牘", "珍本"},
	{"cwjdsb", "德如瑟四史聖經譯註", "珍本"},
	{"cwkfag", "郭實臘新舊遺詔聖書", "珍本"},
	{"cwliwysb", "宗徒大事錄和新經譯義", "珍本"},
	{"cwmxb", "馬相伯救世福音", "珍本"},
	{"cwont", "俄羅斯正教新遺詔聖經", "珍本"},
	{"cwplbsb", "新經公函與默示錄", "珍本"},
	{"cwtaiping", "太平天國譯本", "珍本"},
	{"cxubinwsb", "許彬文四史全編", "珍本"},
	{"cogorw", "高連茨基聖詠經", "珍本"},
	{"cbol", "原文直譯", "中文譯本"},
	{"niv2011", "NIV", "英文"},
	{"esv", "ESV", "英文"},
	{"kjv", "欽定本", "英文"},
	{"bbe", "BBE", "英文"},
	{"asv", "ASV", "英文"},
	{"web", "WEB", "英文"},
	{"darby", "Darby", "英文"},
	{"erv", "ERV", "英文"},
	{"uwh", "WH", "原文"},
	{"gnt6", "UBS6", "原文"},
	{"ubs5", "UBS5", "原文"},
	{"ubs4", "UBS4", "原文"},
	{"interubs4", "希臘文原文", "原文"},
	{"bhs", "希伯來原文", "原文"},
	{"ttvhl2021", "現代台語漢字2021版", "台語"},
	{"ttvcl2021", "現代台語羅馬字2021版", "台語"},
	{"tghg", "聖經公會巴克禮台漢", "台語"},
	{"tte", "現代台語全羅2013版(詩、箴)", "台語"},
	{"ttvh", "現代台語漢字2013版(詩、箴)", "台語"},
	{"thv2e", "現代客語全羅", "客語"},
	{"thv12h", "現代客語漢字", "客語"},
	{"bklcl", "巴克禮全羅", "台語"},
	{"bklhl", "巴克禮漢羅", "台語"},
	{"apskcl", "紅皮聖經全羅", "台語"},
	{"apskhl", "紅皮聖經漢羅", "台語"},
	{"sgebklcl", "全民台語聖經全羅", "台語"},
	{"sgebklhl", "全民台語聖經漢羅", "台語"},
	{"hakka", "汕頭客語", "客語"},
	{"bunun", "布農語", "原住民族語"},
	{"pinuyan", "卑南語", "原住民族語"},
	{"tsou", "鄒語", "原住民族語"},
	{"tru", "太魯閣語", "原住民族語"},
	{"rukai", "魯凱語", "原住民族語"},
	{"tay", "泰雅爾語", "原住民族語"},
	{"sed", "賽德克族Tgdaya語", "原住民族語"},
	{"amis2", "阿美語2019(詩、箴)", "原住民族語"},
	{"ams", "阿美語1997", "原住民族語"},
	{"ttnt94", "達悟語", "原住民族語"},
	{"wanshandia", "萬山魯凱語馬可", "原住民族語"},
	{"maolindia", "茂林魯凱語馬可", "原住民族語"},
	{"tonadia", "多納魯凱語馬可", "原住民族語"},
	{"korean", "韓文", "外語"},
	{"baru", "印尼", "外語"},
	{"ind1985", "舊印尼", "外語"},
	{"vietnamese", "越南", "外語"},
	{"russian", "俄文", "外語"},
	{"jp", "日語", "外語"},
	{"tibet", "藏語", "外語"},
	{"cvul", "武加大", "外語"},
	{"nvul", "新武加大", "外語"},
	{"org", "原文 (舊約: BHS 希伯來文, 新約: UBS6 希臘文)", "原文"},
}

// VersionCategories returns the distinct categories in first-appearance order.
func VersionCategories() []string {
	seen := map[string]bool{}
	var cats []string
	for _, v := range KnownVersions {
		if !seen[v.Category] {
			seen[v.Category] = true
			cats = append(cats, v.Category)
		}
	}
	return cats
}

// FilterVersions returns versions in the given category (all when empty).
// The second result reports whether the category is valid.
func FilterVersions(category string) ([]BibleVersion, bool) {
	if category == "" {
		return KnownVersions, true
	}
	var out []BibleVersion
	for _, v := range KnownVersions {
		if v.Category == category {
			out = append(out, v)
		}
	}
	return out, out != nil
}
