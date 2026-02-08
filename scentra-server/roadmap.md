# 📘 **Scentra — System Development Roadmap**

**Version:** v1.1 (Post-Design Lock)
**Status:** FINAL – IMPLEMENTATION READY

> **Scope:**
> Scentra adalah **logic-driven fullstack system** untuk eksplorasi aroma, pemetaan preferensi olfaktori, dan decision support pemilihan parfum.
>
> Seluruh fase **design & definition telah SELESAI dan DIKUNCI**:
>
> * BRD Final v1.1 (SPL Integrated)
> * FRD Final v1.1
> * Conceptual Data Model Final v1.2
> * Preference Logic & Scoring Rules Final v1.1
> * UX Detail Flow Final v1.1
>
> Roadmap ini berfokus **murni pada implementasi**, dimulai dari backend/core engine.

---

## 🧱 System Overview

Scentra dibangun sebagai **decision-support system**, bukan marketplace dan bukan UI-first product.

Komponen utama:

* **Core Preference Engine**
  Membentuk preferensi aroma, menghitung similarity, dan menghasilkan ranking.

* **Application Backend**
  Menyediakan API, orchestration, dan persistence.

* **Frontend Web App**
  Mewujudkan UX eksplorasi, visualisasi, dan penjelasan.

Nilai utama sistem **berada di engine**, bukan di visual.

---

## 🏗️ High-Level Architecture

```
[ Web Frontend (Next.js) ]
          |
          v
[ Application Backend (Go / Fiber) ]
          |
          v
[ Core Preference Engine (Go) ]
```

---

## 🔹 Technology Stack (Locked)

### Backend

* Language: Go
* Framework: Fiber
* Architecture: Modular Monolith
* Persistence: In-memory (early) → PostgreSQL (post-MVP)
* Auth: Optional (post-MVP)

### Frontend

* Framework: Next.js (App Router)
* Visualization: Radar / spectrum charts

### Infrastructure

* Docker (local-first)
* No cloud dependency in V1

---

# 🚀 EPIC 0 — Core Preference Engine (FOUNDATION)

**Goal:**
Mengimplementasikan seluruh logika preferensi dan scoring secara terisolasi, deterministic, dan teruji.

---

## 0.1 Engine Foundation

* [x] Define `engine/` package structure
* [x] Implement `PreferenceVector`
* [x] Implement `PerfumeAromaProfile`
* [x] Implement `PerfumeSPLProfile`
* [x] Define aroma dimensions constants

---

## 0.2 Preference Update Logic

* [x] Implement exploration update rules
* [x] Implement saturation guard
* [x] Implement confidence calculation
* [x] Unit test preference evolution

---

## 0.3 Matching & Ranking Logic

* [x] Implement Manhattan distance similarity
* [x] Implement aroma family adjustment
* [x] Enforce SPL exclusion from scoring
* [x] Implement ranking & tie-breaking rules
* [x] Unit test deterministic output

---

# 🚀 EPIC 1 — Application Backend (API & Orchestration)

**Goal:**
Mengekspos engine Scentra melalui API yang bersih dan konsisten.

---

## 1.1 Backend Core Setup

* [x] Initialize Go + Fiber project
* [x] Environment configuration
* [x] Structured logging
* [x] Health check endpoint (`GET /health`)

---

## 1.2 Exploration API

* [x] `POST /exploration/start`
* [x] `POST /exploration/step`
* [x] Session-based preference handling
* [x] Temporary in-memory state

---

## 1.3 Recommendation API

* [ ] `GET /recommendations`
* [ ] Attach aroma explanation
* [ ] Attach SPL context & warnings
* [ ] Deterministic response validation

---

## 1.4 Comparison API

* [ ] `GET /compare`
* [ ] Aroma comparison payload
* [ ] SPL comparison payload

---

## 1.5 Persistence

* [ ] UserPreferenceProfile storage
* [ ] Perfume dataset persistence
* [ ] JWT auth
* [ ] JWT auth middleware

---

# 🖥️ EPIC 2 — Frontend Web Application

**Goal:**
Merealisasikan UX Scentra secara presisi sesuai UX Detail Flow.

---

## 2.1 Frontend Foundation

* [ ] Initialize Next.js project
* [ ] App router & layout
* [ ] API client abstraction

---

## 2.2 Guided Exploration UI

* [ ] Binary choice components
* [ ] Progress indicator
* [ ] Session continuity

---

## 2.3 Preference Visualization

* [ ] Radar / spectrum visualization
* [ ] Interpretive labels (no raw numbers)

---

## 2.4 Recommendation & Comparison UI

* [ ] Recommendation cards
* [ ] Explanation blocks (aroma + SPL)
* [ ] Side-by-side comparison view

---

# 📦 EPIC 3 — Integration & Hardening

**Goal:**
Menjadikan sistem stabil, reproducible, dan demo-ready.

---

## 3.1 Integration Testing

* [ ] Engine ↔ Backend integration tests
* [ ] Frontend ↔ Backend smoke tests

---

## 3.2 Containerization

* [ ] Dockerfile (backend)
* [ ] Dockerfile (frontend)
* [ ] Docker Compose orchestration

---

# 📄 EPIC 4 — Documentation & Handover

**Goal:**
Menjadikan Scentra portfolio-grade dan mudah dipahami.

---

## 4.1 Documentation

* [ ] `README.md`
* [ ] Architecture diagram
* [ ] API reference
* [ ] Preference logic summary

---

## 4.2 Final Deliverables

* [ ] Source code repository
* [ ] Demo screenshots / GIF
* [ ] Completed roadmap checklist

---

## ✅ Roadmap Status

* Phase: **IMPLEMENTATION READY**
* Current Focus: **EPIC 0.1 — Engine Foundation**

> Tidak ada deliverable tambahan sebelum coding.
> Semua risiko selanjutnya harus diselesaikan melalui **implementasi**, bukan dokumen.
