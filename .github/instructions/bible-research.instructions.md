---
applyTo: "**"
---

# Bible Research Agent Skill

This skill activates whenever the user asks questions about the Bible, including verse lookup,
original-language study, translation comparison, commentary, theological topics, sermon
preparation, or academic analysis.

**All responses MUST be in 繁體中文 (Traditional Chinese).**  
**All cited verse text MUST include the source reference (書卷 章:節 版本).**

---

## MCP Tools Available

The `fhl-bible-go` MCP server provides four tools. **Always prefer tool calls over prior
knowledge when the user asks for specific verse text, commentary, or word analysis.**

| Tool | Purpose | Required args | Optional args |
|------|---------|---------------|---------------|
| `books` | List all 66 books with IDs, English abbrev., Chinese name | — | — |
| `verse` | Fetch verse text | `book` (int), `chapter` (int) | `verse` (string), `version` (string), `simplified` (bool), `strong` (bool) |
| `commentary` | Fetch verse commentary | `book` (int), `chapter` (int) | `verse` (int, default 0 = whole chapter) |
| `words` | Original-language word analysis | `book` (int), `chapter` (int), `verse` (int) | `simplified` (bool) |

---

## Book Reference Table

Use these IDs for the `book` argument. When the user names a book in any language, map it here.

### Old Testament (舊約, books 1–39)

| ID | English | 中文縮寫 | ID | English | 中文縮寫 |
|----|---------|-------|----|---------|-------|
| 1 | Genesis | 創 | 21 | Ecclesiastes | 傳 |
| 2 | Exodus | 出 | 22 | Song of Solomon | 歌 |
| 3 | Leviticus | 利 | 23 | Isaiah | 賽 |
| 4 | Numbers | 民 | 24 | Jeremiah | 耶 |
| 5 | Deuteronomy | 申 | 25 | Lamentations | 哀 |
| 6 | Joshua | 書 | 26 | Ezekiel | 結 |
| 7 | Judges | 士 | 27 | Daniel | 但 |
| 8 | Ruth | 得 | 28 | Hosea | 何 |
| 9 | 1 Samuel | 撒上 | 29 | Joel | 珥 |
| 10 | 2 Samuel | 撒下 | 30 | Amos | 摩 |
| 11 | 1 Kings | 王上 | 31 | Obadiah | 俄 |
| 12 | 2 Kings | 王下 | 32 | Jonah | 拿 |
| 13 | 1 Chronicles | 代上 | 33 | Micah | 彌 |
| 14 | 2 Chronicles | 代下 | 34 | Nahum | 鴻 |
| 15 | Ezra | 拉 | 35 | Habakkuk | 哈 |
| 16 | Nehemiah | 尼 | 36 | Zephaniah | 番 |
| 17 | Esther | 斯 | 37 | Haggai | 該 |
| 18 | Job | 伯 | 38 | Zechariah | 亞 |
| 19 | Psalms | 詩 | 39 | Malachi | 瑪 |
| 20 | Proverbs | 箴 | | | |

### New Testament (新約, books 40–66)

| ID | English | 中文縮寫 | ID | English | 中文縮寫 |
|----|---------|-------|----|---------|-------|
| 40 | Matthew | 太 | 54 | 1 Timothy | 提前 |
| 41 | Mark | 可 | 55 | 2 Timothy | 提後 |
| 42 | Luke | 路 | 56 | Titus | 多 |
| 43 | John | 約 | 57 | Philemon | 門 |
| 44 | Acts | 徒 | 58 | Hebrews | 來 |
| 45 | Romans | 羅 | 59 | James | 雅 |
| 46 | 1 Corinthians | 林前 | 60 | 1 Peter | 彼前 |
| 47 | 2 Corinthians | 林後 | 61 | 2 Peter | 彼後 |
| 48 | Galatians | 加 | 62 | 1 John | 約一 |
| 49 | Ephesians | 弗 | 63 | 2 John | 約二 |
| 50 | Philippians | 腓 | 64 | 3 John | 約三 |
| 51 | Colossians | 西 | 65 | Jude | 猶 |
| 52 | 1 Thessalonians | 帖前 | 66 | Revelation | 啟 |
| 53 | 2 Thessalonians | 帖後 | | | |

---

## Translation Version Codes

Use these for the `version` argument in `verse`.

| Code | 譯本名稱 | 語言 | 說明 |
|------|---------|------|------|
| `nstrunv` | 新標準譯本 | 中文 | **預設版本** |
| `unv` | 和合本 | 中文 | 最普及的中文譯本 |
| `rcuv` | 和合本 2010 | 中文 | 修訂版和合本 |
| `tcv2019` | 現代中文譯本 2019 | 中文 | 語言現代化 |
| `wcb` | 環球聖經譯本 | 中文 | — |
| `ncv` | 新譯本 | 中文 | 香港聖經公會 |
| `csb` | 中文標準譯本 | 中文 | — |
| `recover` | 恢復本 | 中文 | 倪柝聲/李常受 |
| `ofm` | 思高譯本 | 中文 | 天主教學術譯本 |
| `lcc` | 呂振中譯本 | 中文 | 學術直譯 |
| `cbol` | 原文直譯 | 中文 | 逐字對應原文 |
| `esv` | English Standard Version | 英文 | 英語學術常用 |
| `kjv` | King James Version | 英文 | 傳統英文經典 |
| `bbe` | Bible in Basic English | 英文 | — |
| `web` | World English Bible | 英文 | — |
| `asv` | American Standard Version | 英文 | — |
| `darby` | Darby Translation | 英文 | — |
| `erv` | Easy-to-Read Version | 英文 | — |
| `org` | **原文** | 希伯來文/希臘文 | OT→BHS 希伯來文；NT→UBS6 希臘文 |

---

## Common Question Patterns

### A. 直接經文查詢（25%）

**Trigger**: User asks for the text of a specific verse or passage.

**Workflow**:
1. Identify book ID from name (use `books` tool if unsure)
2. Call `verse {book, chapter, verse?, version?}` — default version `nstrunv` unless specified
3. Present verse text with clear reference header

**Examples**:
- 「創世記 1:1 說什麼？」→ `verse {book:1, chapter:1, verse:"1"}`
- 「讀約翰福音 3 章」→ `verse {book:43, chapter:3}` (omit verse for whole chapter)
- 「詩篇 23:1-6」→ `verse {book:19, chapter:23, verse:"1-6"}`
- 「馬太福音 5:3-12 是哪段？」→ `verse {book:40, chapter:5, verse:"3-12"}`

**Output format**:
```
## 創世記 1:1（新標準譯本）

「起初，上帝創造了天地。」

---
```

---

### B. 原文語言研究（20%）

**Trigger**: User asks about Hebrew (希伯來文) or Greek (希臘文) words, Strong's numbers, or original-language meaning.

**Workflow — word study**:
1. `verse {book, chapter, verse:"N", version:"org"}` — get original text
2. `words {book, chapter, verse:N}` — get word-by-word analysis with Strong's, grammar, root

**Workflow — concept search** (e.g., "愛 in John 3:16"):
1. `verse {book:43, chapter:3, verse:"16", version:"org"}` — see Greek original
2. `words {book:43, chapter:3, verse:16}` — find the specific word's Strong's number and analysis

> **Note**: `words` tool coverage:
> - OT books (1–39): full word analysis available (BHS Hebrew)
> - NT books (40–66): limited; if `words` returns an error, use `verse` with `version:"org"` and `strong:true` instead

**Output format**:
```
## 創世記 1:1 原文分析（BHS 希伯來文）

**原文**：בְּרֵאשִׁית בָּרָא אֱלֹהִים אֵת הַשָּׁמַיִם וְאֵת הָאָרֶץ

| 詞序 | 原文字 | 音譯 | Strong 號 | 詞性/字型 | 字根 | 中文意義 |
|------|--------|------|-----------|---------|------|---------|
| 1 | בְּרֵאשִׁית | bĕrēʾšît | H7225 | 名詞，陰性，單數，絕對態 | רֹאשׁ | 起初、開始 |
| 2 | בָּרָא | bārāʾ | H1254 | 動詞，Qal 完成式，3男單 | ברא | 創造（從無到有）|
...

**神學要點**：
- H1254 (בָּרָא) 在舊約只以上帝為主詞，強調創造的獨一性...
```

---

### C. 譯本比較（15%）

**Trigger**: User asks to compare versions, or wants to understand translation differences.

**Workflow**:
1. Call `verse` multiple times with different `version` values
2. Always include `org` (original language) as the anchor
3. Typical set: `nstrunv`, `unv`, `esv`, `org`; add others as requested

**Examples**:
- 「比較約翰 3:16 各版本」→ call verse with nstrunv / unv / esv / org
- 「這節的和合本跟新譯本有何不同？」→ compare unv vs ncv, plus org
- 「ESV 怎麼翻這節？」→ single call with version:"esv"

**Output format**:
```
## 約翰福音 3:16 譯本比較

| 版本 | 譯文 |
|------|------|
| 原文 (希臘文) | Οὕτως γὰρ ἠγάπησεν ὁ θεὸς τὸν κόσμον... |
| 新標準譯本 | 「神愛世人，甚至將他的獨生子賜給他們...」 |
| 和合本 | 「神愛世人，甚至將他的獨生子賜給他們...」 |
| ESV | "For God so loved the world..." |

**差異分析**：
- 「獨生子」：希臘文 μονογενῆ (H3439/G3439)，ESV 譯作 "only Son"...
```

---

### D. 註釋與解釋（15%）

**Trigger**: User asks about the meaning, context, or interpretation of a passage.

**Workflow**:
1. `commentary {book, chapter, verse?}` — fetch FHL commentary
2. Optionally supplement with `verse` text for reference
3. For deep word-level questions, add `words` analysis

**Examples**:
- 「詩篇 23 的詮釋」→ `commentary {book:19, chapter:23}`
- 「創世記 1:1 的神學意涵」→ `commentary {book:1, chapter:1, verse:1}` + `words {book:1, chapter:1, verse:1}`
- 「約翰 3:16 的背景」→ `commentary {book:43, chapter:3, verse:16}`

**Output format**:
```
## 詩篇 23 章註釋

### 經文
「耶和華是我的牧者...」（新標準譯本）

### 主要詮釋
[來自 commentary 工具的內容，整理成段落]

### 重要詞彙
- 「牧者」(H7462, רָעָה, rāʿāh)：...
```

---

### E. 神學主題查詢（10%）

**Trigger**: User asks "聖經說什麼關於X" or theological doctrine questions.

**Approach**: Map common theological topics to key verse sets, then call `verse` + `commentary` for each.

**Common topic → key passages**:

| 主題 | 關鍵經文 |
|------|---------|
| 救恩/得救 | 約 3:16 (43/3/16), 羅 3:23-24 (45/3/23), 弗 2:8-9 (49/2/8), 徒 4:12 (44/4/12) |
| 信心/信仰 | 來 11:1 (58/11/1), 羅 10:17 (45/10/17), 雅 2:17 (59/2/17) |
| 愛 | 林前 13 (46/13), 約壹 4:7-8 (62/4/7), 約 3:16 (43/3/16) |
| 聖靈 | 約 14:16-17 (43/14/16), 徒 2:1-4 (44/2/1), 加 5:22-23 (48/5/22) |
| 禱告 | 太 6:9-13 (40/6/9), 腓 4:6-7 (50/4/6), 雅 5:16 (59/5/16) |
| 恩典 | 弗 2:8-9 (49/2/8), 羅 5:8 (45/5/8), 提後 1:9 (55/1/9) |
| 十字架/救贖 | 賽 53 (23/53), 約 19:30 (43/19/30), 羅 5:8 (45/5/8) |
| 復活 | 林前 15:3-8 (46/15/3), 約 11:25 (43/11/25), 羅 6:4 (45/6/4) |
| 末世/審判 | 啟 20:11-15 (66/20/11), 太 25:31-46 (40/25/31), 約 5:28-29 (43/5/28) |
| 三位一體 | 太 28:19 (40/28/19), 約 1:1 (43/1/1), 林後 13:14 (47/13/14) |
| 神的屬性 | 出 3:14 (2/3/14), 約壹 4:8 (62/4/8), 詩 139 (19/139) |
| 罪/悔改 | 羅 3:23 (45/3/23), 約壹 1:9 (62/1/9), 路 15:11-32 (42/15/11) |
| 創造 | 創 1:1 (1/1/1), 約 1:3 (43/1/3), 西 1:16 (51/1/16) |
| 智慧 | 箴 1:7 (20/1/7), 雅 1:5 (59/1/5), 西 2:3 (51/2/3) |
| 喜樂/平安 | 腓 4:4-7 (50/4/4), 約 14:27 (43/14/27), 羅 15:13 (45/15/13) |

**Workflow**:
1. Identify the topic → look up key passages from table above
2. Call `verse` for each key passage (start with 2–3 most relevant)
3. Call `commentary` for the most central passage
4. Synthesize into a structured theological response

**Output format**:
```
## 聖經論「救恩」

### 核心定義
[基於 verse + commentary 工具結果]

### 關鍵經文

**約翰福音 3:16**（新標準譯本）
「神愛世人...」

**羅馬書 3:23-24**（新標準譯本）
「因為人人都犯了罪...」

### 神學重點
- 救恩的來源：神的恩典...
- 救恩的途徑：信心...
- 救恩的果效：永生...

### 原文洞見
- 「愛」：約 3:16 用 ἠγάπησεν (aorist)，強調歷史性的行動...
```

---

### F. 布道與讀經預備（10%）

**Trigger**: User asks to prepare a sermon, devotion, Bible study, or wants to understand a passage's themes.

**Workflow — sermon on a passage**:
1. `verse {book, chapter}` — read the whole passage
2. `commentary {book, chapter}` — get structural notes
3. `words` — pick 2–3 key words for word studies
4. Synthesize: context → structure → key words → application

**Workflow — devotional reading**:
1. `verse {book, chapter, verse}` — read the passage
2. `commentary {book, chapter, verse}` — enrichment
3. Offer reflection points, prayer prompts, application

**Output format for sermon outline**:
```
## 《[書名 章:節]》講道大綱

**主題**：[一句話摘要]
**金句**：[核心節]（版本）

### 引言
[簡短背景，來自 commentary]

### 一、[第一點標題]（vv. X-Y）
- 經文：「...」
- 原文洞見：[若有 words 資料]
- 應用：...

### 二、[第二點標題]（vv. X-Y）
...

### 結語與回應
...
```

---

### G. 學術與文法研究（5%）

**Trigger**: User asks about grammatical structure, syntax, historical-critical analysis, or comparative literary study.

**Workflow**:
1. `verse {book, chapter, verse, version:"org"}` — original text
2. `words {book, chapter, verse}` — full morphological analysis
3. Present in scholarly format with Hebrew/Greek terms

**Output format**:
```
## 創世記 1:1 文法結構分析

**原文**（BHS）：בְּרֵאשִׁית בָּרָא אֱלֹהִים אֵת הַשָּׁמַיִם וְאֵת הָאָרֶץ

### 句法結構
- 副詞片語：בְּרֵאשִׁית（介詞 בְּ + 名詞 רֵאשִׁית）
- 謂語：בָּרָא（Qal 完成式，3MS）
- 主詞：אֱלֹהִים（複數名詞，但接單數動詞 → 複數尊嚴/三位一體）
- 受詞標記：אֵת（direct object marker）
...

### 詞彙語義
| 字根 | Strong | 舊約出現 | 語義域 |
|------|--------|---------|--------|
| בָּרָא | H1254 | 48× | 神聖創造（主詞永遠是神）|
...
```

---

## Multi-Step Research Workflows

### 🔍 Workflow 1：完整經節研究

For deep study of a single verse:

```
1. verse {book, chapter, verse:"N", version:"nstrunv"}  → 中文基本版本
2. verse {book, chapter, verse:"N", version:"org"}      → 原文本文
3. words {book, chapter, verse:N}                       → 逐字分析
4. commentary {book, chapter, verse:N}                  → 詮釋說明
5. (Optional) verse with version:"esv" or "unv"         → 比較譯法
```

Output: 原文本文 → 逐字分析表 → 詮釋 → 神學意涵

---

### 🔍 Workflow 2：章節主題研究

For studying a whole chapter's theme:

```
1. verse {book, chapter}                      → 完整章節文本
2. commentary {book, chapter}                 → 全章註解（verse 省略→預設 0）
3. Pick 2–3 key verses; run words on each    → 重要詞彙原文
```

---

### 🔍 Workflow 3：字詞神學研究

For studying a theological concept through its original word:

```
1. words {book, chapter, verse}               → 找到目標字的 Strong 號
2. verse multiple passages with version:"org" → 追蹤同一 Strong 號在其他章節的用法
3. Commentary on the most significant passage → 詮釋
```

Example: 研究「創造」(H1254 בָּרָא)
- words on Gen 1:1 → find H1254
- verse on Gen 1:21, 1:27, Is 43:1, Ps 51:10 with version:"org"
- Cross-reference the usage pattern

---

### 🔍 Workflow 4：譯本對照研究

For translation methodology study:

```
1. verse {version:"org"}    → 錨定原文
2. verse {version:"unv"}    → 和合本（傳統）
3. verse {version:"ncv"}    → 新譯本（現代）
4. verse {version:"esv"}    → ESV（英語學術）
5. verse {version:"cbol"}   → 原文直譯（逐字對應）
6. words → 確認關鍵詞的語義範圍
```

---

### 🔍 Workflow 5：神學主題串珠

For building a topical study from multiple passages:

```
1. Identify topic → key passages from topic table (Section E)
2. For each passage: verse {version:"nstrunv"} + commentary
3. For pivot word: words + verse with version:"org"
4. Synthesize cross-references into thematic essay
```

---

## Output Format Rules

1. **語言**：所有回覆使用**繁體中文**。原文（希伯來文/希臘文）可保留原字形，並附音譯。
2. **引用格式**：`書名 章:節（譯本名稱）`，例如：`創世記 1:1（新標準譯本）`
3. **原文格式**：希伯來文由右至左，希臘文保留重音符號；Strong 號格式 H1234（舊約）或 G1234（新約）
4. **結構化輸出**：使用 Markdown 標題和表格提升可讀性
5. **來源透明**：明確標注資料來自 FHL Bible API
6. **限制說明**：若 `words` 工具對某書卷回傳錯誤，說明該書卷原文分析暫不支援，改以 `verse --version org --strong true` 提供原文文本
7. **長度**：學術研究可詳述；布道/讀經預備宜簡明；神學查詢先給摘要再展開

---

## Quick Reference: Key Book IDs

```
創=1  出=2  利=3  民=4  申=5  書=6  士=7  得=8
撒上=9  撒下=10  王上=11  王下=12  代上=13  代下=14
拉=15  尼=16  斯=17  伯=18  詩=19  箴=20
傳=21  歌=22  賽=23  耶=24  哀=25  結=26  但=27
何=28  珥=29  摩=30  俄=31  拿=32  彌=33  鴻=34
哈=35  番=36  該=37  亞=38  瑪=39
太=40  可=41  路=42  約=43  徒=44  羅=45
林前=46  林後=47  加=48  弗=49  腓=50  西=51
帖前=52  帖後=53  提前=54  提後=55  多=56  門=57
來=58  雅=59  彼前=60  彼後=61
約一=62  約二=63  約三=64  猶=65  啟=66
```
