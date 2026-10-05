# Software Requirements Specification (SRS)
## Football Club Operation Platform (FCOP)

---

## 1. Introduction

### 1.1 Purpose
Dokumen ini menetapkan spesifikasi kebutuhan fungsional dan non-fungsional untuk **Football Club Operation Platform (FCOP)**. Dokumen ini menjadi acuan resmi bagi tim pengembang, arsitek sistem, penguji (*QA*), serta manajemen klub.

### 1.2 Scope
FCOP adalah platform manajemen operasional klub sepak bola terpadu yang memusatkan pengelolaan data performa, statistik, analisis taktik, kesehatan medis, finansial kontrak, dokumen, hingga logistik operasional.

### 1.3 Background & Business Drivers
Pengelolaan klub profesional melibatkan banyak pemangku kepentingan (*stakeholders*) yang membutuhkan akses data spesifik:
* **Pelatih (Coach):** Membutuhkan data performa harian, taktik, dan kebugaran pemain.
* **Analis (Analyst):** Membutuhkan statistik detail dan data pertandingan.
* **Pemandu Bakat (Scout):** Membutuhkan data *scouting* dan *pipeline* rekrutmen.
* **Tim Medis (Medical Staff):** Membutuhkan data medis dan riwayat rekam kesehatan pemain.
* **Direktur Olahraga (Sporting Director):** Membutuhkan visibilitas menyeluruh terkait komposisi skuat, gaji, dan masa berlaku kontrak.
* **Pemain (Player):** Membutuhkan akses privat yang terbatas hanya pada data pribadi dan jadwal miliknya sendiri.

#### Ancaman Keamanan Tanpa IAM & Tata Kelola
Tanpa adanya *Identity and Access Management* (IAM) serta batasan keamanan yang ketat, platform berisiko mengalami:
* *Unauthorized access* dan *Data leakage* (kebocoran data medis/kontrak finansial sensitif).
* *Privilege escalation* dan *Credential exposure*.
* *Insecure API access*.
* *Vulnerable dependencies* dan *Vulnerable container images*.
* *Deployment* tanpa *security validation*.

### 1.4 Document Conventions
Setiap persyaratan diidentifikasi menggunakan format `REQ-[MODUL]-[NOMOR]` dengan tingkat prioritas (*High*, *Medium*, *Low*).

---

## 2. Product Overview

### 2.1 Product Perspective
FCOP adalah sistem terpusat berbasis Web Dashboard dan Mobile App yang berfungsi sebagai *single source of truth* untuk seluruh aktivitas operasional klub.

### 2.2 User Classes & Roles
* **System Admin:** Pengelolaan infrastruktur, konfigurasi IAM, dan audit log.
* **Sporting Director:** Akses penuh ke modul Contract, Player, Documents, dan Reports.
* **Coach & Analyst:** Akses penuh ke modul Tactical, Match, Player Performance, dan Training.
* **Medical Staff:** Akses khusus dan terisolasi ke modul Medical & Fitness.
* **Scout:** Akses khusus ke modul Scouting Reports dan Talent Database.
* **Player:** Akses terbatas (read-only) untuk profil pribadi, jadwal harian, dan laporan medis/performa pribadi.

### 2.3 Operating Environment
* **Web Application (React/Vue):** Untuk manajemen, pelatih, medis, dan analis.
* **Mobile Application (iOS/Android):** Untuk pemain dan staf lapangan.
* **Backend:** Environment terkontainerisasi (Docker/Kubernetes) dengan pemindaian kerentanan otomatis (*security scanning*).

---

## 3. Requirements

### 3.1 Identity & Access Management (IAM) & Security
* **REQ-IAM-01 (Role-Based Access Control):** Sistem harus menerapkan RBAC ketat. Pemain hanya dapat melihat data miliknya sendiri (*data isolation*), sementara tim medis memiliki area terenkripsi khusus data medis.
* **REQ-IAM-02 (Authentication & Safeguards):** Mendukung *Multi-Factor Authentication* (MFA), enkripsi kredensial, serta deteksi *credential exposure*.
* **REQ-IAM-03 (API & Deployment Security):** Seluruh API endpoint wajib menggunakan autentikasi token (OAuth2/JWT). Pipeline CI/CD wajib menyertakan pemindaian kerentanan kontainer (*container image scanning*) dan pengujian dependensi (*dependency vulnerability check*) sebelum *deployment*.

### 3.2 Core Functional Requirements

| ID Persyaratan | Modul | Deskripsi Fungsional & Fitur Utama |
| :--- | :--- | :--- |
| **REQ-HOME-01** | **Home Page** | Dashboard adaptif berbasis peran (menampilkan ringkasan jadwal mendatang, status kebugaran skuat, notifikasi penting, dan pembaruan terkini). |
| **REQ-PLR-01** | **Player Management** | Pengelolaan profil lengkap pemain: biodata, posisi utama/sekunder, kaki dominan, status pemain, dan riwayat klub sebelumnya. |
| **REQ-MTC-01** | **Match Management** | Pengelolaan *fixtures*, penyusunan *lineup* awal, pemain pengganti (*substitutes*), pencatatan *match events* (gol, kartu, pergantian), dan hasil akhir pertandingan. |
| **REQ-PRF-01** | **Player Performance** | Agregasi dan visualisasi statistik pemain: *minutes played*, gol, *assists*, akurasi *passing*, serta statistik bertahan (*tackles, interceptions, clearances*). |
| **REQ-TAC-01** | **Tactical Management** | Fitur penyusunan formasi, *lineup builder* interaktif, papan taktik digital (*tactical board*), dan pemberian instruksi khusus per posisi/pemain. |
| **REQ-MED-01** | **Medical & Fitness** | Pencatatan rekam cedera (*injury records*), tahapan rehabilitasi, pemantauan status kebugaran (*fitness status*), dan indikator ketersediaan pemain (*availability*). |
| **REQ-CTR-01** | **Contract Management** | Pengelolaan rincian kontrak, kalkulasi gaji/bonus, durasi, perpanjangan (*renewal*), dan peringatan masa kadaluwarsa kontrak (*expiry*). |
| **REQ-OPS-01** | **Calendar & Operations** | Manajemen jadwal terpadu mencakup sesi latihan (*training*), pertandingan (*match*), rapat (*meeting*), perjalanan tim (*travel/itinerary*), dan acara klub (*events*). |
| **REQ-DOC-01** | **Documents & Reports** | Penyimpanan dokumen legal/pemain/kontrak/medis terenkripsi, serta pembuatan laporan tergenerasi otomatis (*Player report, Squad report, Training report, Scouting report*). |
| **REQ-ALT-01** | **Alerting / Notifications** | Sistem notifikasi otomatis (push/email/in-app) untuk jadwal mendesak, pengingat kontrak akan habis, status cedera baru, dan perubahan taktik. |

### 3.3 Quality of Service (Non-Functional Requirements)
* **REQ-QOS-SEC (Data Protection):** Enkripsi data sensitif (dokumen medis dan finansial kontrak) menggunakan standar AES-256 saat tersimpan (*at rest*) dan TLS 1.3 saat ditransmisikan (*in transit*).
* **REQ-QOS-PERF (Performance):** Dashboard utama dan papan taktik harus dimuat dalam waktu kurang dari 1.5 detik pada koneksi internet standar.
* **REQ-QOS-AVAIL (Availability):** Ketersediaan sistem minimum 99.9% uptime, terutama selama jam operasional latihan dan hari pertandingan (*matchday*).

---

## 4. Verification & Traceability

### 4.1 Verification Methods
* **Automated Security Scanning:** Penilaian otomatis pada kontainer dan dependensi saat CI/CD pipeline berjalan.
* **Penetration Testing & IAM Audit:** Verifikasi keterisolasian data antar peran (khususnya hak akses peran *Player* dan *Medical Staff*).
* **User Acceptance Testing (UAT):** Pengujian skenario kerja langsung oleh Pelatih, Analis, Dokter Klub, dan Direktur Olahraga.

### 4.2 Traceability Matrix

| ID Persyaratan | Metode Verifikasi | Lingkungan Uji | Kriteria Lolos |
| :--- | :--- | :--- | :--- |
| **REQ-IAM-01 s/d 03** | Penetration Test & Audit | Staging / Security Pipeline | 0 celah *privilege escalation* & image lolos scan. |
| **REQ-PLR / MTC / PRF** | UAT & Integration Test | Staging | Data statistik & profil ter-update akurat real-time. |
| **REQ-TAC / MED / CTR** | Data Isolation Check | Staging | Pemain tidak bisa membuka data taktik/kontrak/medis orang lain. |
| **REQ-DOC / OPS / ALT** | Functional & System Test | Staging / Production | Dokumen ter-generate presisi & notifikasi terkirim < 2 detik. |

---

## 5. Appendixes

### Appendix A: User Access Matrix (RBAC)

| Modul | Admin | Sporting Director | Coach & Analyst | Medical Staff | Scout | Player |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Home Page** | Full | Full | Full | Full | Full | Custom (Own) |
| **Player Management** | Full | Full | Read/Update | Read Only | Read Only | Read Only (Own) |
| **Match Management** | Full | Read Only | Full | Read Only | Read Only | Read Only |
| **Player Performance** | Full | Read Only | Full | Read Only | Read Only | Read Only (Own) |
| **Tactical Management**| Full | Read Only | Full | No Access | No Access | Read Only |
| **Medical & Fitness** | Full | Summary Only| Summary Only| Full | No Access | Read Only (Own) |
| **Contract Management**| Full | Full | No Access | No Access | No Access | No Access |
| **Calendar & Ops** | Full | Full | Full | Full | Read Only | Read Only (Own) |
| **Documents & Reports**| Full | Full | Team Reports | Medical Only | Scout Reports| Own Docs |
| **IAM Configuration** | Full | No Access | No Access | No Access | No Access | No Access |