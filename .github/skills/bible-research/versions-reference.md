# Translation Version Reference

All version codes for the `version` argument in the `verse` tool.

## Chinese Translations 中文譯本

| Code | 譯本全名 | 備註 |
|------|---------|------|
| `nstrunv` | 新標準譯本 | **預設版本**（API 預設） |
| `unv` | 和合本 | 最廣泛使用的中文聖經 |
| `rcuv` | 和合本 2010 | 修訂版和合本 |
| `tcv2019` | 現代中文譯本 2019 版 | 語言現代化修訂 |
| `wcb` | 環球聖經譯本 | — |
| `ncv` | 新譯本 | 香港聖經公會 |
| `csb` | 中文標準譯本 | — |
| `recover` | 恢復本 | 倪柝聲 / 李常受 |
| `ofm` | 思高譯本 | 天主教學術譯本 |
| `lcc` | 呂振中譯本 | 直譯風格，學術導向 |
| `cbol` | 原文直譯 | 逐字對應原文 |

## English Translations 英文譯本

| Code | Translation Name | Notes |
|------|-----------------|-------|
| `esv` | English Standard Version | 英語學術研究常用 |
| `kjv` | King James Version | 傳統英文經典（1611） |
| `bbe` | Bible in Basic English | — |
| `web` | World English Bible | — |
| `asv` | American Standard Version | — |
| `darby` | Darby Translation | 弟兄會譯本 |
| `erv` | Easy-to-Read Version | — |

## Original Language 原文

| Code | 語言 | 資料庫 | 說明 |
|------|------|--------|------|
| `org` | 希伯來文（書 1–39）/ 希臘文（書 40–66） | OT: BHS；NT: UBS6 GNT | CLI 虛擬版本代碼，自動分派 |

> **使用 `org` 時**：舊約 (book 1–39) → BHS 希伯來文；新約 (book 40–66) → UBS6 希臘文

## Recommended Sets for Common Use Cases

| 情境 | 建議版本組合 |
|------|------------|
| 一般中文查經 | `nstrunv` |
| 傳道 / 查經班 | `nstrunv`, `unv` |
| 原文研究 | `org` + `cbol` |
| 全方位譯本比較 | `org`, `nstrunv`, `unv`, `esv`, `cbol` |
| 英語讀者 | `esv`, `kjv` |
