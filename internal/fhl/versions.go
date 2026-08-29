package fhl

// BibleVersion describes one FHL Bible translation.
type BibleVersion struct {
	Code string // FHL version parameter value
	Name string // Human-readable translation name
}

// KnownVersions lists the FHL qb.php translation codes with their display names.
// The default version used by qb.php is "nstrunv".
// "org" is a CLI alias that selects the original-language text automatically:
// BHS Hebrew (bhs) for Old Testament books (1–39) and interlinear Greek
// (interubs4) for New Testament books (40–66).
var KnownVersions = []BibleVersion{
	{"unv", "和合本"},
	{"rcuv", "和合本2010"},
	{"tcv2019", "現代中文譯本2019版"},
	{"wcb", "環球"},
	{"ncv", "新譯本"},
	{"csb", "中文標準譯本"},
	{"recover", "恢復本"},
	{"ofm", "思高譯本"},
	{"lcc", "呂振中譯本"},
	{"cbol", "原文直譯"},
	{"esv", "ESV"},
	{"kjv", "KJV"},
	{"bbe", "BBE"},
	{"web", "WEB"},
	{"asv", "ASV"},
	{"darby", "Darby"},
	{"erv", "ERV"},
	{"org", "原文 (舊約: BHS 希伯來文, 新約: UBS6 希臘文)"},
}
