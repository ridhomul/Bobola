# Entity Relationship Diagram (ERD)

**Football Club OS**

Dokumen ini menggambarkan model data fisik yang berlaku pada lima database
layanan Football Club OS. ERD ini adalah dokumen pendukung; sumber kebenaran
skema adalah migrasi SQL di `services/*/migrations/`.

| Item | Keterangan |
| --- | --- |
| Status | Dokumen pendukung; menggambarkan skema yang sudah dimigrasikan |
| Tanggal | 2026-11-10 |
| Cakupan | Player, Match, Performance, Medical, Contract |
| Sumber skema | `services/<domain>/migrations/*.sql` |
| Keputusan terkait | ADR-0002, ADR-0004, ADR-0005, ADR-0006, ADR-0007, ADR-0010, ADR-0011, ADR-0012, ADR-0013, ADR-0015 |

Jika dokumen ini berbeda dengan migrasi, migrasi adalah sumber kebenaran untuk
skema fisik dan dokumen ini harus diperbarui. Untuk aturan produk dan
permission, PRD dan ADR tetap menjadi acuan.

## 1. Cara membaca ERD

- Setiap layanan memiliki database PostgreSQL sendiri. Tidak ada foreign key
  antar-database.
- Garis putus-putus (`||..o{`) menunjukkan **referensi logis** yang divalidasi
  melalui internal HTTP API, bukan constraint database.
- `PK` berarti primary key. `UK` berarti ada aturan unik; detail partial index
  dijelaskan pada bagian tabel.
- Tabel `goose_db_version` milik goose tidak ditampilkan karena merupakan
  metadata migrasi, bukan tabel domain.
- `audit_events` muncul di tiga database (player, medical, contract) karena
  setiap layanan memiliki tabel auditnya sendiri. Tidak ada database audit
  terpusat dan tidak ada join lintas database.

## 2. Peta database

| Domain | Layanan | Database | Tabel |
| --- | --- | --- | --- |
| Player | Player Service | `fcos_player` | `players`, `audit_events` |
| Match | Match Service | `fcos_match` | `matches` |
| Performance | Performance Service | `fcos_performance` | `performances` |
| Medical | Medical Service | `fcos_medical` | `medical_records`, `audit_events` |
| Contract | Contract Service | `fcos_contract` | `contracts`, `audit_events` |

Database dan role dimiliki oleh layanan masing-masing sesuai
[ADR-0002](adr/0002-database-ownership.md). Sebuah layanan tidak boleh membaca
atau menulis database layanan lain.

## 3. Model konseptual lintas domain

```mermaid
erDiagram
    PLAYERS ||..o{ PERFORMANCES : "player_id (logis)"
    PLAYERS ||..o{ MEDICAL_RECORDS : "player_id (logis)"
    PLAYERS ||..o{ CONTRACTS : "player_id (logis)"
    MATCHES ||..o{ PERFORMANCES : "match_id (logis)"
```

| Relasi | Kardinalitas | Implementasi fisik |
| --- | --- | --- |
| `players` ke `performances` | 1 : 0..N | `performances.player_id` (UUID, tanpa FK) |
| `matches` ke `performances` | 1 : 0..N | `performances.match_id` (UUID, tanpa FK) |
| `players` ke `medical_records` | 1 : 0..N | `medical_records.player_id` (UUID, tanpa FK) |
| `players` ke `contracts` | 1 : 0..N | `contracts.player_id` (UUID, tanpa FK); maksimal satu kontrak `active` per pemain |
| `audit_events` ke resource | logis | `resource_type` + `resource_id` berupa teks; tanpa FK |

`performances` memiliki unique constraint `(player_id, match_id)`, sehingga
seorang pemain hanya boleh memiliki satu record performa untuk satu
pertandingan. Sebuah pertandingan tetap dapat memiliki banyak record performa,
yaitu satu untuk setiap pemain yang tampil.

## 4. ERD fisik per database

### 4.1 Database `fcos_player`

```mermaid
erDiagram
    PLAYERS {
        uuid id PK
        text full_name
        date date_of_birth
        char nationality
        text position
        text dominant_foot
        integer height_cm
        numeric weight_kg
        integer jersey_number UK
        text current_club_status
        timestamptz archived_at
        timestamptz created_at
        timestamptz updated_at
        text profile_photo_path
    }
    AUDIT_EVENTS {
        uuid id PK
        timestamptz occurred_at
        text actor_subject
        text actor_role
        text action
        text resource_type
        text resource_id
        text request_id
        text outcome
    }
```

#### Tabel `players`

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | — | Primary key; UUID dibuat oleh layanan |
| `full_name` | `text` | tidak | — | Panjang 1–200 karakter setelah trim |
| `date_of_birth` | `date` | tidak | — | Minimal `1900-01-01`; layanan menolak tanggal masa depan |
| `nationality` | `char(2)` | tidak | — | Kode ISO 3166-1 alpha-2, harus `^[A-Z]{2}$` |
| `position` | `text` | tidak | — | `goalkeeper`, `defender`, `midfielder`, `forward` |
| `dominant_foot` | `text` | tidak | — | `left`, `right`, `both` |
| `height_cm` | `integer` | ya | — | 100–250 cm |
| `weight_kg` | `numeric(4,1)` | ya | — | 20.0–250.0 kg, satu angka desimal |
| `jersey_number` | `integer` | ya | — | 1–99; unik hanya di antara pemain yang belum diarsipkan |
| `current_club_status` | `text` | tidak | `'active'` | `active`, `loaned_out`, `suspended`, `retired`, `released` |
| `archived_at` | `timestamptz` | ya | — | `NULL` untuk pemain aktif; arsip bukan penghapusan |
| `created_at` | `timestamptz` | tidak | `now()` | Waktu dibuat |
| `updated_at` | `timestamptz` | tidak | `now()` | Diperbarui oleh layanan pada setiap perubahan |
| `profile_photo_path` | `text` | ya | — | Nama file JPEG di luar database; pola `^[a-f0-9-]{36}(-[a-f0-9]+)?\.jpg$` |

Indeks dan constraint khusus:

- `players_jersey_number_active_uniq` — unique partial index pada
  `jersey_number` untuk baris dengan `jersey_number IS NOT NULL AND
  archived_at IS NULL`.
- `players_archived_at_idx` — indeks pada `archived_at`.
- Arsip tidak menghapus baris dan tidak mengubah UUID. Nomor jersey pemain
  yang sudah diarsipkan tetap tersimpan sebagai riwayat.
- Foto profil disimpan sebagai file di volume terpisah; database hanya
  menyimpan nama file. Nama file aktual berbentuk
  `<player-uuid>-<random-hex>.jpg`.

#### Tabel `audit_events`

Tabel ini identik dengan `audit_events` di database medical dan contract.
Detail kolom ada di [bagian 4.6](#46-tabel-audit_events-di-tiga-database).

### 4.2 Database `fcos_match`

```mermaid
erDiagram
    MATCHES {
        uuid id PK
        text opponent
        text competition
        date match_date
        text venue
        text home_away
        text match_status
        integer goals_for
        integer goals_against
        timestamptz created_at
        timestamptz updated_at
    }
```

#### Tabel `matches`

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | — | Primary key; UUID dibuat oleh layanan |
| `opponent` | `text` | tidak | — | Panjang 1–120 karakter setelah trim |
| `competition` | `text` | tidak | — | Panjang 1–120 karakter setelah trim |
| `match_date` | `date` | tidak | — | Minimal `1900-01-01`; pertandingan `completed` tidak boleh bertanggal masa depan |
| `venue` | `text` | ya | — | Jika ada, panjang 1–200 karakter setelah trim |
| `home_away` | `text` | tidak | — | `home` atau `away` |
| `match_status` | `text` | tidak | `'scheduled'` | `scheduled`, `live`, `completed`, `postponed`, `cancelled` |
| `goals_for` | `integer` | ya | — | Gol klub; harus `>= 0` |
| `goals_against` | `integer` | ya | — | Gol lawan; harus `>= 0` |
| `created_at` | `timestamptz` | tidak | `now()` | Waktu dibuat |
| `updated_at` | `timestamptz` | tidak | `now()` | Diperbarui oleh layanan pada setiap perubahan |

Constraint dan indeks khusus:

- `matches_score_state` — `goals_for` dan `goals_against` wajib terisi jika
  `match_status = 'completed'`, dan wajib `NULL` untuk status lainnya.
- `matches_match_date_idx` — indeks pada `match_date`.
- Tidak ada kolom arsip. Status `cancelled` adalah keadaan terminal untuk
  pertandingan yang tidak dimainkan.

### 4.3 Database `fcos_performance`

```mermaid
erDiagram
    PERFORMANCES {
        uuid id PK
        uuid player_id
        uuid match_id
        date match_date
        integer minutes_played
        integer goals
        integer assists
        integer passes_completed
        integer passes_attempted
        integer key_passes
        integer tackles
        integer interceptions
        integer clearances
        integer shots
        integer shots_on_target
        integer yellow_cards
        integer red_cards
        timestamptz created_at
        timestamptz updated_at
    }
```

#### Tabel `performances`

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | `gen_random_uuid()` | Primary key |
| `player_id` | `uuid` | tidak | — | Referensi logis ke `fcos_player.players.id`; tanpa FK |
| `match_id` | `uuid` | tidak | — | Referensi logis ke `fcos_match.matches.id`; tanpa FK |
| `match_date` | `date` | tidak | — | Diisi saat create; dipakai untuk filter dan sort periode. Bukan FK dan tidak otomatis tersinkron jika tanggal match berubah |
| `minutes_played` | `integer` | tidak | — | 0–130 |
| `goals` | `integer` | tidak | — | `>= 0` |
| `assists` | `integer` | tidak | — | `>= 0` |
| `passes_completed` | `integer` | tidak | — | `>= 0` |
| `passes_attempted` | `integer` | tidak | — | `>= 0` dan `>= passes_completed` |
| `key_passes` | `integer` | tidak | `0` | `>= 0` |
| `tackles` | `integer` | tidak | — | `>= 0` |
| `interceptions` | `integer` | tidak | — | `>= 0` |
| `clearances` | `integer` | tidak | — | `>= 0` |
| `shots` | `integer` | tidak | `0` | `>= 0` |
| `shots_on_target` | `integer` | tidak | `0` | `>= 0` dan `<= shots` |
| `yellow_cards` | `integer` | tidak | `0` | 0–2 |
| `red_cards` | `integer` | tidak | `0` | 0–1 |
| `created_at` | `timestamptz` | tidak | `now()` | Waktu dibuat |
| `updated_at` | `timestamptz` | tidak | `now()` | Waktu diperbarui |

Constraint dan indeks khusus:

- `uq_performances_player_match` — unique `(player_id, match_id)`.
- `idx_performances_player_date` — indeks `(player_id, match_date)`.
- `idx_performances_match` — indeks `match_id`.
- `idx_performances_date` — indeks `match_date`.
- `match_date` adalah salinan saat pencatatan, bukan foreign key. Jika tanggal
  pertandingan diubah setelah record performa dibuat, record performa tidak
  otomatis tersinkron.

### 4.4 Database `fcos_medical`

```mermaid
erDiagram
    MEDICAL_RECORDS {
        uuid id PK
        uuid player_id
        text injury_type
        date injury_date
        text diagnosis
        text rehabilitation_status
        text recovery_status
        text availability_status
        text medical_notes
        timestamptz created_at
        timestamptz updated_at
    }
    AUDIT_EVENTS {
        uuid id PK
        timestamptz occurred_at
        text actor_subject
        text actor_role
        text action
        text resource_type
        text resource_id
        text request_id
        text outcome
    }
```

#### Tabel `medical_records`

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | `gen_random_uuid()` | Primary key |
| `player_id` | `uuid` | tidak | — | Referensi logis ke `fcos_player.players.id`; tanpa FK |
| `injury_type` | `text` | tidak | — | Panjang 1–100 karakter setelah trim |
| `injury_date` | `date` | tidak | — | Validasi layanan menolak tanggal sebelum `1900-01-01` dan tanggal masa depan |
| `diagnosis` | `text` | tidak | — | Panjang 1–500 karakter setelah trim |
| `rehabilitation_status` | `text` | tidak | — | `not_required`, `not_started`, `in_progress`, `completed` |
| `recovery_status` | `text` | tidak | — | `diagnosed`, `under_treatment`, `recovering`, `fully_recovered` |
| `availability_status` | `text` | tidak | — | `available`, `doubtful`, `unavailable` |
| `medical_notes` | `text` | ya | — | Maksimal 2.000 karakter |
| `created_at` | `timestamptz` | tidak | `now()` | Waktu dibuat |
| `updated_at` | `timestamptz` | tidak | `now()` | Waktu diperbarui |

Constraint dan indeks khusus:

- `idx_medical_player_date` — indeks `(player_id, injury_date DESC)`.
- `idx_medical_availability` — indeks `(player_id, availability_status)`.
- `idx_medical_recovery` — indeks `recovery_status`.
- `injury_date` hanya memiliki constraint `NOT NULL` di database; batas tanggal
  ditegakkan oleh validasi layanan.
- Tidak ada kolom arsip dan tidak ada endpoint delete. Kebijakan retensi
  interim di [ADR-0006](adr/0006-data-retention.md) tetap berlaku; penghapusan
  atau anonimisasi memerlukan ADR baru.

#### Tabel `audit_events`

Tabel ini identik dengan `audit_events` di database player dan contract.
Detail kolom ada di [bagian 4.6](#46-tabel-audit_events-di-tiga-database).

### 4.5 Database `fcos_contract`

```mermaid
erDiagram
    CONTRACTS {
        uuid id PK
        uuid player_id
        date start_date
        date end_date
        numeric salary_amount
        text salary_currency
        text salary_period
        text contract_status
        text renewal_option_type
        integer renewal_extension_months
        date renewal_notification_deadline
        text renewal_terms
        timestamptz created_at
        timestamptz updated_at
    }
    AUDIT_EVENTS {
        uuid id PK
        timestamptz occurred_at
        text actor_subject
        text actor_role
        text action
        text resource_type
        text resource_id
        text request_id
        text outcome
    }
```

#### Tabel `contracts`

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | `gen_random_uuid()` | Primary key |
| `player_id` | `uuid` | tidak | — | Referensi logis ke `fcos_player.players.id`; tanpa FK |
| `start_date` | `date` | tidak | — | Tanggal mulai kontrak |
| `end_date` | `date` | tidak | — | Harus lebih besar dari `start_date` |
| `salary_amount` | `numeric(14,2)` | tidak | — | `>= 0` |
| `salary_currency` | `text` | tidak | — | Tepat 3 karakter dan huruf kapital semua; validasi layanan hanya menerima A–Z |
| `salary_period` | `text` | tidak | — | `weekly`, `monthly`, `annual` |
| `contract_status` | `text` | tidak | — | `draft`, `active`, `expired`, `terminated` |
| `renewal_option_type` | `text` | tidak | `'none'` | `none`, `club_option`, `player_option`, `mutual_option` |
| `renewal_extension_months` | `integer` | ya | — | Jika ada: 1–60 |
| `renewal_notification_deadline` | `date` | ya | — | Jika ada: harus sebelum `end_date` |
| `renewal_terms` | `text` | ya | — | Maksimal 1.000 karakter |
| `created_at` | `timestamptz` | tidak | `now()` | Waktu dibuat |
| `updated_at` | `timestamptz` | tidak | `now()` | Waktu diperbarui |

Constraint dan indeks khusus:

- `idx_contracts_player_active` — unique partial index pada `player_id` untuk
  baris dengan `contract_status = 'active'`. Artinya seorang pemain hanya boleh
  memiliki satu kontrak aktif pada satu waktu, tetapi riwayat kontrak tetap
  boleh banyak.
- `idx_contracts_player_id`, `idx_contracts_status`,
  `idx_contracts_start_date`, dan `idx_contracts_end_date` — indeks untuk
  pencarian dan pelaporan.
- Tidak ada kolom arsip dan tidak ada endpoint delete. Kebijakan retensi
  interim di [ADR-0006](adr/0006-data-retention.md) tetap berlaku; penghapusan
  atau anonimisasi memerlukan ADR baru.
- `renewal_option_type = 'none'` menghapus detail renewal pada lapisan
  layanan; database tetap mengizinkan kolom renewal bernilai `NULL`.

#### Tabel `audit_events`

Tabel ini identik dengan `audit_events` di database player dan medical.
Detail kolom ada di [bagian 4.6](#46-tabel-audit_events-di-tiga-database).

### 4.6 Tabel `audit_events` di tiga database

`audit_events` adalah tabel append-only milik layanan yang menerbitkan event.
Tabel ini ada di `fcos_player`, `fcos_medical`, dan `fcos_contract`. Tabel yang
sama tidak ada di `fcos_match` dan `fcos_performance`.

```mermaid
erDiagram
    AUDIT_EVENTS {
        uuid id PK
        timestamptz occurred_at
        text actor_subject
        text actor_role
        text action
        text resource_type
        text resource_id
        text request_id
        text outcome
    }
```

| Kolom | Tipe | Null | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `uuid` | tidak | `gen_random_uuid()` | Primary key |
| `occurred_at` | `timestamptz` | tidak | `now()` | Waktu kejadian |
| `actor_subject` | `text` | tidak | — | Subject dari identity provider (Clerk) |
| `actor_role` | `text` | tidak | — | Role yang dipakai saat aksi |
| `action` | `text` | tidak | — | Aksi yang dilakukan, misalnya `player.create`, `medical.read`, atau `contract.update` |
| `resource_type` | `text` | tidak | — | Jenis resource, misalnya `medical_record` |
| `resource_id` | `text` | tidak | `''` | ID resource sebagai teks; bukan FK |
| `request_id` | `text` | tidak | `''` | Correlation/request ID |
| `outcome` | `text` | tidak | — | `success`, `denied`, `failure` |

Indeks dan aturan:

- `idx_audit_events_occurred_at` — `(occurred_at DESC)`.
- `idx_audit_events_actor` — `(actor_subject, occurred_at DESC)`.
- `idx_audit_events_resource` — `(resource_type, resource_id)`.
- Trigger `audit_events_no_update_delete` menolak `UPDATE` dan `DELETE`.
- Event audit tidak boleh memuat diagnosis, medical notes, salary, detail
  renewal, token, atau request body.
- Setiap database memiliki salinan tabel dan indeksnya sendiri. Tidak ada
  query audit lintas database.

## 5. Aturan integritas lintas domain

### 5.1 Validasi referensi

Referensi antar-domain divalidasi melalui internal HTTP sebelum data disimpan:

| Referensi | Endpoint internal | Data yang dikembalikan | Digunakan oleh |
| --- | --- | --- | --- |
| Player | `GET /internal/v1/players/{id}/reference` | `id`, `archived` | Performance, Medical, Contract |
| Match | `GET /internal/v1/matches/{id}/reference` | `id`, `match_date` | Performance |

Aturan yang berlaku:

- Penulisan baru ditolak jika pemain sudah diarsipkan.
- Jika layanan referensi tidak dapat dihubungi, penulisan ditolak dengan
  `503 dependency_unavailable`; data dengan referensi yang belum tervalidasi
  tidak boleh disimpan.
- Referensi yang sudah tersimpan tidak dihapus atau di-cascade ketika pemain
  diarsipkan atau pertandingan dibatalkan.
- Tidak ada Redis atau cache referensi; Redis belum memiliki use case yang
  disetujui.
- Tidak ada join SQL lintas database. Pelaporan lintas domain harus melalui API
  atau read model yang disetujui kemudian.

### 5.2 Uniqueness dan state

| Aturan | Ditegakkan di |
| --- | --- |
| Nomor jersey unik di antara pemain non-arsip | Unique partial index `players_jersey_number_active_uniq` |
| Satu performa per pemain per pertandingan | Unique constraint `uq_performances_player_match` |
| Maksimal satu kontrak aktif per pemain | Unique partial index `idx_contracts_player_active` |
| Skor hanya ada pada pertandingan `completed` | Check constraint `matches_score_state` |
| Audit tidak dapat diubah atau dihapus | Trigger append-only |

### 5.3 Arsip, pembatalan, dan retensi

- `players.archived_at` adalah satu-satunya mekanisme arsip di model data.
  Arsip tidak menghapus baris dan tidak mengubah UUID.
- Pertandingan tidak memiliki kolom arsip; status `cancelled` adalah keadaan
  terminal.
- `medical_records` dan `contracts` tidak memiliki kolom arsip dan tidak
  mengekspos endpoint delete. Kebijakan retensi interim di
  [ADR-0006](adr/0006-data-retention.md) tetap berlaku; penghapusan atau
  anonimisasi memerlukan ADR baru.
- Tidak ada cascading delete antar-domain karena tidak ada foreign key
  lintas-database.

## 6. Data sensitif

- Data medis hanya berada di `fcos_medical.medical_records`. Database player
  tidak menyimpan diagnosis, catatan medis, atau status klinis.
- Data kontrak, termasuk salary dan renewal, hanya berada di
  `fcos_contract.contracts`. Database player tidak menyimpan salary atau detail
  renewal.
- `audit_events` menyimpan metadata akses, bukan isi record sensitif.
- ERD ini menampilkan nama kolom untuk keperluan teknis. Nama kolom tersebut
  tidak berarti bahwa semua role boleh membaca nilainya. Pembatasan akses
  mengikuti [ADR-0005](adr/0005-permission-matrix.md) dan
  [ADR-0015](adr/0015-m3-rbac-summaries.md); ringkasan medis dan kontrak tidak
  boleh membawa field penuh.
- Pengembangan, pengujian, dan demo wajib menggunakan data sintetis.

## 7. Yang belum dimodelkan

ERD ini hanya mencakup lima domain yang sudah memiliki migrasi. Beberapa
kemampuan yang disebut di PRD/SRS/DFD belum memiliki tabel dan tidak boleh
dianggap sudah ada:

- identitas, user, role, dan permission (dikelola Clerk dan konfigurasi
  layanan, bukan tabel domain);
- tactical management, lineup, formasi, dan match events;
- scouting dan recruitment pipeline;
- calendar, training, travel, dan club events;
- documents dan generated reports;
- notifikasi dan alerting;
- reporting read model lintas domain;
- Redis, NATS, atau penyimpanan pesan lain.

Menambahkan salah satu area di atas memerlukan requirement, migration, dan
keputusan arsitektur tersendiri.

## 8. Perubahan skema

1. Perubahan skema dilakukan melalui migration baru milik layanan yang
   bersangkutan. Jangan mengedit migration yang sudah diterapkan.
2. Perubahan pada relasi lintas domain, kepemilikan database, atau data
   sensitif memerlukan ADR baru atau pembaruan ADR yang berlaku.
3. Dokumen ERD ini diperbarui dalam perubahan yang sama dengan migration.
4. Migration harus diuji pada database disposable dan tetap mengikuti
   [ADR-0010](adr/0010-migrations.md).
5. Jangan menambahkan foreign key lintas database; referensi tetap berupa UUID
   yang divalidasi melalui API.

## 9. Referensi

- [PRD](PRD.md)
- [ADR-0002 — Database ownership](adr/0002-database-ownership.md)
- [ADR-0004 — Service communication](adr/0004-service-communication.md)
- [ADR-0005 — Permission matrix](adr/0005-permission-matrix.md)
- [ADR-0006 — Medical and contract data retention](adr/0006-data-retention.md)
- [ADR-0007 — Schema conventions](adr/0007-schema-conventions.md)
- [ADR-0010 — Database migrations with goose](adr/0010-migrations.md)
- [ADR-0011 — Player and Match domain values](adr/0011-player-match-domain-values.md)
- [ADR-0012 — M3 authorization and audit seam](adr/0012-m3-auth-audit-seam.md)
- [ADR-0013 — Profile photo storage](adr/0013-profile-photo-storage.md)
- [ADR-0015 — M3 RBAC enforcement and restricted summaries](adr/0015-m3-rbac-summaries.md)
- [Data flow diagram](dfd.md)
- [API conventions](api-conventions.md)
