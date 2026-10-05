# Software Requirements Specification (SRS)
## Football Club Operation Platform (FCOP)

---

## 1. Introduction

### 1.1 Purpose
Dokumen ini menetapkan spesifikasi kebutuhan fungsional dan non-fungsional untuk **Football Club Operation Platform (FCOP)**. Dokumen ini berfungsi sebagai acuan utama bagi tim pengembang, arsitek sistem, penguji (*QA*), insinyur keamanan (*Security Engineer*), serta manajemen klub.

### 1.2 Scope
FCOP adalah platform manajemen operasional klub sepak bola terpadu yang memusatkan pengelolaan data performa, statistik, analisis taktik, kesehatan medis, finansial kontrak, dokumen, logistik operasional, hingga infrastruktur tata kelola keamanan dan observabilitas sistem.

### 1.3 Project Goals & Objectives
Pengembangan FCOP bertujuan untuk:
1. **Centralize football-related operational data:** Memusatkan seluruh data operasional klub ke dalam satu *single source of truth*.
2. **Improve collaboration between football departments:** Meningkatkan kolaborasi dan efisiensi komunikasi antar-departemen (pelatih, medis, analis, pemandu bakat, dan manajemen).
3. **Provide role-specific dashboards:** Menyajikan tampilan dashboard yang disesuaikan khusus dengan peran dan kebutuhan informasi masing-masing pemangku kepentingan.
4. **Improve player and squad management:** Mengoptimalkan pengelolaan pengembangan pemain, beban kerja, serta perencanaan skuat secara keseluruhan.
5. **Support scouting and recruitment workflows:** Menyediakan *pipeline* terstruktur untuk pemantauan target rekrutmen dan analisis pemain bakat.
6. **Give management high-level operational visibility:** Memberikan visibilitas eksekutif bagi jajaran direksi terkait kondisi skuat, finansial kontrak, dan ketersediaan tim.
7. **Establish a foundation for future integrations:** Membangun fondasi arsitektur yang fleksibel untuk integrasi dengan sensor EPTS, API pihak ketiga (Opta/Wyscout), dan alat analisis tingkat lanjut di masa depan.

### 1.4 Background & Business Drivers
Pengelolaan klub profesional melibatkan banyak pemangku kepentingan (*stakeholders*) yang membutuhkan akses data spesifik:
* **Pelatih (Coach):** Membutuhkan data performa harian, papan taktik, beban latihan, dan kebugaran pemain.
* **Analis (Analyst):** Membutuhkan statistik detail dan data rekaman pertandingan.
* **Pemandu Bakat (Scout):** Membutuhkan data *scouting* dan *pipeline* rekrutmen.
* **Tim Medis (Medical Staff):** Membutuhkan rekam medis, status rehabilitasi, dan riwayat kesehatan pemain.
* **Direktur Olahraga (Sporting Director):** Membutuhkan visibilitas menyeluruh terkait komposisi skuat, gaji, dan masa berlaku kontrak.
* **Pemain (Player):** Membutuhkan akses privat yang terbatas hanya pada data pribadi, jadwal, dan klip video miliknya sendiri.

#### Ancaman Keamanan Tanpa IAM & SOC
Tanpa adanya *Identity and Access Management* (IAM), pemantauan keamanan (SOC), dan tata kelola yang ketat, platform berisiko mengalami:
* *Unauthorized access* dan *Data leakage* (kebocoran data medis/kontrak finansial sensitif).
* *Privilege escalation* dan *Credential exposure*.
* *Insecure API access*.
* *Vulnerable dependencies* dan *Vulnerable container images*.
* *Deployment* tanpa *security validation*.

### 1.5 Document Conventions
Setiap persyaratan diidentifikasi menggunakan format `REQ-[MODUL]-[NOMOR]` dengan tingkat prioritas (*High*, *Medium*, *Low*).

---

## 2. Product Overview

### 2.1 Product Perspective
FCOP adalah sistem terpusat berbasis Web Dashboard dan Mobile App yang terintegrasi dengan penyedia identitas, gateway API, serta platform observabilitas untuk menjamin performa dan keamanan operasional klub.

### 2.2 User Classes & Roles (RBAC)
Sistem menerapkan kendali akses berbasis peran (*Role-Based Access Control* / RBAC):
* **Admin:** Pengelolaan infrastruktur, IAM, kebijakan API, dan konfigurasi sistem terpusat.
* **Director (Sporting Director):** Akses tingkat tinggi ke modul Contract, Player, Documents, Scouting, dan laporan operasional.
* **Coach & Analyst:** Akses penuh ke modul Tactical, Match, Player Performance, dan Training.
* **Medical (Medical Staff):** Akses terisolasi dan terenkripsi khusus untuk modul Medical & Fitness.
* **Scout:** Akses khusus ke modul Scouting & Talent Pipeline serta penyusunan laporan rekrutmen.
* **Player:** Akses terbatas (*data isolation*) untuk profil pribadi, jadwal harian, dan laporan medis/performa milik sendiri.

### 2.3 Operating Environment
* **Web Application (React/Vue):** Untuk manajemen, pelatih, medis, dan analis.
* **Mobile Application (iOS/Android):** Untuk pemain dan staf lapangan.
* **Backend:** Environment terkontainerisasi (Docker/Kubernetes) dengan integrasi CI/CD *security scanning*, pemantauan SOC, dan API Gateway.

---

## 3. Requirements

### 3.1 Security, Access Control & System Management

#### 3.1.1 Authentication & Authorization
* **REQ-AUTH-01 (Authentication Core):** Sistem harus mendukung otentikasi aman melalui Login Kredensial terenkripsi, *Single Sign-On* (SSO) berbasis OpenID Connect (OIDC), dan *Multi-Factor Authentication* (MFA) wajib untuk peran eksekutif dan medis.
* **REQ-RBAC-01 (Role-Based Access Control):** Sistem wajib menerapkan RBAC granular yang membatasi hak akses pengguna berdasarkan 6 peran utama: **Admin, Director, Coach, Medical, Scout, dan Player**. Pemain diisolasi total hanya pada data pribadinya (*strict data isolation*).
* **REQ-IAM-01 (Identity & Access Management):** Menyediakan modul manajemen pengguna, pembuatan peran kustom, penetapan hak akses (*permissions*), serta pengelolaan skema konfigurasi identitas terpusat.

#### 3.1.2 Governance, Audit & Security Operations
* **REQ-AUD-01 (Audit Log):** Sistem harus mencatat seluruh aktivitas sensitif dalam log yang *immutable* (siapa melakukan apa, kapan, dari alamat IP mana, dan status eksekusi).
* **REQ-SOC-01 (Security Operations Center / SOC):** Fitur pemantauan kejadian keamanan (*security events*), deteksi aktivitas mencurigakan (*suspicious activity* seperti *brute-force* atau *unauthorized privilege escalation*), dan dasbor status kepatuhan kebijakan keamanan (*policy status*).
* **REQ-ALT-01 (Alerting & Notifications):** Sistem notifikasi otomatis multi-saluran (Email & In-App Push) untuk pemberitahuan operasional mendesak, pengingat kontrak kadaluwarsa, deteksi insiden keamanan, dan perubahan jadwal latihan/pertandingan.

#### 3.1.3 API Management & Observability
* **REQ-APM-01 (API Management):** Pengelolaan antarmuka API mencakup otentikasi API berbasis token/OAuth2, pembatasan laju pemanggilan (*rate limiting*), serta penyediaan dokumentasi API interaktif (OpenAPI/Swagger).
* **REQ-OBS-01 (Observability):** Pengumpulan dan visualisasi telemetri sistem secara terpadu mencakup *Metrics* (penggunaan CPU/RAM/latency), *Logs* (aplikasi dan server), serta *Traces* (pelacakan alur permintaan antar-layanan/microservices).

---

### 3.2 Core Functional Requirements

| ID Persyaratan | Modul | Deskripsi Fungsional & Fitur Utama |
| :--- | :--- | :--- |
| **REQ-HOME-01** | **Home Page** | Dashboard adaptif berbasis peran (menampilkan ringkasan jadwal mendatang, status kebugaran skuat, notifikasi penting, dan pembaruan operasional terkini). |
| **REQ-PLR-01** | **Player Management** | Pengelolaan profil lengkap pemain: biodata, posisi utama/sekunder, kaki dominan, status pemain, dan riwayat klub sebelumnya. |
| **REQ-MTC-01** | **Match Management** | Pengelolaan *fixtures*, penyusunan *lineup* awal, pemain pengganti (*substitutes*), pencatatan *match events* (gol, kartu, pergantian), dan hasil akhir pertandingan. |
| **REQ-PRF-01** | **Player Performance** | Agregasi dan visualisasi statistik pemain: *minutes played*, gol, *assists*, akurasi *passing*, serta statistik bertahan (*tackles, interceptions, clearances*). |
| **REQ-TAC-01** | **Tactical Management** | Fitur penyusunan formasi, *lineup builder* interaktif, papan taktik digital (*tactical board*), dan pemberian instruksi khusus per posisi/pemain. |
| **REQ-MED-01** | **Medical & Fitness** | Pencatatan rekam cedera (*injury records*), tahapan rehabilitasi, pemantauan status kebugaran (*fitness status*), dan indikator ketersediaan pemain (*availability*). |
| **REQ-CTR-01** | **Contract Management** | Pengelolaan rincian kontrak, kalkulasi gaji/bonus, durasi, perpanjangan (*renewal*), dan peringatan masa kadaluwarsa kontrak (*expiry*). |
| **REQ-OPS-01** | **Calendar & Operations** | Manajemen jadwal terpadu mencakup sesi latihan (*training*), pertandingan (*match*), rapat (*meeting*), perjalanan tim (*travel/itinerary*), dan acara klub (*events*). |
| **REQ-DOC-01** | **Documents & Reports** | Penyimpanan dokumen legal/pemain/kontrak/medis terenkripsi, serta pembuatan laporan tergenerasi otomatis (*Player report, Squad report, Training report, Scouting report*). |

---

### 3.3 Quality of Service (Non-Functional Requirements)
* **REQ-QOS-SEC (Data Protection & Encryption):** Enkripsi data sensitif (dokumen medis dan finansial kontrak) menggunakan standar AES-256 saat tersimpan (*at rest*) dan TLS 1.3 saat ditransmisikan (*in transit*).
* **REQ-QOS-PERF (Performance):** Dashboard utama dan papan taktik harus dimuat dalam waktu kurang dari 1.5 detik pada koneksi internet standar.
* **REQ-QOS-AVAIL (Availability):** Ketersediaan sistem minimum 99.9% uptime, terutama selama jam operasional latihan dan hari pertandingan (*matchday*).

---

## 4. Verification & Traceability

### 4.1 Verification Methods
* **Automated Security Scanning:** Penilaian otomatis pada kontainer dan dependensi saat CI/CD pipeline berjalan.
* **Penetration Testing & IAM/RBAC Audit:** Verifikasi keterisolasian data antar peran (khususnya hak akses peran *Player* dan *Medical Staff*).
* **User Acceptance Testing (UAT):** Pengujian skenario kerja langsung oleh Pelatih, Analis, Dokter Klub, Pemandu Bakat, dan Direktur Olahraga.

### 4.2 Traceability Matrix

| ID Persyaratan | Metode Verifikasi | Lingkungan Uji | Kriteria Lolos |
| :--- | :--- | :--- | :--- |
| **REQ-AUTH / RBAC / IAM** | Penetration Test & Audit | Staging / Security Pipeline | 0 celah *privilege escalation*, otentikasi OIDC/MFA berjalan lancar. |
| **REQ-AUD / SOC / ALT** | Security Simulation Test | Staging | Setiap aksi sensitif tercatat di Audit Log & deteksi anomali memicu Alerting < 2 detik. |
| **REQ-APM / OBS** | Load & Telemetry Test | Staging / Production | API Rate limiting aktif, dokumentasi OpenAPI valid, *Metrics/Logs/Traces* terekam. |
| **REQ-PLR / MTC / PRF** | UAT & Integration Test | Staging | Data statistik & profil ter-update akurat real-time. |
| **REQ-TAC / MED / CTR** | Data Isolation Check | Staging | Pemain tidak bisa membuka data taktik/kontrak/medis orang lain. |
| **REQ-DOC / OPS** | Functional & System Test | Staging / Production | Dokumen ter-generate presisi & agenda kalender terintegrasi. |

---

## 5. Appendixes

### Appendix A: User Access Matrix (RBAC)

| Modul / Fitur | Admin | Director | Coach | Medical | Scout | Player |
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
| **Auth & IAM Configuration**| Full | No Access | No Access | No Access | No Access | No Access |
| **Audit Log & SOC** | Full | Read Only | No Access | No Access | No Access | No Access |
| **API Management & Observability**| Full | No Access | No Access | No Access | No Access | No Access |