# UX DETAIL FLOW
## **Scentra — Guided Exploration & Decision Support Experience**

**Version:** v1.1 (Aligned with BRD/FRD/Data Model/SPL)  
**Status:** FINAL – LOCKED

---

## 1. Purpose of This Document

Dokumen ini mendefinisikan **alur interaksi user ↔ sistem Scentra secara detail** pada level UX dan behavior, bukan visual design.

Dokumen ini berfungsi sebagai:
- kontrak UX untuk frontend implementation,
- referensi perilaku sistem untuk backend & engine,
- pengendali agar UX tidak menyimpang dari fungsi decision support.

Tidak ada keputusan visual (warna, font, layout detail) di dokumen ini.

---

## 2. UX Design Principles (Hard Rules)

1. **Guided, Not Exploratory Chaos**  
   User diarahkan langkah demi langkah, bukan dilepas bebas.

2. **Progressive Disclosure**  
   Informasi hanya muncul saat relevan.

3. **Action Before Explanation**  
   User bertindak dulu, sistem menjelaskan setelahnya.

4. **Aroma First, Performance Later**  
   SPL tidak muncul sebelum rekomendasi.

5. **Low Friction First Value**  
   Nilai dirasakan sebelum login.

---

## 3. High-Level UX Flow

```
Landing
  ↓
Guided Aroma Exploration
  ↓
Preference Visualization
  ↓
Contextual Education (inline)
  ↓
Recommendation + Explanation (Aroma)
  ↓
Performance Context (SPL)
  ↓
Comparison / Iteration
  ↓
(Optional) Save Profile
```

---

## 4. Screen-by-Screen Interaction Specification

---

### Screen 01 — Landing

**User Intent**  
Memahami nilai Scentra dalam <10 detik.

**UI Elements**
- Headline tunggal (problem-oriented)
- Subtext singkat
- CTA utama: "Mulai Eksplorasi Aroma"

**System Behavior**
- Tidak ada data disimpan
- Tidak ada login

**Exit Condition**  
User menekan CTA.

---

### Screen 02 — Guided Aroma Exploration

**User Intent**  
Menunjukkan preferensi tanpa istilah teknis.

**Interaction Model**
- Binary contrast per step (contoh: Warm vs Cool)
- Maksimal 5–7 step

**System Behavior**
- Update preference vector per pilihan
- Tampilkan progress indikator

**Constraints**
- Tidak menampilkan parfum
- Tidak menampilkan SPL

---

### Screen 03 — Preference Visualization

**User Intent**  
Melihat refleksi preferensi diri.

**UI Elements**
- Radar / spectrum chart
- Ringkasan interpretatif (bahasa non-teknis)

**System Behavior**
- Hitung confidence level
- Jangan tampilkan angka mentah

---

### Screen 04 — Contextual Aroma Education

**User Intent**  
Memahami istilah yang muncul.

**Interaction Model**
- Tap / hover istilah aroma

**System Behavior**
- Micro-explanation (1–2 kalimat)
- Tidak memutus flow

---

### Screen 05 — Recommendation Results (Aroma-Focused)

**User Intent**  
Mendapatkan opsi parfum yang masuk akal.

**UI Elements**
- Top 3 rekomendasi
- Reason tags (aroma-based)

**System Behavior**
- Ranking berdasarkan similarity aroma
- Explanation aroma wajib

---

### Screen 06 — Performance Context (SPL)

**User Intent**  
Memahami perilaku parfum saat dipakai.

**UI Elements**
- SPL indicators (Sillage, Projection, Longevity)
- Contextual warning

**System Behavior**
- SPL ditampilkan terpisah dari aroma
- Tidak mempengaruhi ranking

---

### Screen 07 — Comparison View

**User Intent**  
Membandingkan parfum secara rasional.

**Interaction Model**
- Side-by-side comparison

**System Behavior**
- Pisahkan visual aroma vs SPL
- Highlight alignment & divergence

---

### Screen 08 — Iteration Loop

**User Intent**  
Memperbaiki hasil rekomendasi.

**Interaction Model**
- User memilih / menolak rekomendasi

**System Behavior**
- Update preference vector (±0.1)
- Refresh rekomendasi

---

### Screen 09 — Save Preference Profile (Optional)

**User Intent**  
Menyimpan hasil eksplorasi.

**UI Elements**
- CTA save profile
- Login minimal

**System Behavior**
- Persist UserPreferenceProfile

---

## 5. UX Guardrails (Anti-Scope Creep)

- Tidak ada screen tanpa logic backend
- Tidak ada edukasi panjang
- Tidak ada SPL di eksplorasi awal
- Tidak ada login sebelum value

---

## 6. UX Success Criteria

UX dianggap berhasil jika:
- User memahami selera aromanya
- User memahami risiko SPL
- User merasa sistem membantu, bukan menggurui

---

## 7. Document Status

- Status: **FINAL – v1.1**
- Role: UX behavior contract
- Change Policy: Revisi hanya jika FRD atau BRD berubah

Dokumen ini menjadi **referensi UX final** untuk implementasi frontend Scentra.

