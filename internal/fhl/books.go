package fhl

import (
	"strconv"
	"strings"
)

// Book holds the identifying information for one canonical Bible book.
type Book struct {
	ID      int    `json:"id"`       // 1-66, used as the --book flag value
	English string `json:"english"`  // standard English full name
	Engs    string `json:"engs"`     // FHL short English abbreviation
	Chinese string `json:"chineses"` // FHL Chinese abbreviation (chineses)
}

// AllBooks is the complete ordered list of the 66 canonical Bible books.
// The slice index is zero-based; Book.ID matches the FHL bid parameter (1-66).
// Engs values follow the official FHL listall.html column-2 abbreviations.
var AllBooks = []Book{
	{1, "Genesis", "Gen", "創"},
	{2, "Exodus", "Ex", "出"},
	{3, "Leviticus", "Lev", "利"},
	{4, "Numbers", "Num", "民"},
	{5, "Deuteronomy", "Deut", "申"},
	{6, "Joshua", "Josh", "書"},
	{7, "Judges", "Judg", "士"},
	{8, "Ruth", "Ruth", "得"},
	{9, "1 Samuel", "1 Sam", "撒上"},
	{10, "2 Samuel", "2 Sam", "撒下"},
	{11, "1 Kings", "1 Kin", "王上"},
	{12, "2 Kings", "2 Kin", "王下"},
	{13, "1 Chronicles", "1 Chr", "代上"},
	{14, "2 Chronicles", "2 Chr", "代下"},
	{15, "Ezra", "Ezra", "拉"},
	{16, "Nehemiah", "Neh", "尼"},
	{17, "Esther", "Esth", "斯"},
	{18, "Job", "Job", "伯"},
	{19, "Psalms", "Ps", "詩"},
	{20, "Proverbs", "Prov", "箴"},
	{21, "Ecclesiastes", "Eccl", "傳"},
	{22, "Song of Solomon", "Song", "歌"},
	{23, "Isaiah", "Is", "賽"},
	{24, "Jeremiah", "Jer", "耶"},
	{25, "Lamentations", "Lam", "哀"},
	{26, "Ezekiel", "Ezek", "結"},
	{27, "Daniel", "Dan", "但"},
	{28, "Hosea", "Hos", "何"},
	{29, "Joel", "Joel", "珥"},
	{30, "Amos", "Amos", "摩"},
	{31, "Obadiah", "Obad", "俄"},
	{32, "Jonah", "Jon", "拿"},
	{33, "Micah", "Mic", "彌"},
	{34, "Nahum", "Nah", "鴻"},
	{35, "Habakkuk", "Hab", "哈"},
	{36, "Zephaniah", "Zeph", "番"},
	{37, "Haggai", "Hag", "該"},
	{38, "Zechariah", "Zech", "亞"},
	{39, "Malachi", "Mal", "瑪"},
	{40, "Matthew", "Matt", "太"},
	{41, "Mark", "Mark", "可"},
	{42, "Luke", "Luke", "路"},
	{43, "John", "John", "約"},
	{44, "Acts", "Acts", "徒"},
	{45, "Romans", "Rom", "羅"},
	{46, "1 Corinthians", "1 Cor", "林前"},
	{47, "2 Corinthians", "2 Cor", "林後"},
	{48, "Galatians", "Gal", "加"},
	{49, "Ephesians", "Eph", "弗"},
	{50, "Philippians", "Phil", "腓"},
	{51, "Colossians", "Col", "西"},
	{52, "1 Thessalonians", "1 Thess", "帖前"},
	{53, "2 Thessalonians", "2 Thess", "帖後"},
	{54, "1 Timothy", "1 Tim", "提前"},
	{55, "2 Timothy", "2 Tim", "提後"},
	{56, "Titus", "Titus", "多"},
	{57, "Philemon", "Philem", "門"},
	{58, "Hebrews", "Heb", "來"},
	{59, "James", "James", "雅"},
	{60, "1 Peter", "1 Pet", "彼前"},
	{61, "2 Peter", "2 Pet", "彼後"},
	{62, "1 John", "1 John", "約一"},
	{63, "2 John", "2 John", "約二"},
	{64, "3 John", "3 John", "約三"},
	{65, "Jude", "Jude", "猶"},
	{66, "Revelation", "Rev", "啟"},
}

// BookByEngs returns the book with the given FHL English abbreviation.
func BookByEngs(engs string) (Book, bool) {
	for _, book := range AllBooks {
		if book.Engs == engs {
			return book, true
		}
	}
	return Book{}, false
}

// ParseBook resolves a canonical book by ID ("8"), Chinese abbreviation
// （得）, English name (Ruth), or FHL English abbreviation (Ruth, Gen).
// English matching is case-insensitive.
func ParseBook(name string) (Book, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Book{}, false
	}
	if id, err := strconv.Atoi(name); err == nil {
		if id >= 1 && id <= len(AllBooks) {
			return AllBooks[id-1], true
		}
		return Book{}, false
	}
	for _, book := range AllBooks {
		if name == book.Chinese ||
			strings.EqualFold(name, book.English) ||
			strings.EqualFold(name, book.Engs) {
			return book, true
		}
	}
	return Book{}, false
}
