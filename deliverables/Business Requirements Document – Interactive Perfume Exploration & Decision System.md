# BUSINESS REQUIREMENTS DOCUMENT (BRD)
## **Scentra — Interactive Perfume Exploration & Decision Support System**

**Version:** v1.1 (SPL Integrated)  
**Status:** FINAL – LOCKED

---

## 1. Purpose & Vision

### 1.1 Purpose
Scentra adalah sistem digital yang dirancang untuk membantu pengguna:
- memahami karakter aroma parfum secara terstruktur,
- mengenali preferensi olfaktori personal secara bertahap,
- serta mengambil keputusan pemilihan parfum yang lebih rasional dan sadar konteks.

Scentra **tidak bertujuan menjual parfum**, melainkan mendukung proses berpikir pengguna sebelum membeli atau memakai parfum.

### 1.2 Vision
Menjadi platform eksplorasi aroma dan decision support yang:
- mengubah pengalaman aroma yang abstrak menjadi struktur yang dapat dipahami,
- mengedukasi tanpa menggurui,
- transparan terhadap keterbatasan rekomendasi,
- dan membantu pengguna memilih parfum yang *cocok secara aroma dan konteks pemakaian*.

---

## 2. Problem Statement

### 2.1 Core Problems
1. Pengguna tidak memiliki *vocabulary aroma* untuk mendeskripsikan parfum.
2. Pengguna tidak benar-benar memahami preferensi aromanya sendiri.
3. Pemilihan parfum sering berbasis brand, tren, atau opini subjektif orang lain.
4. Pengguna sering mengabaikan **performa parfum di dunia nyata** (terlalu menyengat, terlalu lemah, cepat hilang).

### 2.2 Impact
- Tingginya kegagalan blind-buy.
- Parfum terasa “tidak cocok” meskipun aromanya disukai.
- Frustrasi dan kebingungan saat memilih parfum untuk konteks tertentu (kantor, malam, harian).

---

## 3. Target Users

### 3.1 Primary User — Perfume Explorer
- Pemula hingga intermediate dalam dunia parfum.
- Ingin memahami aroma dan performa sebelum membeli.
- Tidak ingin membaca artikel panjang atau teknis.

### 3.2 Secondary User — Perfume Enthusiast
- Sudah berpengalaman dengan berbagai parfum.
- Tertarik pada analisis aroma, perbandingan, dan alternatif.
- Peduli pada detail seperti longevity dan projection.

### 3.3 Non-Target Users
- Seller / distributor parfum.
- Reviewer komersial.
- Pengguna yang hanya mencari harga atau diskon.

---

## 4. Value Proposition (Non-Negotiable)

Scentra harus secara konsisten memberikan:

1. **Clarity**  
   Aroma yang abstrak diterjemahkan menjadi struktur yang dapat dipahami.

2. **Self-awareness**  
   Pengguna memahami preferensi aromanya sendiri melalui eksplorasi terarah.

3. **Decision Support**  
   Rekomendasi parfum disertai alasan dan batasan yang jelas.

4. **Contextual Fit Awareness (SPL)**  
   Pengguna memahami *bagaimana parfum berperilaku saat dipakai* melalui informasi **Sillage, Projection, dan Longevity**, sebagai konteks keputusan.

Fitur yang tidak memperkuat keempat nilai ini dianggap tidak relevan.

---

## 5. Scope Definition

### 5.1 In-Scope (V1)

#### A. Guided Aroma Exploration
- Eksplorasi aroma berbasis pilihan karakter.
- Tidak mengandalkan pengetahuan awal pengguna.

#### B. Contextual Aroma Education
- Edukasi singkat dan kontekstual.
- Muncul sebagai respons terhadap interaksi pengguna.

#### C. Preference Profiling
- Sistem membangun profil aroma secara implisit.
- Profil bersifat spektrum, bukan kategori kaku.

#### D. Recommendation with Explanation
- Rekomendasi parfum berbasis kecocokan aroma.
- Disertai alasan dan potensi ketidakcocokan.

#### E. Perfume Performance Context (SPL)
- Sistem menyajikan **Sillage, Projection, dan Longevity** sebagai konteks keputusan.
- SPL berfungsi sebagai *decision modifier*, **bukan** penentu kecocokan aroma.
- SPL ditampilkan pada tahap rekomendasi dan perbandingan, bukan eksplorasi awal.

---

### 5.2 Out-of-Scope (V1)

- Marketplace atau penjualan parfum.
- Review dan rating user.
- Fitur sosial (follow, like, share).
- Gamification.
- Machine Learning prediktif kompleks.

---

## 6. Core User Journey (Business-Level)

1. User memulai eksplorasi tanpa login.
2. User mengeksplorasi karakter aroma.
3. Sistem membangun profil preferensi aroma.
4. Sistem memberikan insight dan edukasi kontekstual.
5. Sistem memberikan rekomendasi parfum + konteks SPL.
6. User membandingkan dan mengiterasi pilihan.
7. User dapat menyimpan profil secara opsional.

---

## 7. Success Metrics

### 7.1 Primary Metrics
- Completion rate eksplorasi aroma.
- Engagement eksplorasi → rekomendasi.
- Return usage.

### 7.2 Qualitative Indicators
- Pengguna merasa lebih memahami selera aromanya.
- Rekomendasi dianggap masuk akal dan jujur.

---

## 8. Key Assumptions

1. Pengguna bersedia mengeksplorasi aroma tanpa langsung melihat produk.
2. Edukasi mikro lebih efektif daripada artikel panjang.
3. Transparansi rekomendasi meningkatkan trust.
4. Informasi SPL membantu keputusan tanpa harus presisi absolut.

---

## 9. Risks & Constraints

### 9.1 Risks
- Ketidakkonsistenan data aroma antar sumber.
- Kesalahpahaman istilah aroma.
- Penyederhanaan berlebihan.
- **Ekspektasi berlebihan terhadap SPL** (dianggap objektif padahal estimasi).

### 9.2 Constraints
- Sistem berjalan tanpa ML kompleks di fase awal.
- UX harus ramah bagi user awam.
- Dataset awal terbatas dan dikurasi manual.
- Nilai SPL bersifat indikatif, bukan pengukuran ilmiah.

---

## 10. Strategic Non-Goals

- Tidak menjanjikan parfum pasti cocok.
- Tidak menggantikan pengalaman mencium langsung.
- Tidak menjadi otoritas absolut.
- Tidak mengklaim SPL sebagai nilai objektif universal.

---

## 11. Document Status

- Status: **FINAL – v1.1 (SPL Integrated)**
- Role: Root business document
- Change Policy: Revisi hanya jika terjadi perubahan visi produk fundamental

Dokumen ini menjadi **sumber kebenaran utama** untuk FRD, Data Model, Preference Logic, UX Flow, dan Roadmap Scentra.