# PREFERENCE LOGIC & SCORING RULES
## **Scentra — Aroma Preference & Decision Engine**

**Version:** v1.1 (Aligned with Data Model v1.2 & SPL Integrated)  
**Status:** FINAL – LOCKED

---

## 1. Purpose of This Document

Dokumen ini mendefinisikan **aturan logika deterministik** yang digunakan Scentra untuk:
- membangun preferensi aroma user,
- menghitung kecocokan antara user dan parfum,
- menghasilkan rekomendasi yang dapat dijelaskan.

Dokumen ini **tidak mencakup Machine Learning** dan seluruh logic bersifat:
- rule-based,
- deterministic,
- explainable.

---

## 2. Core Principles

1. **Explainability over Accuracy Illusion**  
   Sistem harus bisa menjelaskan alasan di balik setiap rekomendasi.

2. **Aroma First, Performance Second**  
   Aroma menentukan kecocokan; SPL hanya memberi konteks pemakaian.

3. **Progressive Preference Formation**  
   Preferensi dibentuk secara bertahap dan dapat berubah.

4. **No Hidden Heuristics**  
   Tidak ada aturan implisit di luar dokumen ini.

---

## 3. Preference Vector Definition

### 3.1 Active Aroma Dimensions (V1)

Dimensi aktif yang digunakan oleh engine:

| Dimension | Range | Meaning |
|---------|-------|--------|
| warm_cool | -1 … +1 | Hangat ↔ Sejuk |
| sweet_dry | -1 … +1 | Manis ↔ Kering |
| fresh_spicy | -1 … +1 | Segar ↔ Rempah |
| light_dense | -1 … +1 | Ringan ↔ Padat |
| soft_sharp | -1 … +1 | Lembut ↔ Tajam |

### 3.2 Preference Vector Structure

```
PreferenceVector {
  warm_cool: float,
  sweet_dry: float,
  fresh_spicy: float,
  light_dense: float,
  soft_sharp: float
}
```

Nilai awal seluruh dimensi = `0.0` (netral).

---

## 4. Guided Exploration → Preference Update Rules

### 4.1 Exploration Step Model

Setiap langkah eksplorasi menyajikan **binary contrast** antar dimensi.

Contoh:
- Warm vs Cool
- Sweet vs Dry

### 4.2 Update Formula

```
new_value = old_value + (direction × step_weight)
```

Default:
- `direction` = +1 atau -1
- `step_weight` = 0.2

### 4.3 Saturation Rule

```
if new_value > 1.0: new_value = 1.0
if new_value < -1.0: new_value = -1.0
```

Tujuan: mencegah ekstrem palsu.

---

## 5. Confidence Level Calculation

Confidence merepresentasikan **stabilitas preferensi**, bukan kecocokan.

```
confidence = average(|dimension_value|)
```

Interpretasi:
- 0.0 – 0.3 → exploratory
- 0.3 – 0.6 → forming
- 0.6 – 1.0 → stable

Confidence **tidak mempengaruhi ranking**, hanya UX messaging.

---

## 6. Perfume Matching Logic

### 6.1 Perfume Aroma Vector

Setiap parfum direpresentasikan oleh `PerfumeAromaProfile`:

```
PerfumeAromaVector {
  warm_cool: float,
  sweet_dry: float,
  fresh_spicy: float,
  light_dense: float,
  soft_sharp: float
}
```

### 6.2 Similarity Calculation

Metode: **Weighted Manhattan Distance**

```
distance = Σ |user_dim - perfume_dim| × weight
```

Default:
- `weight = 1.0` untuk semua dimensi

Similarity Score:

```
similarity = 1 - (distance / max_distance)
```

---

## 7. Aroma Family Adjustment (Secondary)

AromaFamily digunakan sebagai **penyesuaian minor**, bukan penentu utama.

```
adjusted_score = similarity + (family_overlap × family_weight)
```

Default:
- `family_weight = 0.1`

Rules:
- Tidak boleh mengalahkan dimensi aroma
- Digunakan untuk ranking halus

---

## 8. SPL Handling Rules (Hard Boundary)

### 8.1 Explicit Non-Scoring Rule

SPL **TIDAK BOLEH**:
- mempengaruhi similarity score
- mempengaruhi ranking utama
- masuk ke preference vector

### 8.2 SPL Usage

SPL digunakan untuk:
- explanation context
- warning pemakaian
- optional filtering (UX level)

---

## 9. Ranking & Recommendation Rules

1. Urutkan parfum berdasarkan `adjusted_score`
2. Ambil Top 3
3. Jika skor berdekatan:
   - variasikan aroma family
   - hindari hasil terlalu homogen

---

## 10. Recommendation Explanation Rules

Setiap rekomendasi **WAJIB** menghasilkan:

1. **Primary Aroma Match**  
   Dimensi dengan jarak terdekat

2. **Secondary Context**  
   Aroma family & notes pendukung

3. **Performance Context (SPL)**  
   Sillage, projection, longevity + risiko

Tidak ada rekomendasi tanpa penjelasan.

---

## 11. Iterative Feedback Logic

Jika user:
- memilih rekomendasi
- menolak rekomendasi

Maka:
- dimensi terkait diperkuat/dilemahkan (±0.1)

Ini adalah feedback manual, bukan ML.

---

## 12. Guardrails & Constraints

- Engine bersifat deterministic
- Input sama → output sama
- Tidak ada klaim kecocokan absolut
- Tidak ada heuristik tersembunyi

---

## 13. Validation Checklist

- [ ] Semua rekomendasi dapat dijelaskan
- [ ] SPL tidak mempengaruhi scoring
- [ ] Preferensi berkembang logis
- [ ] Tidak ada dimensi dominan tak terkendali

---

## 14. Document Status

- Status: **FINAL – v1.1**
- Role: Canonical preference logic
- Change Policy: Revisi hanya jika Data Model atau BRD berubah

Dokumen ini menjadi **otoritas tunggal** untuk implementasi engine Scentra.