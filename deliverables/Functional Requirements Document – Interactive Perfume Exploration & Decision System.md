# FUNCTIONAL REQUIREMENTS DOCUMENT (FRD)
## **Scentra — Interactive Perfume Exploration & Decision Support System**

**Version:** v1.1 (SPL Integrated)  
**Status:** FINAL – LOCKED

---

## 1. Document Purpose

Dokumen ini mendefinisikan **kebutuhan fungsional sistem Scentra secara eksplisit dan terukur**, diturunkan langsung dari **BRD Final v1.1 (SPL Integrated)**.

FRD berfungsi sebagai:
- kontrak fungsional antara visi bisnis dan implementasi teknis,
- acuan utama bagi backend, frontend, dan core engine,
- pengendali scope agar sistem tetap fokus sebagai *decision support system*.

---

## 2. Functional Scope Overview

Fungsi inti sistem dibagi ke dalam **6 domain fungsional**:

1. Guided Aroma Exploration  
2. Preference Profiling  
3. Contextual Aroma Education  
4. Perfume Recommendation  
5. Perfume Performance Context (SPL)  
6. Comparison & Iteration

---

## 3. Functional Requirements

> **Catatan Umum (SPL Integration)**  
> SPL (Sillage, Projection, Longevity) diperlakukan sebagai **lapisan konteks performa parfum**. SPL **tidak mempengaruhi aroma similarity atau preference scoring**, tetapi **wajib hadir dalam rekomendasi dan perbandingan**.

---

### FR-01 — Start Exploration

**Objective**  
Memungkinkan user memulai eksplorasi aroma tanpa hambatan awal.

**User Action**  
- User membuka aplikasi
- User menekan CTA "Mulai Eksplorasi Aroma"

**System Behavior**  
- Sistem membuat sesi eksplorasi baru
- Sistem tidak meminta login

**Business Rules**  
- Setiap sesi memiliki ID unik
- Sesi bersifat sementara sampai disimpan

**Output**  
- User diarahkan ke flow eksplorasi aroma

---

### FR-02 — Guided Aroma Choice

**Objective**  
Mengumpulkan sinyal preferensi aroma melalui pilihan karakter.

**User Action**  
- User memilih salah satu dari dua karakter aroma

**System Behavior**  
- Sistem mencatat pilihan
- Sistem memperbarui preference vector

**Business Rules**  
- Tidak ada jawaban benar/salah
- Jumlah step dibatasi (±5–7)

**Output**  
- Preference vector terbarui

---

### FR-03 — Preference Profiling

**Objective**  
Membangun profil preferensi aroma secara implisit dan bertahap.

**User Action**  
- User menyelesaikan satu atau lebih step eksplorasi

**System Behavior**  
- Sistem memperbarui nilai setiap aroma dimension
- Sistem menghitung confidence level

**Business Rules**  
- Profil bersifat spektrum
- Nilai dibatasi oleh saturation rule

**Output**  
- UserPreferenceProfile

---

### FR-04 — Preference Visualization

**Objective**  
Memberikan refleksi visual atas preferensi aroma user.

**User Action**  
- User mencapai milestone eksplorasi

**System Behavior**  
- Sistem menampilkan visualisasi spektrum/radar
- Sistem menampilkan ringkasan interpretatif

**Business Rules**  
- Tidak menampilkan angka mentah
- Bahasa non-teknis

**Output**  
- Visualisasi profil aroma

---

### FR-05 — Contextual Aroma Education

**Objective**  
Memberikan edukasi singkat yang relevan dengan konteks interaksi.

**User Action**  
- User mengetuk istilah aroma

**System Behavior**  
- Sistem menampilkan micro-explanation

**Business Rules**  
- Maksimal 1–2 kalimat
- Tidak memutus flow eksplorasi

**Output**  
- Informasi aroma kontekstual

---

### FR-06 — Generate Recommendation

**Objective**  
Menghasilkan rekomendasi parfum berdasarkan kecocokan aroma.

**User Action**  
- User menyelesaikan eksplorasi
- User meminta rekomendasi

**System Behavior**  
- Sistem mencocokkan preference vector dengan perfume aroma profile
- Sistem menghitung similarity score

**Business Rules**  
- Rekomendasi bersifat hipotesis
- Jumlah rekomendasi dibatasi (Top 3)

**Output**  
- Daftar parfum terurut

---

### FR-07 — Recommendation Explanation (Aroma + SPL)

**Objective**  
Membangun kepercayaan melalui transparansi rekomendasi.

**User Action**  
- User melihat detail rekomendasi

**System Behavior**  
- Sistem menjelaskan alasan kecocokan aroma
- Sistem menampilkan konteks SPL (sillage, projection, longevity)
- Sistem menyoroti potensi risiko pemakaian

**Business Rules**  
- SPL tidak mengubah skor aroma
- SPL digunakan sebagai decision modifier

**Output**  
- Penjelasan rekomendasi parfum

---

### FR-08 — Perfume Comparison

**Objective**  
Memungkinkan user membandingkan parfum secara rasional.

**User Action**  
- User memilih dua parfum

**System Behavior**  
- Sistem menampilkan perbandingan aroma
- Sistem menampilkan perbandingan SPL secara berdampingan

**Business Rules**  
- Aroma dan SPL dipisahkan secara visual
- Tidak ada penilaian absolut

**Output**  
- Tampilan perbandingan parfum

---

### FR-09 — Iterative Exploration

**Objective**  
Memungkinkan user memperbaiki preferensi melalui iterasi.

**User Action**  
- User menolak/memilih rekomendasi

**System Behavior**  
- Sistem menyesuaikan preference vector

**Business Rules**  
- Penyesuaian bersifat incremental

**Output**  
- Profil preferensi terbarui

---

### FR-10 — Save Preference Profile (Optional)

**Objective**  
Memungkinkan user menyimpan profil aroma.

**User Action**  
- User memilih menyimpan profil

**System Behavior**  
- Sistem meminta login minimal
- Sistem menyimpan UserPreferenceProfile

**Business Rules**  
- Login bukan prasyarat value

**Output**  
- Profil aroma tersimpan

---

## 4. Functional Exclusions

Fungsi berikut **tidak termasuk dalam V1**:

- Pembelian parfum
- Review & rating user
- Fitur sosial
- Gamification
- AI/ML prediktif kompleks
- Pengukuran SPL ilmiah atau real-time

---

## 5. Traceability

Semua functional requirement pada dokumen ini:
- Diturunkan langsung dari BRD Final v1.1
- Konsisten dengan Data Model, Preference Logic, dan UX Flow

---

## 6. Document Status

- Status: **FINAL – v1.1 (SPL Integrated)**
- Role: Functional contract
- Change Policy: Perubahan hanya diperbolehkan jika BRD berubah

Dokumen ini menjadi **acuan wajib** untuk implementasi backend, frontend, dan core engine Scentra.