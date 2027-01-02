# fhl-bible-go

正體中文 | [English](README-en.md)

以現代 Go 1.27 撰寫的 CLI，可從 [FHL 聖經 JSON API](https://bible.fhl.net/json/) 查詢經文與註釋。僅使用標準函式庫、單一執行檔、無執行期相依套件。

## 安裝

```powershell
go build -o fhl-bible-go.exe .\cmd\fhl-bible-go
```

每個
[GitHub Release](https://github.com/cwchiu/fhl-bible-go/releases) 也附有預先編譯的壓縮檔：

| 作業系統 | 架構 | 壓縮檔 |
|---|---|---|
| Windows | amd64, arm64 | `.zip` |
| Linux | amd64, arm64 | `.tar.gz` |
| macOS | amd64, arm64 | `.tar.gz` |

## 指令

### `verse` — 查詢經文

```powershell
# 創世記 1:1，正體中文（預設）
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1

# 整章
.\fhl-bible-go.exe verse --book 43 --chapter 3

# 經節範圍
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1-5

# 不同譯本
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --version unv

# 原文（舊約希伯來文／新約希臘文）
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --version org

# 機器可讀的 JSON 輸出
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --output json

# 簡體中文
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --simplified

# 附 Strong's number（原文編號）、較短的逾時，並顯示除錯記錄
.\fhl-bible-go.exe verse --book 1 --chapter 1 --verse 1 --strong --timeout 5s --verbose

# 透過 qsb.php 以參照字串查詢（中文簡稱或英文全名）
.\fhl-bible-go.exe verse --ref "約 3:16"
.\fhl-bible-go.exe verse --ref "John 3:16-18" --version esv
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--book` | 必填 | 聖經書卷 ID（1–66）。1=創世記，66=啟示錄。 |
| `--chapter` | 必填 | 章號。 |
| `--verse` | （整章） | 經節表示式：`1`、`1-5`、`1,5,6`、`1-2,5,8-3`。 |
| `--ref` | — | 透過 qsb.php 的參照字串，例如 `約 3:16`、`John 3:16-18`、`創 1:1;約 3:16`。不可與 `--book`／`--chapter`／`--verse`／`--strong`／`--simplified` 併用（不支援簡體中文）。不支援中文全名（約翰福音）與英文縮寫（Jn）。異體字「啓」會自動正規化為「啟」（例如 `啓 3:1` 可用）。 |
| `--version` | `nstrunv` | FHL 譯本代碼（共 94 種譯本；完整分類清單請執行 `versions`）。 |
| `--strong` | false | 附上 Strong's number（原文編號）。 |
| `--simplified` | false | 簡體中文（`gb=1`）；預設為正體中文。 |
| `--output` | `text` | `text` 為人類可讀格式，`json` 為機器可讀格式。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯記錄寫到 stderr。 |

可用的 `--version` 代碼（完整清單請執行 `verse --help`）：

| 代碼 | 譯本 |
|---|---|
| `unv` | 和合本 |
| `rcuv` | 和合本 2010 |
| `tcv2019` | 現代中文譯本 2019 |
| `ncv` | 新譯本 |
| `org` | 原文 (BHS 希伯來文 / UBS6 希臘文) |
| `esv` | ESV |
| `kjv` | KJV |

### `books` — 列出全部 66 卷書的 ID 與名稱

```powershell
# 文字表格
.\fhl-bible-go.exe books

# JSON 陣列
.\fhl-bible-go.exe books --output json
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--output` | `text` | `text` 或 `json` |

### `commentary` — 查詢經文註釋

可一次指定多個註釋來源對照（`--source 1,2,3,4`，含串珠）；省略 `--source` 只回預設來源 `3`（信望愛站註釋），多來源對照請明示。`--list-sources` 列出全部 7 個來源。

```powershell
# 創世記 1:10 的註釋
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10

# 整章段落（第 0 節；有些章沒有整章段落——此時請加上 --verse）
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 0

# JSON 輸出
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10 --output json

# 列出有效的註釋來源（供 --source 使用的 ID）
.\fhl-bible-go.exe commentary --list-sources

# 僅串珠（來源 4 = 串珠）
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 2 --source 4

# 多來源對照（1,2,3,4 含串珠；省略 --source 只回預設來源 3）
.\fhl-bible-go.exe commentary --book 1 --chapter 1 --verse 10 --source 1,2,3,4
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--book` | 必填 | 聖經書卷 ID（1–66）。ID 請用 `books` 指令查詢。 |
| `--chapter` | 必填 | 章號。 |
| `--verse` | `0` | 節號（`0` = 整章段落）。 |
| `--source` | `3` | 註釋來源 ID，以逗號分隔，可多個對照（例如 `1,2,3,4`；`4` = 串珠）；省略只回預設來源 `3`（信望愛站註釋）。 |
| `--list-sources` | false | 列出全部 7 個有效的註釋來源後結束（不可與其他位置旗標併用）。 |
| `--simplified` | false | 簡體中文。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯記錄寫到 stderr。 |

### `commentary-search` — 搜尋註釋內容（註釋搜尋）

透過 FHL `ssc.php` API 以關鍵字搜尋註釋內容。結果列出關鍵字出現的**位置**（書卷／章／節範圍與註釋來源），而非註釋內文；完整內文請用 `commentary` 指令查詢。文字輸出最後會附上第一筆結果的範例指令。

預設僅搜尋來源 `3`（信望愛站註釋）——之所以明示，是因為 API 會默默地以此為預設。要搜尋其他註釋來源請用 `--source`（見 `commentary --list-sources`）。

> **注意：** API 會一次回傳所有符合的結果；若關鍵字符合超過 500 筆記錄，API 會失敗，此時請改用較長的關鍵字或指定特定的 `--source`。`--limit`／`--offset` 是在用戶端對結果分頁。

```powershell
# 在信望愛站註釋（預設來源 3）中搜尋「恩典」
.\fhl-bible-go.exe commentary-search --query 恩典

# 搜尋其他來源、第二頁、JSON 輸出
.\fhl-bible-go.exe commentary-search --query 恩典 --source 3,8 --limit 50 --offset 50 --output json
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--query` | 必填 | 要在註釋內文中搜尋的關鍵字。 |
| `--source` | `3` | 註釋來源 ID，以逗號分隔（預設 `3` = 信望愛站註釋）。 |
| `--limit` | `50` | 最多顯示的記錄數，0–500（`0` = 全部符合的結果）。 |
| `--offset` | `0` | 要略過的記錄數（0-based）。 |
| `--simplified` | false | 簡體中文。 |
| `--output` | `text` | `text` 或 `json`（JSON：`{total, offset, limit, record}`）。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯記錄寫到 stderr。 |

### `words` — 查詢字彙分析

透過 FHL `qp.php` API 查詢原文字彙分析。該節每個字都會顯示其 Strong's number（原文編號）、文法形式、字根與中文意義。

> **注意：** 並非全部 66 卷書都有字彙分析資料。沒有資料的書卷會回傳 API 錯誤。

```powershell
# 創世記 1:10 的字彙分析
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10

# JSON 輸出
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10 --output json

# 簡體中文
.\fhl-bible-go.exe words --book 1 --chapter 1 --verse 10 --simplified
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--book` | 必填 | 聖經書卷 ID（1–66）。 |
| `--chapter` | 必填 | 章號。 |
| `--verse` | 必填 | 節號（≥1；qp.php 需要指定特定的節）。 |
| `--simplified` | false | 簡體中文。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯記錄寫到 stderr。 |

### `search` — 以關鍵字或 Strong's number（原文編號）搜尋經文（經文搜尋）

透過 FHL `se.php` API 搜尋聖經經文，可用關鍵字，或用希臘文／希伯來文 Strong's number（原文編號）。

> **分頁契約：** `--limit` 預設 100，`--limit 0` 自動分頁取回全部（上限 20000 筆）；`--offset` 為 0-based；結果依經文順序（書卷／章／節）穩定排列，每節一筆、去重。JSON 回應含 `record_count`（本頁筆數）、`total_count`（精確總數）、`offset`、`limit`、`has_more`、`truncated`；`--count-only` 回傳精確總數並附 `count_method: distinct_bible_verse` 與 `truncated: false`。高頻詞（如「神」「耶和華」）超過 500 筆時總數仍精確；可能不是最後一頁的查詢會多一次上游 count 請求取總數。

> **聚合模式：** `--count-by-book`／`--count-by-chapter`／`--top-books N`／`--top-chapters N`（四者互斥，且不可與 `--count-only`／`--limit`／`--offset` 併用）不回傳經文，改回每卷／每章的符合筆數排名（JSON 含 `total_count`、`count_method` 與 `aggregate.counts`，每組含書卷 ID、engs、中文簡稱與全名；依筆數降冪、同數依書卷順序）。排名類問題用聚合模式，不必抓全部經文。`apocrypha` 與 `apostolic-fathers` 搜尋支援相同旗標。

```powershell
# 關鍵字搜尋（預設譯本 unv，limit 100）
.\fhl-bible-go.exe search --query 愛

# 僅新約，JSON 輸出
.\fhl-bible-go.exe search --query 愛 --range nt --output json

# 希臘文 Strong's number 搜尋（26 = agape）
.\fhl-bible-go.exe search --query 26 --orig greek

# 在書卷範圍內搜尋希伯來文 Strong's number（創世記–瑪拉基書）
.\fhl-bible-go.exe search --query 157 --orig hebrew --from-book 1 --to-book 39

# 僅符合總數／僅參照
.\fhl-bible-go.exe search --query 愛 --count-only
.\fhl-bible-go.exe search --query 愛 --index-only --limit 0

# 聚合排名：哪一卷提到「神」最多（不抓經文全文）
.\fhl-bible-go.exe search --query 神 --top-books 5
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--query` | 必填 | 關鍵字；或搭配 `--orig greek`／`hebrew` 使用的正整數 Strong's number。 |
| `--orig` | `keyword` | 搜尋模式：`keyword`、`greek` 或 `hebrew`。 |
| `--version` | `unv` | FHL 聖經譯本代碼。 |
| `--range` | `all` | `all`、`nt` 或 `ot`。與 `--from-book`／`--to-book` 衝突。 |
| `--from-book` | — | 起始書卷 ID（1–66）；必須與 `--to-book` 一起使用。 |
| `--to-book` | — | 結束書卷 ID（1–66）；必須與 `--from-book` 一起使用。 |
| `--limit` | `100` | 最多回傳的記錄數（`0` = 自動分頁取回所有符合的結果，上限 20000 筆）。 |
| `--offset` | `0` | 要略過的記錄數（0-based）。 |
| `--count-only` | false | 僅印出符合的精確總數（每節一筆）。 |
| `--index-only` | false | 僅印出經文參照，不附經文內文。 |
| `--count-by-book` | false | 聚合：依書卷計數符合筆數，不列經文（排名用；與其他聚合模式及 `--count-only`／`--limit`／`--offset` 互斥）。 |
| `--count-by-chapter` | false | 聚合：依章計數符合筆數，不列經文。 |
| `--top-books` | — | 聚合：只回符合筆數最多的 N 卷。 |
| `--top-chapters` | — | 聚合：只回符合筆數最多的 N 章。 |

| `--simplified` | false | 簡體中文。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯記錄寫到 stderr。 |

### `dict` — 原文字典

透過 FHL `sd.php` API 查詢 Strong's number（原文編號）字典條目，包括中文／英文內文與同源字（僅新約）。請使用 `words` 指令顯示的 Strong's number。

同一個編號在新舊約都存在——G26 是 ἀγάπη（agape），但 H26 是 אֲבִיגַיִל（Abigail）——因此 `--sn` 建議加上 `G`／`H` 前綴。未加前綴的編號會改用 `--testament`（預設 `nt`）；若前綴與明確指定的 `--testament` 衝突，則會報錯。

```powershell
# 新約希臘文 G26（agape）
.\fhl-bible-go.exe dict --sn G26

# 舊約希伯來文 H26（Abigail）——與 G26 是不同的字
.\fhl-bible-go.exe dict --sn H26

# 希伯來文 H7225（reshith）；純數字加上 --testament 也可以
.\fhl-bible-go.exe dict --sn 7225 --testament ot

# JSON 輸出
.\fhl-bible-go.exe dict --sn G26 --output json
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--sn` | — | Strong's number（原文編號）：`G26`（新約希臘文）或 `H26`（舊約希伯來文）；純數字則搭配 `--testament`。 |
| `--testament` | `nt` | 供純數字的 `--sn` 使用：`nt`（希臘文）或 `ot`（希伯來文）。 |
| `--keyword` | — | 以關鍵字反查（與 `--sn` 互斥）。 |
| `--limit` | `50` | `--keyword` 每個區段的最多筆數（`0` = 全部）。 |
| `--top` | `200` | 列出出現頻率最高的 N 個原文詞（1–1000；與 `--sn`／`--keyword` 互斥）。 |
| `--simplified` | false | 簡體中文（僅限 `--sn` 模式）。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯日誌輸出到 stderr。 |

查無此 Strong's number（原文編號）時，會印出查無資料的訊息並以 0 結束。

以關鍵字反查（與 `--sn` 互斥；可用繁體中文或英文，不支援 `--simplified`）：

```powershell
.\fhl-bible-go.exe dict --keyword 愛
.\fhl-bible-go.exe dict --keyword love --limit 10
.\fhl-bible-go.exe dict --keyword 愛 --testament ot
```

詞頻表（與 `--sn`／`--keyword` 互斥；以 `--testament` 選擇希臘文／希伯來文）：

```powershell
.\fhl-bible-go.exe dict --top 200
.\fhl-bible-go.exe dict --top 50 --testament ot
```

詞頻結果來自 FHL 的 `flash.php` 頁面（排名、詞彙、中文釋義、出現次數）。`--top` 預設為 200，上限為 1000；超過上限時，`flash.php` 會回傳空白頁面，而不是截斷結果。

關鍵字查詢結果來自 FHL 的 `sdict.php` 頁面，只包含信望愛中文與英文兩個字典區段（浸宣中文區段的授權僅限 FHL 網站使用，絕不輸出）。`--limit`（預設 50，`0` = 全部）分別套用到每個區段。

### `topic` — 主題查經

透過 FHL 的 `st.php` API 查詢 Torrey／Nave 主題條目。請恰好選擇一種模式：`--query`（以關鍵字對主題名稱做子字串比對）、`--id`（數字型主題 ID），或 `--list`（瀏覽主題索引）。預設只搜尋 `torrey-zh`（Torrey 中譯）；使用 `--book all` 可搜尋全部四本（`torrey-en`、`naves-en`、`torrey-zh`、`naves-zh`）。大綱文字中內嵌的經文參照如 `#來 11:1|`，會原樣保留。關鍵字搜尋回 0 筆時會附提示（JSON `hint` 欄位）：未查全部四本時建議改 `--book all`，已查全部仍無時說明主題索引可能未收錄此詞條。

```powershell
# 關鍵字搜尋（預設書目 torrey-zh，上限 10 筆）
.\fhl-bible-go.exe topic --query 信心

# 搜尋全部四本，只列主題名稱
.\fhl-bible-go.exe topic --query 信心 --book all --index-only

# 以 ID 取得單一主題
.\fhl-bible-go.exe topic --id 191

# 瀏覽主題索引（預設列出全部條目）
.\fhl-bible-go.exe topic --list --book torrey-en --limit 5
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--query` | — | 用來比對主題名稱的關鍵字（子字串）。 |
| `--book` | `torrey-zh` | `torrey-en`、`naves-en`、`torrey-zh`、`naves-zh`，或 `all`（全部四本）。 |
| `--id` | — | 數字型主題 ID（例如 torrey-zh 中信心的 `191`）。 |
| `--list` | false | 列出所選書目的主題索引。 |
| `--limit` | `10` | 最多顯示的筆數（`0` = 全部；`--list` 預設為全部）。 |
| `--offset` | `0` | 要跳過的筆數。 |
| `--index-only` | false | 只列出 id／主題／書目，不含大綱文字。 |
| `--count-only` | false | 只印出符合的總筆數。 |
| `--simplified` | false | 簡體中文。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯日誌輸出到 stderr。 |

### `apocrypha` — 次經

透過 FHL 的 `qsub.php`（閱讀）與 `sesub.php`（搜尋）API，閱讀或搜尋 15 卷次經。請恰好選擇一種模式：`--list-books`（15 卷書目）、`--book` 搭配 `--chapter`（閱讀；`--verse 1` 或 `1-5`，省略則為整章），或 `--query`（關鍵字搜尋）。

書名可接受中文簡稱、中文全名或英文縮寫（例如 `馬一`、`瑪喀比傳上卷` 或 `1Mc`）；輸入未知書名時會提示使用 `--list-books`。搜尋可用 `--from-book`／`--to-book` 限定範圍（書名格式相同，必須一起使用）。

譯本為 `c1933`（預設）或 `chdc`；`chdc` 內文含有 HTML 標記，輸出前會先移除（文字與 JSON 皆然）。`--simplified` 只能搭配 `--query` 使用：要求簡體輸出時，`qsub.php` 會誤判書名（`gb=1` 會退回拉上），而 `sesub.php` 則能正確處理——繁體關鍵字仍可比對，結果會以簡體回傳。

```powershell
# 列出 15 卷次經
.\fhl-bible-go.exe apocrypha --list-books

# 閱讀瑪喀比傳上卷 1:1（以英文縮寫指定書卷；馬一／瑪喀比傳上卷也可以）
.\fhl-bible-go.exe apocrypha --book 1Mc --chapter 1 --verse 1

# 整章，chdc 譯本（已移除 HTML）
.\fhl-bible-go.exe apocrypha --book 比 --chapter 1 --version chdc

# 關鍵字搜尋（預設上限 50 筆），可選擇限定書卷範圍
.\fhl-bible-go.exe apocrypha --query 敬畏 --limit 2
.\fhl-bible-go.exe apocrypha --query 敬畏 --from-book 馬一 --to-book 比 --simplified
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--list-books` | false | 列出 15 卷次經後結束。 |
| `--book` | — | 書卷：中文簡稱、中文全名或英文縮寫（例如 `馬一`／`瑪喀比傳上卷`／`1Mc`）。 |
| `--chapter` | — | 章號（搭配 `--book` 時必填）。 |
| `--verse` | （整章） | 節或節範圍：`1` 或 `1-5`。 |
| `--query` | — | 要在次經經文中搜尋的關鍵字。 |
| `--from-book` | — | 搜尋範圍的起始書卷；必須與 `--to-book` 一起使用（書名格式與 `--book` 相同）。 |
| `--to-book` | — | 搜尋範圍的結束書卷；必須與 `--from-book` 一起使用。 |
| `--limit` | `50` | 最多回傳的搜尋筆數（`0` = 不傳上限參數，API 回傳全部符合結果）。 |
| `--offset` | `0` | 要跳過的搜尋筆數。 |
| `--index-only` | false | 只印出經文參照，不含經文（僅限搜尋）。 |
| `--count-only` | false | 只印出符合的總筆數（僅限搜尋；未明確指定 `--limit` 時不傳上限，否則 API 會把筆數截到上限值）。 |
| `--count-by-book` | false | 聚合：依書卷計數符合筆數，不列經文（排名用；與其他聚合模式及 `--count-only`／`--limit`／`--offset` 互斥）。 |
| `--count-by-chapter` | false | 聚合：依章計數符合筆數，不列經文。 |
| `--top-books` | — | 聚合：只回符合筆數最多的 N 卷。 |
| `--top-chapters` | — | 聚合：只回符合筆數最多的 N 章。 |

| `--simplified` | false | 簡體中文（僅限搜尋；閱讀時使用會報錯，見上文）。 |
| `--version` | `c1933` | 次經譯本：`c1933` 或 `chdc`（已移除 HTML 標記）。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯日誌輸出到 stderr。 |

15 卷書目如下（`--list-books` 會印出相同的表格；請注意以斯帖補編使用的 `engs` 是 `Re`，該代碼只在次經端點中代表以斯帖補編）：

| ID | 簡稱 | 全名 | engs |
|---|---|---|---|
| 101 | 馬一 | 瑪喀比傳上卷 | `1Mc` |
| 102 | 馬二 | 瑪喀比傳下卷 | `2Mc` |
| 103 | 比 | 多比傳 | `Tb` |
| 104 | 滴 | 猶滴傳 | `Jth` |
| 105 | 便 | 便西拉智訓 | `Sir` |
| 106 | 所 | 所羅門智訓 | `Ws` |
| 107 | 拉上 | 以斯拉續編上卷 | `1Es` |
| 108 | 拉下 | 以斯拉續編下卷 | `2Es` |
| 109 | 巴 | 巴錄書 | `Bar` |
| 110 | 耶信 | 耶利米書信 | `EpJer` |
| 111 | 禱 | 瑪拿西禱言 | `PrM` |
| 112 | 童 | 三童歌 | `STHC` |
| 113 | 蘇 | 蘇撒拿傳 | `Sus` |
| 114 | 勒 | 比勒與大龍 | `Bel` |
| 115 | 斯補 | 以斯帖補編 | `Re` |

### `apostolic-fathers` — 使徒教父著作

透過 FHL 的 `qaf.php`（閱讀）與 `seaf.php`（搜尋）API，閱讀或搜尋 17 部使徒教父著作。請恰好選擇一種模式：`--list-books`（17 部著作）、`--book` 搭配 `--chapter`（閱讀；`--verse 1` 或 `1-5`，省略則為整章），或 `--query`（關鍵字搜尋）。伊格那丟的七封書信是各自獨立的著作（203–209），十二使徒遺訓為 212。

書名可接受中文全名或英文縮寫（例如 `革利免一書` 或 `1 Clem.`）；輸入未知書名時會提示使用 `--list-books`。搜尋可用 `--from-book`／`--to-book` 限定範圍（書名格式相同，必須一起使用），結果可能包含整部著作的導論（顯示為整卷導論，JSON 中為 `chap=0`／`sec=0`）。譯本固定（黃錫木主編《使徒教父著作》）；內文中的 HTML 標記會在輸出前移除。`--simplified` 在閱讀與搜尋模式皆可使用。

```powershell
# 列出 17 部著作
.\fhl-bible-go.exe apostolic-fathers --list-books

# 閱讀革利免一書 1:1（以英文縮寫指定書卷；革利免一書也可以）
.\fhl-bible-go.exe apostolic-fathers --book "1 Clem." --chapter 1 --verse 1

# 關鍵字搜尋（預設上限 50 筆），可選擇限定著作範圍
.\fhl-bible-go.exe apostolic-fathers --query 敬畏 --limit 2
.\fhl-bible-go.exe apostolic-fathers --query 敬畏 --from-book 革利免一書 --to-book 革利免二書
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--list-books` | false | 列出 17 部著作後結束。 |
| `--book` | — | 著作：中文全名或英文縮寫（例如 `革利免一書`／`1 Clem.`）。 |
| `--chapter` | — | 章號（搭配 `--book` 時必填）。 |
| `--verse` | （整章） | 節或節範圍：`1` 或 `1-5`。 |
| `--query` | — | 要在使徒教父著作內文中搜尋的關鍵字。 |
| `--from-book` | — | 搜尋範圍的起始著作；必須與 `--to-book` 一起使用（書名格式與 `--book` 相同）。 |
| `--to-book` | — | 搜尋範圍的結束著作；必須與 `--from-book` 一起使用。 |
| `--limit` | `50` | 最多回傳的搜尋筆數（`0` = 不傳上限參數，API 回傳全部符合結果）。 |
| `--offset` | `0` | 要跳過的搜尋筆數。 |
| `--index-only` | false | 只印出參照，不含內文（僅限搜尋）。 |
| `--count-only` | false | 只印出符合的總筆數（僅限搜尋）。 |
| `--count-by-book` | false | 聚合：依書卷計數符合筆數，不列經文（排名用；與其他聚合模式及 `--count-only`／`--limit`／`--offset` 互斥）。 |
| `--count-by-chapter` | false | 聚合：依章計數符合筆數，不列經文。 |
| `--top-books` | — | 聚合：只回符合筆數最多的 N 卷。 |
| `--top-chapters` | — | 聚合：只回符合筆數最多的 N 章。 |
| `--simplified` | false | 簡體中文（閱讀與搜尋皆可）。 |
| `--output` | `text` | `text` 或 `json`。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯日誌輸出到 stderr。 |

17 部著作如下（`--list-books` 會印出相同的表格）：

| ID | 全名 | engs |
|---|---|---|
| 201 | 革利免一書 | `1 Clem.` |
| 202 | 革利免二書 | `2 Clem.` |
| 203 | 伊格那丟致以弗所人書 | `Ign. Eph.` |
| 204 | 伊格那丟致馬內夏人書 | `Ign. Mag.` |
| 205 | 伊格那丟致他拉勒人書 | `Ign. Trall.` |
| 206 | 伊格那丟致羅馬人書 | `Ign. Rom.` |
| 207 | 伊格那丟致非拉鐵非人書 | `Ign. Phld.` |
| 208 | 伊格那丟致士每拿人書 | `Ign. Smyrn.` |
| 209 | 伊格那丟致坡旅甲書 | `Ign. Pol.` |
| 210 | 坡旅甲致腓立比人書 | `Pol. Phil.` |
| 211 | 坡旅甲殉道記 | `Mart. Pol.` |
| 212 | 十二使徒遺訓 | `Did.` |
| 213 | 巴拿巴書信 | `Barn.` |
| 214 | 黑馬牧人書 | `Herm.` |
| 215 | 致丟格那妥書 | `Diogn.` |
| 216 | 帕皮亞殘篇 | `Frag. Papias` |
| 217 | 衆長老的傳統 | `Trad. Elders` |

### `places` — 經文中的地點/物件

透過 FHL 的 `sobj.php` API，列出某節經文中提到的地點/物件，並附座標。`--book` 可接受書卷 ID（1–66）、中文簡稱、英文名稱或 FHL 縮寫（例如 `8`、`得` 或 `Ruth`）；省略 `--verse` 則為整章（`--verse` 也可接受 `1-3` 或 `1,2` 等範圍／清單）。

文字輸出會顯示每筆紀錄的中文／英文／現代名稱、`[地點]`／`[物件]` 標記、第一個座標（河流等折線會標示 `（路線，共 N 點）`）、`exp5` 說明，以及有照片／影音時的 `[有照片/影音]` 標記（`has_collect=1`）。JSON 輸出會原樣保留每個欄位，包括完整的 `objpath`，並為每筆加上衍生的 `detail_url` 深連結（FHL 物件詳情頁；`has_collect=1` 時照片與收藏說明在該頁）。用 `--detail <id或名稱>` 可抓單一地點的詳情頁轉成 markdown 回傳（上限 8000 字元、截斷會標示、註明來源）。使用 `--sites-only` 可隱藏物件（`is_site=0`），只列出地點。某節經文若沒有地點/物件，會印出查無資料的訊息並以 0 結束。

```powershell
# 路得記 1:2 的地點/物件（以 ID 指定書卷；得或 Ruth 也可以）
.\fhl-bible-go.exe places --book 8 --chapter 1 --verse 2

# 整章，只列地點
.\fhl-bible-go.exe places --book 1 --chapter 2 --sites-only

# 節範圍，JSON 輸出（完整的 objpath 折線）
.\fhl-bible-go.exe places --book 8 --chapter 1 --verse 1-3 --output json
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--book` | 必填 | 書卷 ID（1–66）、中文簡稱、英文名稱或 FHL 縮寫（例如 `8`／`得`／`Ruth`）。 |
| `--chapter` | 必填 | 章號。 |
| `--verse` | （整章） | 節的表示式：`2`、`1-3` 或 `1,2`。 |
| `--detail` | （無） | 抓單一地點詳情頁轉 markdown，以 id 或名稱指定（例如 `2` 或 `伯利恆`）。 |
| `--sites-only` | false | 只列出地點（`is_site=1`），隱藏物件。 |
| `--output` | `text` | `text` 或 `json`（JSON 保留完整的 `objpath` 與所有欄位）。 |
| `--timeout` | `15s` | 整個請求的期限。 |
| `--verbose` | false | 將除錯日誌輸出到 stderr。 |

### `calendar` — 希伯來曆法（月份與節期）

依 FHL MONTH 主題（T0003429）整理的靜態表：12 個月（序號、中文名與別名如亞筆=尼散、以他念=提斯利、英文名、約略公曆月、該月節期、出處經文）與 9 個節期（逾越節、除酵節、初熟節、七七節、吹角節、贖罪日、住棚節、普珥節、修殿節，附日期與經文參考）。約略公曆月僅供參考，陰曆每年漂移，不做精確日期換算；事件定年不在範圍。

```powershell
.\fhl-bible-go.exe calendar --month 亞筆
.\fhl-bible-go.exe calendar --feast 住棚節
.\fhl-bible-go.exe calendar --list --output json
```

| Flag | 預設 | 說明 |
|---|---|---|
| `--month` | | 月份：序號 1–12、中文名/別名或英文名 |
| `--feast` | | 節期名（中文或英文） |
| `--list` | false | 列出全部 12 個月與 9 個節期 |
| `--output` | `text` | `text` 或 `json` |

### `measure` — 度量衡與錢幣換算

依 [FHL 度量衡換算頁](https://bible.fhl.net/new/measurement.html) 的六組比例表換算：`weight`（重量）、`length`（長度）、`liquid`（液體容量）、`solid`（固體容量）、`ot-money`（舊約錢幣）、`nt-money`（新約錢幣）。比例表內嵌於程式，離線可算、不需網路。`--unit` 可接受英文 slug（`talent`、`denarius`、`cubit`、`kg`）或中文名（他連得、一錢銀子、肘、公斤）；輸出該類別全部單位的換算值與出處經文。`--list` 列出全部類別與單位。

```powershell
# 二十兩銀子：200 一錢銀子（denarius）= 2 錠銀子（mina）
.\fhl-bible-go.exe measure --category nt-money --unit denarius --value 200

# 1 他連得（重量）= 34 公斤；中文單位名也可以
.\fhl-bible-go.exe measure --category weight --unit 他連得 --value 1

# 列出全部類別與單位
.\fhl-bible-go.exe measure --list
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--category` | 必填 | `weight`／`length`／`liquid`／`solid`／`ot-money`／`nt-money`。 |
| `--unit` | 必填 | 單位 slug 或中文名（見 `--list`）。 |
| `--value` | 必填 | 要換算的數值（須為正數）。 |
| `--list` | false | 列出全部類別與單位後結束（不可與其他旗標併用）。 |
| `--output` | `text` | `text` 或 `json`（JSON 含 `conversions` 與 `source_refs`）。 |

### `versions` — 譯本清單

列出 [FHL 首頁](https://bible.fhl.net/index.html) 上的 94 個譯本代碼，依類別分組（中文譯本、珍本、英文、原文、台語、客語、原住民族語、外語），並附 `org` 別名。這些代碼可作為 `verse`／`search` 的 `--version` 使用。珍本或不完整的譯本照原樣列出；查詢其未收錄的書卷時，會回傳一般的查無資料結果。

```powershell
# 依分類列出所有譯本
.\fhl-bible-go.exe versions

# 只列出單一分類
.\fhl-bible-go.exe versions --category 英文

# JSON 輸出（code/name/category）
.\fhl-bible-go.exe versions --output json
```

| 旗標 | 預設值 | 說明 |
|---|---|---|
| `--category` | （全部） | 只列出此分類的譯本。 |
| `--output` | `text` | `text` 或 `json`。 |

### `mcp` — MCP 伺服器（stdio / Streamable HTTP / SSE）

啟動 [MCP（Model Context Protocol）](https://modelcontextprotocol.io/) 伺服器，將全部十四個指令（`verse`、`books`、`commentary`、`commentary-search`、`words`、`search`、`dict`、`versions`、`topic`、`apocrypha`、`apostolic-fathers`、`places`、`measure`、`calendar`）公開為 MCP 工具。

| 傳輸方式 | 旗標 | 協定 | 說明 |
|---|---|---|---|
| **stdio** | `--protocol stdio` | `2024-11-05` | 預設。在 stdin/stdout 上使用 JSON-RPC |
| **http** | `--protocol http` | `2025-03-26` | **Streamable HTTP**（無狀態，目前主流）。POST `/mcp` |
| **sse** | `--protocol sse` | `2024-11-05` | 舊版 HTTP+SSE。GET `/sse` + POST `/message` |

```powershell
# stdio（預設）
.\fhl-bible-go.exe mcp

# Streamable HTTP（無狀態，建議用於網路部署）
.\fhl-bible-go.exe mcp --protocol http --host 0.0.0.0 --port 10000

# 舊版 HTTP+SSE
.\fhl-bible-go.exe mcp --protocol sse --port 10000 --verbose
```

| 旗標 | 預設值 | 環境變數 | 說明 |
|---|---|---|---|
| `--protocol` | `stdio` | `FHL_MCP_PROTOCOL` | 傳輸方式：`stdio`、`http` 或 `sse` |
| `--host` | `127.0.0.1` | `FHL_MCP_HOST` | 監聽主機（僅 http/sse）；預設只綁 loopback，要對外公開須明示 `--host 0.0.0.0` |
| `--port` | `10000` | `FHL_MCP_PORT` | 監聽連接埠（僅 http/sse） |
| `--timeout` | `15s` | `FHL_MCP_TIMEOUT` | 每個請求的工具呼叫逾時 |
| `--verbose` | `false` | `FHL_MCP_VERBOSE` | 除錯日誌（Info 等級永遠啟用） |

> 安全邊界：HTTP/SSE 傳輸無內建認證，請只在受信任網路或反向代理（限流/認證）後公開。伺服器會拒絕非 loopback 的瀏覽器 `Origin`（DNS rebinding 防護），並限制請求大小、SSE session 數與併發工具呼叫。輸入上限：`limit` 0–500（0 = 全部）、`offset` ≤ 1,000,000、查詢字串 ≤ 512 bytes、註釋 source 限 7 個有效 ID（`commentary --list-sources`）。

#### Streamable HTTP（`--protocol http`）

單一無狀態端點——不需管理工作階段，也不需維持持續連線：

```bash
# 啟動伺服器
fhl-bible-go mcp --protocol http --port 10000

# 直接呼叫工具
curl -X POST http://localhost:10000/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"books","arguments":{}}}'
```

#### Claude Desktop 整合（stdio）

```json
{
  "mcpServers": {
    "fhl-bible": {
      "command": "fhl-bible-go",
      "args": ["mcp"]
    }
  }
}
```

在 Windows 上，請使用完整路徑：

```json
{
  "mcpServers": {
    "fhl-bible": {
      "command": "C:\\path\\to\\fhl-bible-go.exe",
      "args": ["mcp"]
    }
  }
}
```

#### 可用的 MCP 工具

| 工具 | 說明 |
|---|---|
| `verse` | 取得聖經經文。參數：`book`+`chapter`（+`verse`?、`version`?、`simplified`?、`strong`?）或 `ref`?（參照字串，例如 `約 3:16`；與 book/chapter/verse/strong/simplified 互斥） |
| `books` | 列出全部 66 卷書。無必要參數。 |
| `commentary` | 取得經文註釋。參數：`book`（int）、`chapter`（int）、`verse`?（int，預設 0）、`sources`?（int 陣列，可多個對照例如 `[1,2,3,4]`，`4` = 串珠；省略只回預設來源 `3`）、`list_sources`?（bool，以 JSON 列出有效來源）、`simplified`?（bool） |
| `words` | 取得原文逐字分析。參數：`book`（int）、`chapter`（int）、`verse`（int，必要）、`simplified`?（bool） |
| `search` | 以關鍵字或 Strong's number（原文編號）搜尋經文；回傳 JSON（含 `total_count`／`offset`／`limit`／`has_more`／`truncated` metadata，`count_only` 附 `count_method`）。參數：`query`（string，必要）、`orig`?（`keyword`/`greek`/`hebrew`）、`version`?（string，預設 `unv`）、`range`?（`all`/`nt`/`ot`）、`from_book`?/`to_book`?（int）、`limit`?（int，預設 100）、`offset`?（int）、`count_only`?/`index_only`?/`simplified`?（bool）、聚合 `count_by_book`?/`count_by_chapter`?（bool）、`top_books`?/`top_chapters`?（int，排名用不回經文） |
| `dict` | 以 Strong's number（原文編號）取得字典詞條，或以關鍵字反查（JSON）。參數：`sn`?（string，建議 `G26`/`H26`，或 int）、`keyword`?（string，與 `sn` 互斥，無 `simplified`）、`limit`?（int，每個段落，預設 50）、`testament`?（`nt`/`ot`）、`top`?（int，詞頻清單，預設 200，上限 1000，與 `sn`/`keyword` 互斥）、`simplified`?（bool，僅 sn 模式） |
| `commentary_search` | 以關鍵字搜尋註釋文字（JSON `{total, offset, limit, record}`，僅位置）。參數：`query`（string，必要）、`sources`?（int 陣列，預設 `[3]` = 信望愛站註釋）、`limit`?（int，預設 50，上限 500，0 = 全部）、`offset`?（int）、`simplified`?（bool） |
| `topic` | 查詢 Torrey/Nave 主題詞條（JSON `{total, offset, limit, record}`）。參數：`query`?（string）、`id`?（int）、`list`?（bool）三者恰一；`book`?（`torrey-en`/`naves-en`/`torrey-zh` 預設/`naves-zh`/`all`）、`limit`?（int，預設 10，或使用 list 時為全部，0 = 全部）、`offset`?（int）、`index_only`?/`count_only`?/`simplified`?（bool）、聚合 `count_by_book`?/`count_by_chapter`?（bool）、`top_books`?/`top_chapters`?（int） |
| `apocrypha` | 讀取/搜尋次經經文（JSON）。參數：`list_books`?（bool）、`book`?（string：簡稱/全名/engs，例如 `馬一`/`瑪喀比傳上卷`/`1Mc`；工具說明列出全部 15 卷）搭配 `chapter`（int）與 `verse`?（`1`/`1-5`）、或 `query`?（string）三者恰一；`from_book`?/`to_book`?（string，搜尋範圍）、`limit`?（int，預設 50）、`offset`?（int）、`index_only`?/`count_only`?/`simplified`?（bool，僅搜尋）、聚合 `count_by_book`?/`count_by_chapter`?（bool）、`top_books`?/`top_chapters`?（int）、`version`?（`c1933` 預設/`chdc`，移除 HTML） |
| `apostolic_fathers` | 讀取/搜尋使徒教父著作（JSON）。參數：`list_books`?（bool）、`book`?（string：全名/engs，例如 `革利免一書`/`1 Clem.`；工具說明列出全部 17 部）搭配 `chapter`（int）與 `verse`?（`1`/`1-5`）、或 `query`?（string）三者恰一；`from_book`?/`to_book`?（string，搜尋範圍）、`limit`?（int，預設 50）、`offset`?（int）、`index_only`?/`count_only`?/`simplified`?（bool） |
| `places` | 透過 sobj.php 列出經文中的地點/物件（JSON，完整 `objpath`）。參數：`book`（int ID 1–66 或 string 簡稱/英文/engs，例如 `8`/`得`/`Ruth`，必要）、`chapter`（int，必要）、`verse`?（`2`/`1-3`/`1,2`；省略表示整章）、`sites_only`?（bool，隱藏物件）、`detail`?（string，單一地點 id/名稱，抓詳情頁 markdown）；每筆含 `detail_url` |
| `versions` | 以 JSON 列出 94 個譯本代碼及其名稱/分類。參數：`category`?（string） |

### `--version` — 顯示程式版本

```powershell
.\fhl-bible-go.exe --version
# fhl-bible-go v0.2.0 (go1.27.0, windows/amd64)
```

正式發布版本顯示 release tag。中間版本絕不冒充正式發布：PR artifact 與本機建置顯示 `dev (commit <short>, <date>)`（有未提交變更時加上 `, dirty`），或在未內嵌 VCS 資訊時顯示 `dev (unknown)`。請注意，這是**程式**版本旗標；聖經譯本代碼是在適用的指令中以 `--version` 選項選取。

## Docker

預建映像檔透過 GitHub Actions 發布至 [GitHub Container Registry](https://ghcr.io/cwchiu/fhl-bible-go)。

### 映像檔標籤

| 事件 | 產生的標籤 |
|---|---|
| 推送至 `main` 分支 | `ghcr.io/cwchiu/fhl-bible-go:main` |
| 推送標籤 `v1.2.3` | `ghcr.io/cwchiu/fhl-bible-go:1.2.3`、`:1.2`、`:latest` |

`main` 是**開發**版本；版本標籤是**正式發布**版本。

### 拉取與執行

```bash
# 最新正式發布版本
docker pull ghcr.io/cwchiu/fhl-bible-go:latest

# 開發版本
docker pull ghcr.io/cwchiu/fhl-bible-go:main

# 取得創世記 1:1
docker run --rm ghcr.io/cwchiu/fhl-bible-go:latest verse --book 1 --chapter 1 --verse 1

# 在連接埠 10000 以 MCP Streamable HTTP 伺服器執行
docker run --rm -p 10000:10000 ghcr.io/cwchiu/fhl-bible-go:latest \
  mcp --protocol http --host 0.0.0.0 --port 10000
```

### CI workflow（`.github/workflows/docker-publish.yml`）

| 步驟 | 細節 |
|---|---|
| **觸發** | 推送至 `main` 或任何 `v*` 標籤 |
| **測試** | 在 `golang:1.27` 上執行 `go vet ./...` + `go test ./...` |
| **建置** | 多階段 Docker 建置（Go 1.27 builder → `distroless/static-debian12`） |
| **平台** | `linux/amd64` + `linux/arm64` |
| **驗證** | `GITHUB_TOKEN`——不需要額外 secret |
| **快取** | GitHub Actions 快取（`type=gha`），加快重新建置 |

任一測試失敗都會阻擋推送——`build-push` job 依賴 `test`。

## 正式發布

推送符合 `v*` 的標籤會執行 `.github/workflows/release.yml`。該 workflow
會測試專案，並建立包含預先編譯封存檔、`checksums.txt` 及其分離簽章
`checksums.txt.sig` 的 GitHub Release。既有的 Docker workflow 也會為
同一個標籤發布帶版本的容器映像檔。

建立正式發布前，請先設定以下 repository secret：

| Secret | 值 |
|---|---|
| `GPG_PRIVATE_KEY` | ASCII-armored 私鑰簽章金鑰 |
| `GPG_PASSPHRASE` | 私鑰的密碼短語 |

建立並推送正式發布標籤：

```bash
git tag v1.2.3
git push origin v1.2.3
```

透過獨立的可信管道匯入可信公鑰，然後在檢查封存檔前先驗證
checksum manifest：

```bash
gpg --verify checksums.txt.sig checksums.txt

# Linux：驗證目前目錄中列出的任一封存檔
sha256sum --ignore-missing --check checksums.txt

# macOS：將檔名替換為下載的封存檔
grep "fhl-bible-go_1.2.3_darwin_arm64.tar.gz" checksums.txt | shasum -a 256 --check
```

在 Windows PowerShell 上，將下載封存檔的雜湊值與 `checksums.txt` 中
對應的那一行比對：

```powershell
(Get-FileHash .\fhl-bible-go_1.2.3_windows_amd64.zip -Algorithm SHA256).Hash.ToLower()
Select-String "fhl-bible-go_1.2.3_windows_amd64.zip" .\checksums.txt
```

## 結束代碼

| 代碼 | 意義 |
|---|---|
| 0 | 成功 |
| 1 | 網路、HTTP、API、解碼或呈現失敗 |
| 2 | 旗標無效或用法錯誤 |

## 資料使用

部分 FHL 聖經譯本僅授權在 FHL 網站上使用。使用回傳文字前，請先查閱
[FHL 著作權聲明](https://www.fhl.net/main/fhl/fhl8.html)。本 CLI 不會快取、
大量下載或散布聖經內容。

## 開發

```powershell
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./cmd/fhl-bible-go
```

不可見 Unicode 掃描（GlassWorm 類注入防禦，單檔 Python 標準函式庫、零依賴）：

```powershell
python scripts/scan_invisible_unicode.py .
```

HIGH（U+E0100–E01EF 變體選擇符補充、U+E0000–E007F Tags）預設即擋（exit 1）；MEDIUM（U+FE00–FE0D、bidi 控制字元、零寬字元、非檔首 BOM）預設只報告，加 `--fail-on medium` 一併擋。U+FE0E／FE0F 與 U+200C／200D 不抓（emoji 與多種文字正常需要）。

Fuzz targets（分頁、MCP 參數解析、CLI 解析、上游回應驗證）以種子語料隨 `go test` 執行；短時 fuzzing 範例：`go test ./internal/output/ -run '^$' -fuzz FuzzPageBounds -fuzztime=30s`。

場景包行為一致性測試（issue #61）：`tests/scenario/<id>/scenario.json` 是唯一可信源，每個 step 同時跑 CLI 與 MCP 兩入口，上游以 `fixtures/*.json` stub（標 endpoint 與擷取日期、去敏、CI 不打真實上游），全欄位 canonical 比對並斷言上游呼叫帳本；刻意不對稱須登錄 `allow_diff`（path＋reason＋issue，缺理由 validate 失敗）。隨 `go test ./...` 執行，單跑：`go test ./tests/scenario/ -v`。新增場景：複製一個場景目錄、改 id/steps/fixtures、跑測試到綠燈；新增工具或參數同 PR 至少加一個場景。
