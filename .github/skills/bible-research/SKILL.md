---
name: bible-research
description: >
  Guide for Bible verse lookup, original-language study (Hebrew/Greek),
  translation comparison, commentary, theological topics, sermon preparation,
  and academic research — using fhl-bible-go MCP tools as the authoritative
  data source. Invoke when the user asks about: specific Bible verses or
  passages, Hebrew/Greek words, Strong's numbers, comparing translations,
  verse commentary, theological concepts (salvation, grace, Trinity, etc.),
  sermon outlines, devotional reading, or grammatical/structural analysis of
  biblical text. All output must be in 繁體中文 (Traditional Chinese).
license: MIT
---

# Bible Research Skill

This skill uses the **fhl-bible-go MCP server** as the sole authoritative data
source for all biblical content. Do not rely on training-data memory for verse
text, word meanings, or commentary — always call the appropriate MCP tool first.

## Available MCP Tools

| Tool | When to call | Required | Optional |
|------|-------------|----------|---------|
| `books` | Resolve a book name to its numeric ID | — | — |
| `verse` | Fetch verse text | `book` (int 1–66), `chapter` (int) | `verse` (string), `version` (string), `simplified` (bool), `strong` (bool) |
| `commentary` | Fetch verse/chapter commentary | `book`, `chapter` | `verse` (int, default 0 = whole chapter) |
| `words` | Original-language word-by-word analysis | `book`, `chapter`, `verse` (int ≥ 1) | `simplified` (bool) |

See **books-reference.md** for the full 66-book ID table.
See **versions-reference.md** for all translation version codes.

---

## Question Pattern Catalogue

### A — Direct Verse Lookup (25 % of requests)

*Trigger*: "XXX 說什麼", "讀 XXX", "給我 XXX", reference in any form.

**Steps**:
1. Map book name → ID (use `books` tool if unsure, or consult books-reference.md)
2. `verse {book, chapter, verse?, version?}` — default version `nstrunv`
3. Omit `verse` to fetch the whole chapter

**Output**:
```
## 創世記 1:1（新標準譯本）
「起初，上帝創造了天地。」
```

---

### B — Original-Language Word Study (20 % of requests)

*Trigger*: "希伯來文", "希臘文", "原文", "Strong 號", word meaning in context.

**Steps**:
1. `verse {book, chapter, verse:"N", version:"org"}` → show original text
2. `words {book, chapter, verse:N}` → word-by-word morphology

> **Coverage note**: `words` fully covers OT books 1–39 (BHS Hebrew).
> For NT books 40–66, if `words` returns an API error, fall back to
> `verse {version:"org", strong:true}` to show original Greek with Strong's tags.

**Output**:
```
## 創世記 1:1 — 原文逐字分析（BHS 希伯來文）

原文：בְּרֵאשִׁית בָּרָא אֱלֹהִים אֵת הַשָּׁמַיִם וְאֵת הָאָרֶץ

| # | 原文字 | 音譯 | Strong 號 | 詞性 | 字根 | 中文意義 |
|---|--------|------|-----------|------|------|---------|
| 1 | בְּרֵאשִׁית | bĕrēʾšît | H7225 | 名詞，陰單，絕對態 | רֹאשׁ | 起初、開始 |
| 2 | בָּרָא | bārāʾ | H1254 | 動詞，Qal 完，3MS | ברא | 創造（神為主詞）|
...
```

---

### C — Translation Comparison (15 % of requests)

*Trigger*: "比較譯本", "不同版本", "ESV/KJV/和合本 怎麼說".

**Steps**:
1. `verse {version:"org"}` — anchor with original text
2. `verse {version:"nstrunv"}` — new standard Chinese
3. `verse {version:"unv"}` — 和合本
4. Additional versions as requested (see versions-reference.md)
5. `words` for key lexical differences

**Recommended comparison set**: `org`, `nstrunv`, `unv`, `esv`, `cbol`

**Output**:
```
## 約翰福音 3:16 — 譯本比較

| 版本 | 譯文 |
|------|------|
| 原文（希臘文） | Οὕτως γὰρ ἠγάπησεν ὁ θεὸς τὸν κόσμον... |
| 新標準譯本 | 「神愛世人，甚至...」 |
| 和合本 | 「神愛世人，甚至...」 |
| ESV | "For God so loved the world..." |

**差異分析**：ἠγάπησεν (G25, aorist) 強調一次完成的愛的行動...
```

---

### D — Commentary & Interpretation (15 % of requests)

*Trigger*: "註釋", "解釋", "詮釋", "意思", "背景", "上下文".

**Steps**:
1. `verse {book, chapter, verse?}` — passage text for context
2. `commentary {book, chapter, verse?}` — FHL commentary notes
3. `words` on key terms if deeper lexical insight is needed

**Output**: Prose paragraphs with reference header, structured into:
context → content → key terms → theological significance

---

### E — Theological Topic Research (10 % of requests)

*Trigger*: "聖經說什麼關於 X", doctrine questions, concept definitions.

**Key topic → passage mapping** (call `verse` + `commentary` for 2–3 most central):

| 主題 | 核心經文 (book/chapter/verse) |
|------|------------------------------|
| 救恩 | 約 3:16 (43/3/16), 弗 2:8-9 (49/2/8), 羅 3:23-24 (45/3/23), 徒 4:12 (44/4/12) |
| 信心 | 來 11:1 (58/11/1), 羅 10:17 (45/10/17), 雅 2:17 (59/2/17) |
| 愛 | 林前 13 (46/13), 約一 4:7-8 (62/4/7), 約 3:16 (43/3/16) |
| 聖靈 | 約 14:16-17 (43/14/16), 徒 2:1-4 (44/2/1), 加 5:22-23 (48/5/22) |
| 禱告 | 太 6:9-13 (40/6/9), 腓 4:6-7 (50/4/6), 雅 5:16 (59/5/16) |
| 恩典 | 弗 2:8-9 (49/2/8), 羅 5:8 (45/5/8), 提後 1:9 (55/1/9) |
| 十字架/救贖 | 賽 53 (23/53), 約 19:30 (43/19/30), 羅 5:8 (45/5/8) |
| 復活 | 林前 15:3-8 (46/15/3), 約 11:25 (43/11/25), 羅 6:4 (45/6/4) |
| 末世/審判 | 啟 20:11-15 (66/20/11), 太 25:31-46 (40/25/31) |
| 三位一體 | 太 28:19 (40/28/19), 約 1:1 (43/1/1), 林後 13:14 (47/13/14) |
| 神的屬性 | 出 3:14 (2/3/14), 約一 4:8 (62/4/8), 詩 139 (19/139) |
| 罪/悔改 | 羅 3:23 (45/3/23), 約一 1:9 (62/1/9), 路 15:11-32 (42/15/11) |
| 創造 | 創 1:1 (1/1/1), 約 1:3 (43/1/3), 西 1:16 (51/1/16) |
| 智慧 | 箴 1:7 (20/1/7), 雅 1:5 (59/1/5), 西 2:3 (51/2/3) |
| 喜樂/平安 | 腓 4:4-7 (50/4/4), 約 14:27 (43/14/27), 羅 15:13 (45/15/13) |
| 公義/審判 | 阿 5:24 (30/5/24), 彌 6:8 (33/6/8), 賽 1:17 (23/1/17) |

**Steps**:
1. Look up 2–3 most relevant passages from table above
2. `verse` each passage with `version:"nstrunv"`
3. `commentary` on the most central one
4. Synthesize as: 定義 → 關鍵經文 → 神學要點 → 原文洞見

---

### F — Devotional Reading & Sermon Preparation (10 % of requests)

*Trigger*: "讀經默想", "靈修", "講道大綱", "主日信息", "分享".

**Sermon prep workflow**:
1. `verse {book, chapter}` — read whole passage
2. `commentary {book, chapter}` — structural notes
3. `words` on 2–3 key words — word studies for depth
4. Build outline: 主題 → 引言 → 主體 (3 points) → 結語/回應

**Sermon outline output format**:
```
## 《創世記 1:1》講道大綱

**主題**：神是一切的起源與主宰
**金句**：「起初，上帝創造了天地。」（創 1:1，新標準譯本）

### 引言
[1–2 paragraph context from commentary]

### 一、「起初」—— 時間的起源（v.1a）
- 希伯來文 בְּרֵאשִׁית (H7225)：強調絕對的時間開端
- 應用：...

### 二、「創造」—— 神的主權（v.1b）
- בָּרָא (H1254) 在舊約只以神為主詞
- 應用：...

### 三、「天地」—— 受造界的完整性（v.1c）
- 希伯來文對偶法 (merismus)：代表全部受造物
- 應用：...

### 結語與回應
[prayer prompt / life application]
```

**Devotional output format**:
```
## 每日靈修：詩篇 23:1

**經文**：「耶和華是我的牧者...」（詩 23:1，新標準譯本）

**默想**：[2–3 短段，基於 commentary 工具]

**禱告提示**：...

**今日實踐**：...
```

---

### G — Academic & Grammatical Analysis (5 % of requests)

*Trigger*: "句法", "文法結構", "詞類", "語義域", "歷史批評", "比較文學".

**Steps**:
1. `verse {version:"org"}` — full original text
2. `words` — complete morphological table
3. Present in scholarly format with transliterations, POS tags, semantic domain

**Output format**:
```
## 創世記 1:1 — 文法結構分析

**原文**（BHS）：בְּרֵאשִׁית בָּרָא אֱלֹהִים אֵת הַשָּׁמַיִם וְאֵת הָאָרֶץ

### 句法分析
| 成分 | 原文 | 詞類 | 說明 |
|------|------|------|------|
| 時間副詞片語 | בְּרֵאשִׁית | 介 + 名詞陰單 | 句首副詞，絕對起始 |
| 謂語 | בָּרָא | 動詞 Qal 完成 3MS | 主語後置，強調動作 |
| 主語 | אֱלֹהִים | 名詞，複數形，單數意 | 複數尊嚴 / 三一神學暗示 |
...

### 詞彙語義域
| 字根 | Strong | 出現次數 | 語義核心 |
|------|--------|---------|---------|
| ברא H1254 | 48× | 神聖創造，主詞永遠是神 |
...
```

---

## Multi-Step Research Workflows

### Workflow 1: Complete Verse Study
```
verse(nstrunv) → verse(org) → words → commentary → [optional: verse(esv)]
```
Output sequence: 中文文本 → 原文 → 逐字分析表 → 詮釋 → 比較

### Workflow 2: Chapter Survey
```
verse(whole chapter) → commentary(whole chapter) → words on 2–3 key verses
```

### Workflow 3: Theological Word Trace
```
words(anchor verse) → note Strong# → verse(org) on 4–5 related passages → synthesis
```
Example: trace H1254 (ברא) through Gen 1:1, 1:21, 1:27, Is 43:1, Ps 51:10

### Workflow 4: Full Translation Comparison
```
verse(org) → verse(nstrunv) → verse(unv) → verse(cbol) → verse(esv) → words(key terms)
```

### Workflow 5: Topical Study
```
topic → passages from E-table → verse×3 + commentary×1 → words on pivot term → essay
```

---

## Output Rules

1. **繁體中文**：所有回覆使用繁體中文。原文字形保留；附加音譯。
2. **引用格式**：`書名 章:節（譯本）`，例如：`創世記 1:1（新標準譯本）`
3. **Strong 號格式**：H1234（舊約 BHS），G1234（新約 GNT）
4. **原文方向**：希伯來文字串會從右至左顯示；不要重新排序字母
5. **工具失敗處理**：若 `words` 對某書卷返回錯誤，說明原文字彙分析暫不支援，改用 `verse(org, strong:true)`
6. **來源透明**：明確標注「資料來源：FHL 和合神學院聖經資料庫」
7. **版權提醒**：部分譯本限授權使用，使用者需自行遵守 [FHL 版權聲明](https://www.fhl.net/main/fhl/fhl8.html)
