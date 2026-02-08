# CONCEPTUAL DATA MODEL
## **Scentra — Aroma, Preference & Performance System**

**Version:** v1.2 (SPL Integrated)  
**Status:** FINAL – LOCKED

---

## 1. Purpose of This Document

Dokumen ini mendefinisikan **struktur konseptual data** yang digunakan oleh Scentra untuk:
- merepresentasikan aroma parfum secara objektif,
- memodelkan preferensi olfaktori user,
- serta menyajikan konteks performa parfum (SPL) sebagai pendukung keputusan.

Dokumen ini bersifat **technology-agnostic** dan menjadi acuan langsung bagi:
- preference logic & scoring engine,
- desain database,
- kontrak API,
- dan visualisasi frontend.

---

## 2. Core Design Principles (Non-Negotiable)

1. **Aroma ≠ Performance**  
   Karakter aroma dan perilaku parfum di dunia nyata adalah dua dimensi berbeda.

2. **Preference is Continuous**  
   Preferensi user direpresentasikan sebagai spektrum numerik, bukan label biner.

3. **Explainability First**  
   Setiap representasi data harus bisa dijelaskan ke user.

4. **No Hidden Intelligence**  
   Tidak ada implicit ML atau heuristik tersembunyi di level data.

---

## 3. High-Level Entity Map

```
User
 └─ UserPreferenceProfile

Perfume
 ├─ PerfumeAromaProfile
 └─ PerfumeSPLProfile
```

---

## 4. Core Entities & Definitions

---

### 4.1 AromaDimension

**Purpose**  
Merepresentasikan sumbu persepsi aroma universal.

**Active Dimensions (V1)**

| Dimension | Range | Meaning |
|---------|-------|--------|
| warm_cool | -1 … +1 | Hangat ↔ Sejuk |
| sweet_dry | -1 … +1 | Manis ↔ Kering |
| fresh_spicy | -1 … +1 | Segar ↔ Rempah |
| light_dense | -1 … +1 | Ringan ↔ Padat |
| soft_sharp | -1 … +1 | Lembut ↔ Tajam |

**Rules**
- Nilai selalu berada dalam rentang -1 sampai +1
- Dimensi bersifat independen

---

### 4.2 AromaFamily

**Purpose**  
Memberikan klasifikasi semantik tingkat menengah untuk edukasi dan penjelasan.

**Examples**
- Citrus, Green, Aquatic
- Floral (white, powdery, spicy)
- Woody, Resinous, Smoky
- Gourmand, Ambery

**Rules**
- Parfum dapat memiliki banyak family
- Family tidak digunakan sebagai primary scoring

---

### 4.3 Note

**Purpose**  
Merepresentasikan bahan atau kesan aroma spesifik.

**Attributes**
- name
- level: top | middle | base
- description (short)

**Rules**
- Notes digunakan untuk edukasi & explanation
- Notes tidak digunakan dalam similarity scoring

---

### 4.4 Perfume

**Purpose**  
Merepresentasikan satu entitas parfum.

**Core Attributes**
- perfume_id
- name
- brand
- release_year (optional)

Perfume **tidak menyimpan preferensi user**.

---

### 4.5 PerfumeAromaProfile

**Purpose**  
Menyimpan representasi aroma parfum secara numerik dan struktural.

**Attributes**
- dimension_scores: map<AromaDimension, float>
- family_weights: map<AromaFamily, float>
- dominant_notes: {top, middle, base}

**Rules**
- Semua parfum wajib memiliki aroma profile
- Nilai dimensi mengikuti definisi AromaDimension

---

### 4.6 PerfumeSPLProfile

**Purpose**  
Merepresentasikan performa parfum di dunia nyata.

**Attributes**

| Attribute | Range | Meaning |
|---------|-------|--------|
| sillage | 1–5 | Jejak aroma |
| projection | 1–5 | Jarak aroma tercium |
| longevity | 1–5 | Ketahanan waktu |

**Rules**
- SPL **tidak mempengaruhi aroma similarity**
- SPL digunakan sebagai decision modifier & filter
- Nilai bersifat estimasi konsensus

---

### 4.7 UserPreferenceProfile

**Purpose**  
Merepresentasikan preferensi aroma user.

**Attributes**
- preference_vector: map<AromaDimension, float>
- confidence_level (derived)

**Rules**
- Profil selalu mutable
- Tidak menyimpan SPL preference eksplisit

---

## 5. Key Relationships

| Entity A | Relationship | Entity B |
|--------|--------------|----------|
| Perfume | has | PerfumeAromaProfile |
| Perfume | has | PerfumeSPLProfile |
| Perfume | has many | Note |
| Perfume | classified by | AromaFamily |
| User | has | UserPreferenceProfile |
| UserPreferenceProfile | compared with | PerfumeAromaProfile |

---

## 6. Explicit Non-Relationships

- UserPreferenceProfile **tidak** menyimpan SPL preference
- SPL **tidak** digunakan dalam similarity scoring
- Notes **tidak** digunakan dalam numeric matching

---

## 7. Example Representation

**Perfume:** Example EDP

- Aroma Dimensions:
  - warm_cool: +0.7
  - sweet_dry: -0.4
  - fresh_spicy: -0.2
  - light_dense: +0.5
  - soft_sharp: +0.3

- Aroma Families:
  - Woody (0.6)
  - Spicy (0.3)

- Notes:
  - Top: Bergamot
  - Middle: Cedarwood
  - Base: Vetiver

- SPL:
  - Sillage: 3
  - Projection: 4
  - Longevity: 4

Parfum ini dapat direkomendasikan, dijelaskan, dan dibandingkan **tanpa narasi marketing**.

---

## 8. Validation Checklist

Model dianggap valid jika:

- [ ] Semua parfum memiliki aroma & SPL profile
- [ ] Tidak ada dimensi ambigu
- [ ] SPL tidak mempengaruhi similarity
- [ ] Semua data dapat dijelaskan ke user

---

## 9. Document Status

- Status: **FINAL – v1.2 (SPL Integrated)**
- Role: Canonical data reference
- Change Policy: Perubahan hanya jika BRD berubah

Dokumen ini menjadi **fondasi data resmi** bagi seluruh sistem Scentra.