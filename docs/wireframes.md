# Wireframes (Low-Fidelity)

**Football Club OS**

Dokumen ini menggambarkan struktur layar aplikasi Angular yang berlaku saat
ini. Wireframe bersifat low-fidelity: fokus pada hierarki informasi, navigasi,
aksi utama, dan state, bukan pada visual final.

| Item | Keterangan |
| --- | --- |
| Status | Dokumen pendukung; menggambarkan route dan template yang sudah ada |
| Tanggal | 2026-11-10 |
| Cakupan | Sign in, shell aplikasi, Overview, Squad, Matches, Performance, Medical, Contracts, 404 |
| Sumber | `frontend/src/app/app.routes.ts`, template fitur, dan permission service |
| Dokumen terkait | [PRD](PRD.md), [DFD](dfd.md), [ERD](erd.md), [ADR-0005](adr/0005-permission-matrix.md), [ADR-0015](adr/0015-m3-rbac-summaries.md) |

Arah visual saat ini adalah **framed sheet**: chrome bernuansa hijau muda,
lembar kerja putih, tipografi IBM Plex, dan aksen hijau untuk data serta satu
kontrol utama. Detail token ada di `frontend/src/styles.css`. Jika wireframe
berbeda dengan implementasi, kode Angular adalah sumber kebenaran untuk layout.

State dan catatan aksesibilitas di dokumen ini menggambarkan perilaku yang
dituju. Jika implementasi belum memenuhinya, perlakukan itu sebagai gap, bukan
sebagai klaim bahwa perilaku tersebut sudah berjalan.

Seluruh contoh data di dokumen ini adalah data sintetis. Jangan memasukkan data
pemain, medis, atau kontrak nyata ke wireframe, screenshot, atau dokumen.

## 1. Cara membaca wireframe

- `+---+` adalah batas panel atau tabel.
- `[ Button ]` adalah tombol atau tautan aksi.
- `[________]` adalah input teks.
- `[ value v ]` adalah select.
- `[x]` adalah tombol tutup.
- `...` berarti konten berulang atau dipotong.
- `>` menandai item navigasi aktif.
- `↔` berarti area dapat di-scroll horizontal.

Wireframe menunjukkan visibilitas UI berdasarkan permission, tetapi **bukan**
batas keamanan. Backend tetap yang memutuskan akses. Route guard dan
penyembunyian tombol hanya membantu pengalaman pengguna.

## 2. Peta layar dan navigasi

```mermaid
flowchart TD
    SignIn["/sign-in"] --> Shell["Authenticated app shell"]
    Shell --> Home["/ — Overview"]
    Shell --> Players["/players — Squad"]
    Players --> PlayerNew["/players/new"]
    Players --> PlayerDetail["/players/:id"]
    PlayerDetail --> PlayerEdit["/players/:id/edit"]
    Shell --> Matches["/matches"]
    Matches --> MatchNew["/matches/new"]
    Matches --> MatchDetail["/matches/:id"]
    MatchDetail --> MatchEdit["/matches/:id/edit"]
    Shell --> Performance["/performances"]
    Shell --> Medical["/medical"]
    Shell --> Contracts["/contracts"]
    Shell --> NotFound["** — 404"]
```

### 2.1 Inventaris layar

| Route | Layar | Akses UI | Aksi utama | State penting |
| --- | --- | --- | --- | --- |
| `/sign-in` | Sign in | Belum terautentikasi | Masuk dengan akun klub | Error autentikasi |
| `/` | Overview | Terautentikasi | Tambah pemain/pertandingan atau buka profil | Loading, tanpa fixture, error per panel |
| `/players` | Squad | `player:read` | Tambah pemain jika `player:create` | Loading, kosong, error, pagination |
| `/players/new` | Add player | `player:create` | Simpan pemain | Validasi, saving, error umum |
| `/players/:id` | Player detail | `player:read` atau `player:own` | Edit, arsip, ubah foto | Loading, error, konfirmasi arsip |
| `/players/:id/edit` | Edit player | `player:update` | Simpan perubahan | Validasi, saving, error umum |
| `/matches` | Matches | `match:read` | Tambah pertandingan jika `match:create` | Loading, kosong, error, pagination |
| `/matches/new` | Add match | `match:create` | Simpan pertandingan | Validasi, skor kondisional |
| `/matches/:id` | Match detail | `match:read` | Edit jika `match:update` | Loading, error, skor `—` |
| `/matches/:id/edit` | Edit match | `match:update` | Simpan perubahan | Validasi, transisi status, skor |
| `/performances` | Performance | `performance:read` atau `performance:own` | Catat performa jika `performance:create` | Tab, loading, kosong, error |
| `/medical` | Medical | `medical:read`, `medical:summary`, atau `medical:own` | Catat cedera jika `medical:write` | Summary vs full, loading, kosong |
| `/contracts` | Contracts | `contract:read`, `contract:summary`, atau `contract:own` | Catat kontrak jika `contract:write` | Summary vs full, loading, kosong |
| `**` | 404 | Terautentikasi | Kembali ke Overview | — |

### 2.2 Navigasi berdasarkan role

| Role | Item sidebar | Aksi yang terlihat |
| --- | --- | --- |
| Admin | Overview, Squad, Matches, Performance, Medical, Contracts | Semua aksi pemain/pertandingan; baca/tulis medis dan kontrak |
| Director | Overview, Squad, Matches, Performance, Medical, Contracts | Baca pemain/pertandingan/performa; ringkasan medis; tulis kontrak |
| Coach | Overview, Squad, Matches, Performance, Medical, Contracts | Buat/ubah pemain dan pertandingan; catat performa; ringkasan medis/kontrak |
| Scout | Overview, Squad, Matches, Performance | Baca saja |
| Medical | Overview, Squad, Matches, Performance, Medical | Baca pemain/pertandingan/performa; tulis medis |
| Player | Overview, My profile, Matches, My performance, My medical, My contract | Baca data sendiri; tanpa aksi tulis |

Catatan: `audit:read` ada di permission service, tetapi belum ada route atau
layar audit di aplikasi Angular saat ini. Jangan menampilkan menu audit sampai
layarnya benar-benar dibuat.

## 3. Shell aplikasi

### 3.1 Desktop — lebar >= 1024px

```text
+----------------------+---------------------------------------------------------------+
| [logo] Football Club | Club desk / Overview                                Tue, 10 Nov |
|        OS            +---------------------------------------------------------------+
|                      |                                                               |
| CLUB                 |  Overview                                                     |
| > Overview           |  Tue, 10 November 2026 · Next fixture in 4 days               |
|   Squad              |                                                [ Add player ] |
|   Matches            |                                                               |
|   Performance        |  +------------------------------------+  +-------------------+  |
|   Medical            |  | Next fixture              In 4 days |  | Squad             |  |
|   Contracts          |  | +------+  Example Cup · Home        |  | 24 registered     |  |
|                      |  | |  14  |  Northside FC              |  | GK 2  DF 8        |  |
|                      |  | |  NOV |  14 Nov 2026 · Example Park|  | MF 9  FW 5        |  |
|                      |  | +------+                 [ View ]  |  | [ View all ]      |  |
|                      |  +------------------------------------+  +-------------------+  |
|                      |                                                               |
|                      |  +------------------------------------+  +-------------------+  |
|                      |  | Recent results          W D L W W  |  | Club areas        |  |
|                      |  | 09 Nov  Northside FC     2–1       |  | Performance    >  |  |
|                      |  | 02 Nov  Riverside FC     0–0       |  | Medical        >  |  |
|                      |  | 26 Oct  City Athletic    1–3       |  | Contracts      >  |  |
|                      |  | [ All matches ]                    |  |                   |  |
|                      |  +------------------------------------+  +-------------------+  |
|                      |                                                               |
| [AR] Alex Rivera     |  Football Club OS · Internal club management                  |
|      Administrator   |                                                               |
| [-> Sign out]        |                                                               |
+----------------------+---------------------------------------------------------------+
```

Perilaku shell:

- Sidebar desktop memiliki lebar `14.5rem` dan tetap terlihat saat halaman
  di-scroll.
- Item aktif memakai latar `--surface` dan teks tebal; item lain memakai warna
  muted.
- Topbar menampilkan breadcrumb `Club desk / <halaman>` dan tanggal hari ini.
- `Skip to main content` adalah elemen pertama untuk pengguna keyboard.
- Footer berada di bawah lembar kerja, bukan bagian dari konten halaman.
- Bagian akun menampilkan inisial, nama, role, dan tombol `Sign out`.

### 3.2 Tablet/mobile — lebar < 1024px

```text
+--------------------------------------+
| [=]  Football Club OS          [AR]  |
+--------------------------------------+
|                                      |
|  Overview                            |
|  Tue, 10 November 2026               |
|                                      |
|  +--------------------------------+  |
|  | Next fixture                   |  |
|  | 14 Nov · Northside FC          |  |
|  | Example Cup · Home             |  |
|  | [ View match ]                 |  |
|  +--------------------------------+  |
|                                      |
|  +--------------------------------+  |
|  | Squad                          |  |
|  | 24 registered                  |  |
|  +--------------------------------+  |
|                                      |
+--------------------------------------+
```

Saat `[=]` ditekan:

```text
+----------------------------+
| [logo] Football Club OS [x]|
|                            |
| CLUB                       |
| > Overview                 |
|   Squad                    |
|   Matches                  |
|   Performance              |
|   Medical                  |
|   Contracts                |
|                            |
| [AR] Alex Rivera           |
|      Administrator         |
| [-> Sign out]              |
+----------------------------+
```

Perilaku mobile:

- Sidebar menjadi drawer dari kiri dengan scrim; lebar `min(20rem, 86vw)` dan
  `100vw` pada layar sangat kecil.
- Topbar disembunyikan. Lembar kerja kehilangan border dan radius.
- Padding konten turun dari `1.5rem` menjadi `1rem`.
- Tombol tutup dan scrim dapat dioperasikan dengan keyboard.

## 4. Sign in

Route: `/sign-in`

```text
+--------------------------------------+---------------------------------------------+
| FOOTBALL CLUB OS                     |  Sign in                                    |
|                                      |  Use your club account to access the        |
| One club.                            |  internal platform.                         |
| One record.                          |                                             |
|                                      |  +---------------------------------------+  |
| Players, fixtures, performance,      |  |  [ Clerk sign-in component ]          |  |
| medical and contracts in one         |  |  Email / password / SSO               |  |
| internal workspace.                  |  +---------------------------------------+  |
|                                      |                                             |
| Internal platform · Authorised staff |                                             |
+--------------------------------------+---------------------------------------------+
```

State:

| State | Tampilan |
| --- | --- |
| Default | Panel Clerk dirender di kolom kanan |
| Error autentikasi | Kotak error dengan `role="alert"` menggantikan panel Clerk |
| Mobile < 832px | Satu kolom: brand ringkas di atas, panel sign-in di bawah |
| Loading Clerk | Area sign-in kosong sementara, tanpa layout shift besar |

Jangan menampilkan pesan yang membedakan “email tidak ditemukan” dan “password
salah”. Gunakan pesan autentikasi yang generik.

## 5. Overview

Route: `/`

### 5.1 Staff — contoh Admin

```text
Overview
Tue, 10 November 2026 · Next fixture in 4 days                      [ Add player ]

+--------------------------------------------------+  +-------------------------+
| Next fixture                        In 4 days    |  | Squad                   |
|                                                  |  | 24 registered           |
|  +------+  Example Cup · Home                    |  | GK 2  DF 8  MF 9  FW 5  |
|  |  14  |  Northside FC                           |  | [ View all ]            |
|  |  NOV |  14 Nov 2026 · Example Park              |  +-------------------------+
|  +------+                          [ View match ] |
+--------------------------------------------------+  +-------------------------+
| Recent results                      W D L W W    |  | Club areas              |
|                                                  |  | Performance          >  |
| 09 Nov  Northside FC               2–1           |  | Medical              >  |
| 02 Nov  Riverside FC               0–0           |  | Contracts            >  |
| 26 Oct  City Athletic              1–3           |  |                         |
| [ All matches ]                                  |  |                         |
+--------------------------------------------------+  +-------------------------+
```

Perilaku:

- Tombol header mengikuti permission: `Add player` untuk `player:create`,
  `Add match` untuk `match:create`, `My profile` untuk `player:own`; role tanpa
  aksi tersebut tidak melihat tombol header.
- Panel `Squad` hanya muncul jika `player:read`.
- Panel `Club areas` hanya menampilkan area yang boleh dibaca role tersebut.
  Contoh: Medical melihat Performance dan Medical; Scout melihat Performance
  saja; Player melihat area miliknya sendiri.
- `Next fixture` memakai skeleton saat loading; error panel memiliki
  `Try again`.
- `Recent results` menampilkan maksimal tiga hasil dan form maksimal lima
  pertandingan.
- Jika tidak ada fixture, tampil `No fixture is scheduled.` dan tombol
  `Add match` hanya untuk role dengan `match:create`.

### 5.2 Player — data sendiri

```text
Overview
Tue, 10 November 2026 · Next fixture in 4 days                 [ My profile ]

+--------------------------------------------------+  +-------------------------+
| Next fixture                        In 4 days    |  | My profile              |
| ...                                              |  | A. Example              |
|                                                  |  | #8 · Midfielder · Active|
|                                                  |  | [ Open profile ]        |
+--------------------------------------------------+  +-------------------------+
| Recent results                                   |  | Club areas              |
| ...                                              |  | My performance       >  |
|                                                  |  | My medical           >  |
|                                                  |  | My contract          >  |
+--------------------------------------------------+  +-------------------------+
```

Player tidak melihat ringkasan skuat. Panel profil hanya dirender jika
`player:own` dan token memiliki `player_id`.

## 6. Squad

### 6.1 Daftar pemain

Route: `/players`

```text
Players                                                          [ Add player ]
Search, filter, and maintain the club's player profiles.

+----------------+----------------+----------------+----------------+--------------+
| Search...      | Position: All  | Status: All    | Archived: Off  | [Apply][Reset]|
+----------------+----------------+----------------+----------------+--------------+
24 players                                                       Sorted by name
+--------------------------------------------------------------------------------+
| Player             | Position   | Foot | Jersey | Status   | Archive | Actions  |
|--------------------+------------+------+--------+----------+---------+----------|
| A. Example         | Midfielder | R    | 8      | Active   | —       | View     |
|   ID               |            |      |        |          |         |          |
| B. Sample          | Defender   | L    | 4      | Active   | —       | View     |
| C. Example         | Forward    | R    | 9      | Loaned   | —       | View     |
| ...                |            |      |        |          |         |          |
+--------------------------------------------------------------------------------+
[ Previous ]                        Showing 1–10 of 24                        [ Next ]
```

State:

| State | Tampilan |
| --- | --- |
| Loading | Skeleton `Loading players…` |
| Kosong | `No players found` + `Add player` jika boleh |
| Error | `ErrorState` dengan request ID dan `Try again` |
| Filter tanpa hasil | Empty state, filter tetap terlihat |
| Mobile | Tabel scroll horizontal; kolom pertama sticky |

Filter yang tersedia: search nama, posisi, status klub, dan arsip
(`Active records`, `Archived only`, `All records`). Tombol `Apply` mengirim
filter; `Reset` mengembalikan default.

### 6.2 Detail pemain

Route: `/players/:id`

```text
< Back to players

+---------+----------------------------------------------------------------------+
| [photo] |  A. Example                                          [ Active ]     |
|         |  [ Edit ]  [ Archive ]                                              |
| [Change]|                                                                     |
| [Remove]|                                                                     |
+---------+----------------------------------------------------------------------+
+----------------+----------------+----------------+----------------+
| Date of birth  | Nationality    | Position       | Dominant foot  |
| 01 Jan 2000    | ID             | Midfielder     | Right          |
+----------------+----------------+----------------+----------------+
| Height         | Weight         | Jersey number  | Created        |
| 180 cm         | 75.0 kg        | 8              | 10 Nov 2026    |
+----------------+----------------+----------------+----------------+
Last updated 10 Nov 2026
```

Aturan tampilan:

- `Edit` hanya untuk `player:update`.
- `Archive` hanya untuk `player:archive` dan hanya jika belum diarsipkan.
- Tombol foto hanya untuk `player:update`.
- Player role melihat profil sendiri tanpa tombol edit/archive.
- Jika foto tidak ada, tampil inisial nama pada kotak foto.
- `Archive` membuka konfirmasi inline, bukan dialog modal.

Konfirmasi arsip:

```text
+------------------------------------------------------------------+
| Archive this player?                                             |
| The profile is retained and can still be read. New performance,  |
| medical, and contract records should not reference an archived   |
| player.                                                          |
|                                                                  |
| [ Confirm archive ]  [ Cancel ]                                  |
+------------------------------------------------------------------+
```

### 6.3 Form pemain

Route: `/players/new`, `/players/:id/edit`

```text
< Back to players

Add player
Fields marked required must be completed before saving.

+------------------------------------------------------------------+
| Full name *                                                      |
| [______________________________________________________________] |
|                                                                  |
| Date of birth *                 Nationality *                    |
| [ YYYY-MM-DD ]                  [ ID ]                           |
|                                                                  |
| Position *                      Dominant foot *                  |
| [ Select a position v ]         [ Select a foot v ]              |
|                                                                  |
| Height (cm)                     Weight (kg)                      |
| [ 100–250 ]                     [ 20.0–250.0 ]                   |
|                                                                  |
| Jersey number                   Club status *                    |
| [ 1–99 ]                        [ Active v ]                     |
|                                                                  |
| [ Save player ]  [ Cancel ]                                      |
+------------------------------------------------------------------+
```

- Label field wajib memakai `*`.
- Error validasi tampil di bawah field yang bersangkutan.
- Error umum tampil di atas form dan mempertahankan isi form.
- Tombol submit berubah menjadi `Saving…` dan dinonaktifkan saat request.
- `Cancel` kembali ke `/players` tanpa menyimpan.

## 7. Matches

### 7.1 Daftar pertandingan

Route: `/matches`

```text
Matches                                                           [ Add match ]
Review fixtures, results, and match history.

+----------+----------+----------+----------+----------+----------------+
| Search   | Status   | H/A      | From     | To       | [Apply][Reset] |
+----------+----------+----------+----------+----------+----------------+
12 matches                                                       Newest first
+--------------------------------------------------------------------------------+
| Date       | Opponent     | Competition | Venue   | H/A | Status    | Score     |
|------------+--------------+-------------+---------+-----+-----------+-----------|
| 09 Nov 26  | Northside FC | Example Cup | Park    | H   | Completed | 2–1       |
| 02 Nov 26  | Riverside FC | League      | Away    | A   | Completed | 0–0       |
| 14 Nov 26  | City Athletic| League      | —       | H   | Scheduled | —         |
| ...        |              |             |         |     |           |           |
+--------------------------------------------------------------------------------+
[ Previous ]                        Showing 1–10 of 12                        [ Next ]
```

- Skor hanya tampil untuk pertandingan `completed`; status lain menampilkan
  `—`.
- Tabel dapat di-scroll horizontal pada layar sempit.
- Filter `From`/`To` memakai tanggal pertandingan.

### 7.2 Detail pertandingan

Route: `/matches/:id`

```text
< Back to matches

Northside FC                                      [ Completed ]  [ 2–1 ]
                                                                  [ Edit ]

+----------------+----------------+----------------+----------------+
| Date           | Competition    | Venue          | Home / away    |
| 09 Nov 2026    | Example Cup    | Example Park   | Home           |
+----------------+----------------+----------------+----------------+
| Score          | Created        | Updated        |                |
| 2–1            | 01 Nov 2026    | 09 Nov 2026    |                |
+----------------+----------------+----------------+----------------+
```

- `Edit` hanya untuk `match:update`.
- Untuk pertandingan non-completed, badge skor menampilkan `—`.
- Tidak ada aksi delete; pembatalan dilakukan melalui status `cancelled`.

### 7.3 Form pertandingan

Route: `/matches/new`, `/matches/:id/edit`

```text
< Back to matches

Add match
Use the approved status flow. A completed match requires a final score.

+------------------------------------------------------------------+
| Opponent *                                                       |
| [______________________________________________________________] |
|                                                                  |
| Competition *                  Match date *                      |
| [________________________]     [ YYYY-MM-DD ]                    |
|                                                                  |
| Venue                          Home / away *                     |
| [________________________]     [ Select a side v ]               |
|                                                                  |
| Status *                                                         |
| [ Scheduled v ]                                                  |
|                                                                  |
| -- hanya jika status Completed --                                |
| Goals for *                    Goals against *                    |
| [ 0 ]                          [ 0 ]                              |
|                                                                  |
| [ Save match ]  [ Cancel ]                                       |
+------------------------------------------------------------------+
```

Aturan:

- Field skor muncul hanya ketika status `completed`.
- Status `completed` mewajibkan kedua skor.
- Status non-completed tidak boleh membawa skor.
- Transisi status yang tidak valid ditampilkan sebagai error `conflict` dari
  backend, bukan sebagai dropdown bebas tanpa validasi.
- Tanggal pertandingan `completed` tidak boleh di masa depan.

## 8. Performance

Route: `/performances`

```text
Performance
Match statistics, player summaries, and performance records.

[ Records ]  [ Summary ]  [ Record match ]
```

Tab `Record match` hanya muncul untuk `performance:create`.

### 8.1 Records

```text
+-------------+-------------+----------+----------+---------------------------+
| Player UUID | Match UUID  | From     | To       | Sort: Newest first        |
| [_________] | [_________] | [ date ] | [ date ] | [ -match_date v ] [Apply] |
+-------------+-------------+----------+----------+---------------------------+

+------------------------------------------------------------------+
| Performance Details                                    [ Close ] |
| Record: 0f3c…                                                    |
| Player UUID …   Match UUID …   Match date 2026-11-09              |
| Mins 90 · Goals/Assists 1/2 · Passes 42/50 · Key passes 3        |
| Tackles/Interceptions/Clearances 3/2/1 · Shots 4/2 · Cards 0/0   |
+------------------------------------------------------------------+

24 records                                                       Newest first
+--------------------------------------------------------------------------------+
| Player  | Match date | Mins | G | A | Passes | Defensive | Cards | Actions      |
|---------+------------+------+---+---+--------+-----------+-------+--------------|
| a1b2…   | 2026-11-09 | 90'  | 1 | 2 | 42/50  | 3T/2I/1C  | —     | View         |
| c3d4…   | 2026-11-02 | 76'  | 0 | 1 | 31/38  | 5T/1I/0C  | 1Y    | View         |
+--------------------------------------------------------------------------------+
[ Previous ]                        Showing 1–10 of 24                        [ Next ]
```

- Detail performa terbuka inline di atas tabel, bukan halaman baru.
- Player role melihat record sendiri; backend membatasi hasil ke `player_id`
  dari token, bukan dari input filter.
- Tabel menampilkan ID pendek; detail menampilkan UUID lengkap.

### 8.2 Summary

```text
[ Records ]  [ Summary ]  [ Record match ]

+----------------+----------------+----------------+-----------------------+
| Player *       | From           | To             | [ Calculate Summary ] |
| [ Player UUID] | [ date ]       | [ date ]       |                       |
+----------------+----------------+----------------+-----------------------+

Player Performance Summary
Player: 8f2a…
Period: 2026-08-01 to 2026-11-10

+-----------+-----------+-----------+-----------+-----------+-----------+
| 12        | 1,080     | 7         | 9         | 84%       | 21        |
| Matches   | Minutes   | Goals     | Assists   | Pass acc. | Key passes|
+-----------+-----------+-----------+-----------+-----------+-----------+
| 18        | 14        | 22        | 61%       | 2         | 0         |
| Tackles   | Intercep. | Clearances| Shot acc. | Yellow    | Red       |
+-----------+-----------+-----------+-----------+-----------+-----------+
```

Summary tidak menampilkan detail record individual. Angka persentase adalah
turunan dari data yang dikembalikan API, bukan perhitungan baru di frontend.

### 8.3 Record match

```text
[ Records ]  [ Summary ]  [ Record match ]

Record Match Performance
Associate player statistics with a validated match.

+----------------+----------------+----------------+----------------+
| Player *       | Match *        | Minutes *      | Goals *        |
| [ UUID ]       | [ UUID ]       | [ 0–130 ]      | [ 0 ]          |
+----------------+----------------+----------------+----------------+
| Assists *      | Passes comp. * | Passes att. *  | Key passes *   |
| [ 0 ]          | [ 0 ]          | [ 0 ]          | [ 0 ]          |
+----------------+----------------+----------------+----------------+
| Tackles *      | Interceptions* | Clearances *   | Shots *        |
| [ 0 ]          | [ 0 ]          | [ 0 ]          | [ 0 ]          |
+----------------+----------------+----------------+----------------+
| Shots on tgt * | Yellow cards * | Red cards *    |                |
| [ 0 ]          | [ 0 ]          | [ 0 ]          |                |
+----------------+----------------+----------------+----------------+
| [ Save Performance ]  [ Cancel ]                                 |
+------------------------------------------------------------------+
```

- Player dan match divalidasi backend melalui internal reference API.
- `passes_completed` tidak boleh melebihi `passes_attempted`.
- `shots_on_target` tidak boleh melebihi `shots`.
- `yellow_cards` 0–2; `red_cards` 0–1.
- Jika referensi tidak ditemukan, error tampil di field terkait; jika layanan
  referensi tidak tersedia, tampil error `Service unavailable` dengan retry.

## 9. Medical

Route: `/medical`

```text
Medical
Injury history, recovery progress, and player availability.

[ Injury history ]  [ Record injury ]
```

Tab `Record injury` hanya muncul untuk `medical:write`.

### 9.1 Injury history — full access

Untuk Admin dan Medical:

```text
+-------------+--------------+--------------+--------------+----------+----------+
| Player UUID | Availability | Rehabilitation| Recovery    | From     | To       |
| [_________] | [ All v ]    | [ All v ]     | [ All v ]   | [ date ] | [ date ] |
+-------------+--------------+--------------+--------------+----------+----------+
| Sort: Newest injury v                                          [Apply][Reset]  |
+--------------------------------------------------------------------------------+
| Player  | Injury          | Date       | Availability | Rehab      | Recovery   |
|---------+-----------------+------------+--------------+------------+------------|
| 8f2a…   | Hamstring strain| 2026-11-01 | Unavailable  | In progress| Recovering |
| 1c3d…   | Ankle sprain    | 2026-10-20 | Doubtful     | Completed  | Recovered  |
+--------------------------------------------------------------------------------+
[ Previous ]                        Showing 1–10 of 2                         [ Next ]
```

Detail full:

```text
+------------------------------------------------------------------+
| Medical Record Details                         [ Edit ] [ Close ] |
| Record UUID: 0a1b…                                                |
| Player UUID …                                                     |
| Injury type: Hamstring strain       Injury date: 2026-11-01       |
| Availability: [ Unavailable ]                                     |
| Rehabilitation: [ In progress ]     Recovery: [ Recovering ]      |
|                                                                  |
| Diagnosis (Confidential)                                          |
| Synthetic diagnosis text for layout only.                         |
|                                                                  |
| Medical Notes (Confidential)                                      |
| Synthetic rehabilitation note for layout only.                    |
+------------------------------------------------------------------+
```

### 9.2 Injury history — summary access

Untuk Coach dan Director (`medical:summary`):

```text
+-------------+--------------+----------------+----------+----------+
| Player UUID | Availability | Recovery       | From     | To       |
| [_________] | [ All v ]    | [ All v ]      | [ date ] | [ date ] |
+-------------+--------------+----------------+----------+----------+
| Sort: Newest injury v                                          [Apply]  |
+--------------------------------------------------------------------------------+
| Player  | Availability    | Recovery        | Actions                       |
|---------+-----------------+-----------------+-------------------------------|
| 8f2a…   | Unavailable     | Recovering      | View                          |
| 1c3d…   | Doubtful        | Fully recovered | View                          |
+--------------------------------------------------------------------------------+
```

Detail summary hanya menampilkan:

- `id`
- `player_id`
- `availability_status`
- `recovery_status`
- `updated_at`

Kolom injury type, injury date, rehabilitation, diagnosis, dan medical notes
tidak boleh dirender ke DOM untuk role summary. Jangan hanya menyembunyikannya
dengan CSS.

Player (`medical:own`) memakai tampilan record miliknya sendiri; backend
membatasi `player_id` ke nilai dari token. Role summary tetap tidak menerima
field klinis.

### 9.3 Form cedera

```text
[ Injury history ]  [ Record injury ]

Record New Injury
Update player availability, rehabilitation milestones, and clinical notes.

+----------------+----------------+----------------+----------------+
| Player *       | Injury type *  | Injury date *  | Availability * |
| [ UUID ]       | [__________]   | [ date ]       | [ Unavailable v]|
+----------------+----------------+----------------+----------------+
| Rehabilitation *                | Recovery *                      |
| [ In progress v ]               | [ Recovering v ]                |
+----------------+----------------+----------------+----------------+
| Clinical Diagnosis * (Confidential)                              |
| [______________________________________________________________] |
|                                                                  |
| Medical & Treatment Notes (Confidential)                         |
| [______________________________________________________________] |
|                                                                  |
| [ Record Injury ]  [ Cancel ]                                    |
+------------------------------------------------------------------+
```

- Field klinis hanya untuk `medical:write`.
- Edit record tidak menampilkan field player; player tidak boleh diubah.
- Catatan medis tidak boleh masuk ke log klien, analytics, atau pesan error.

## 10. Contracts

Route: `/contracts`

```text
Contracts
Contract terms, renewals, and expiration history.

[ Contract history ]  [ Record contract ]
```

Tab `Record contract` hanya muncul untuk `contract:write`.

### 10.1 Contract history — full access

Untuk Admin dan Director:

```text
[ Player UUID ] [ Status: All v ] [ From: date ] [ To: date ] [ Newest start v ] [Apply] [Reset]

+--------+-----------------------+---------------+-----------+---------+---------+--------+
| Player | Effective period      | Salary        | Frequency | Status  | Renewal | Action |
+--------+-----------------------+---------------+-----------+---------+---------+--------+
| 8f2a…  | 2026-07-01–2029-06-30 | 150000.00 EUR | annual    | Active  | Club    | View   |
| 1c3d…  | 2025-01-01–2025-12-31 | 12000.00 EUR  | monthly   | Expired | None    | View   |
+--------+-----------------------+---------------+-----------+---------+---------+--------+
[ Previous ]                        Showing 1–10 of 2                         [ Next ]
```

Detail full:

```text
+------------------------------------------------------------------+
| Contract Details                               [ Edit ] [ Close ] |
| Contract UUID: 0a1b…                                              |
| Player UUID …                                                     |
| Duration: 2026-07-01 → 2029-06-30      Status: [ Active ]          |
| Salary: 150000.00 EUR / annual                                    |
| Renewal option: Club option                                       |
| Extension: 12 months (By 2026-12-31)                              |
|                                                                  |
| Renewal Terms & Clauses                                           |
| Synthetic renewal clause text for layout only.                    |
+------------------------------------------------------------------+
```

### 10.2 Contract history — summary access

Untuk Coach (`contract:summary`) dan Player (`contract:own`):

```text
[ Player UUID ] [ Status: All v ] [ From: date ] [ To: date ] [ Newest start v ] [Apply] [Reset]

+--------+-----------------------+----------+------------------------------+
| Player | Effective period      | Status   | Actions                      |
+--------+-----------------------+----------+------------------------------+
| 8f2a…  | 2026-07-01–2029-06-30 | Active   | View                         |
+--------+-----------------------+----------+------------------------------+
```

Untuk Player, backend membatasi hasil ke `player_id` dari token; filter UI bukan
dasar otorisasi. Detail summary hanya memuat `id`, `player_id`,
`contract_status`, `start_date`, dan `end_date`. Salary, currency, period, dan
seluruh data renewal tidak boleh ada di response maupun DOM.

### 10.3 Form kontrak

```text
[ Contract history ]  [ Record contract ]

Record New Contract
Manage compensation terms, contract duration, status, and renewal clauses.

+----------------+----------------+----------------+----------------+
| Player *       | Start date *   | End date *     | Salary amount *|
| [ UUID ]       | [ date ]       | [ date ]       | [ 150000.00 ]  |
+----------------+----------------+----------------+----------------+
| Currency *     | Frequency *    | Status *       | Renewal option*|
| [ EUR ]        | [ Annual v ]   | [ Draft v ]    | [ Club option v|
+----------------+----------------+----------------+----------------+
| Extension months                | Exercise deadline               |
| [ 1–60 ]                        | [ date ]                        |
+----------------+----------------+----------------+----------------+
| Renewal Terms & Conditions                                        |
| [______________________________________________________________] |
|                                                                  |
| [ Record Contract ]  [ Cancel ]                                   |
+------------------------------------------------------------------+
```

- `start_date` harus sebelum `end_date`.
- `renewal_notification_deadline` harus sebelum `end_date`.
- `renewal_extension_months` 1–60.
- Salary dan renewal tidak boleh tampil pada role yang hanya punya summary.
- Hanya satu kontrak `active` per pemain; konflik ditampilkan sebagai error
  `Conflict` yang jelas.

## 11. Halaman 404

Route: `**`

```text
Page not found
Error 404. The page you requested does not exist.
[ Return home ]
```

Halaman ini tetap berada di dalam shell aplikasi dan hanya dapat diakses setelah
autentikasi.

## 12. State bersama

### 12.1 Loading

```text
+--------------------------------------------------------------+
| ████████████                                                 |
| ███████████████████████████████████████████████████████████  |
| ████████████████████████████████                             |
| Loading players…                                             |
+--------------------------------------------------------------+
```

- Gunakan skeleton, bukan spinner penuh layar, untuk konten tabel/panel.
- Skeleton memiliki `role="status"`, `aria-busy="true"`, dan teks tersembunyi
  yang menjelaskan apa yang dimuat.
- Tombol submit menampilkan state `Saving…` dan `disabled` selama request.

### 12.2 Empty

```text
+--------------------------------------------------------------+
| No players found                                             |
| Try a different filter or add the first player profile.      |
| [ Add player ]                                               |
+--------------------------------------------------------------+
```

Empty state harus menjelaskan penyebab dan aksi berikutnya. Jangan menampilkan
tabel kosong tanpa pesan.

### 12.3 Error

```text
+--------------------------------------------------------------+
| Service unavailable                                          |
| The service is temporarily unavailable.                      |
| Request ID: 0f3c-...                       [ Try again ]      |
+--------------------------------------------------------------+
```

- `ErrorState` memetakan kode error ke judul: `validation_error`,
  `not_found`, `conflict`, `dependency_unavailable`, `unauthenticated`,
  `forbidden`, `network_error`, `timeout`.
- Detail field ditampilkan sebagai daftar `field: reason`.
- Jangan menampilkan stack trace, SQL error, atau detail internal.
- `403` tidak boleh mengonfirmasi keberadaan record sensitif.

### 12.4 Validasi form

```text
Full name *
[________________________________________________]
Enter a name of 1–200 characters.
```

- Error client-side muncul setelah field disentuh.
- Error server-side dipetakan ke field yang sesuai.
- Error umum tetap di atas form; isi form tidak hilang.
- Target: fokus berpindah ke field pertama yang error setelah submit gagal.

### 12.5 Permission

- Item navigasi yang tidak diizinkan tidak dirender.
- Tombol aksi yang tidak diizinkan tidak dirender.
- Jika pengguna membuka route langsung, backend mengembalikan `401`/`403`;
  frontend menampilkan `ErrorState` yang sesuai.
- Jangan merender data sensitif lalu menyembunyikannya dengan CSS.

## 13. Perilaku responsif

| Breakpoint | Perilaku |
| --- | --- |
| >= 1024px | Sidebar tetap, workspace dengan topbar dan sheet |
| < 1024px | Sidebar menjadi drawer, mobile bar muncul, topbar hilang, sheet penuh |
| <= 832px | Halaman sign-in menjadi satu kolom |
| <= 768px | Header halaman menumpuk, filter menjadi 2 kolom, detail menjadi 1 kolom, tabel scroll horizontal dengan kolom pertama sticky, pagination menumpuk, tombol header melebar |
| <= 640px | Drawer selebar viewport |

Tabel lebar tidak boleh memaksa seluruh halaman scroll. Hanya `.table-wrap`
yang boleh scroll horizontal. Pada layar kecil, aksi utama tetap terlihat tanpa
harus menggeser tabel.

## 14. Aksesibilitas dan aturan konten

- Setiap input memiliki label yang terlihat; placeholder bukan pengganti label.
- Setiap tombol ikon memiliki `aria-label`.
- Status tidak boleh disampaikan hanya dengan warna; badge selalu memiliki teks.
- Heading mengikuti hierarki: satu `h1` per halaman, `h2` untuk panel.
- Fokus keyboard terlihat dan urutannya logis.
- `Skip to main content` tersedia di shell.
- Tabel memiliki caption/`aria-label`, header `scope="col"`, dan aksi yang dapat
  dioperasikan dengan keyboard.
- Konfirmasi arsip memakai `role="alert"` dan menyediakan `Cancel`.
- Data medis dan kontrak yang tidak diizinkan tidak boleh masuk ke DOM, local
  storage, log klien, atau analytics.
- Gunakan data sintetis di semua contoh dan screenshot.

## 15. Yang belum memiliki layar

Route berikut belum ada di aplikasi Angular dan tidak boleh dianggap sudah
dirancang:

- audit log dan SOC;
- tactical board, lineup, dan match events;
- scouting dan recruitment pipeline;
- calendar, training, travel, dan club events;
- documents dan generated reports;
- notifikasi dan alerting;
- pengaturan profil akun di luar Clerk;
- halaman daftar pemain khusus Player role (saat ini Player diarahkan ke
  profil sendiri).

Menambahkan layar baru memerlukan requirement, route, permission, state, dan
pembaruan dokumen ini.

## 16. Perubahan wireframe

1. Wireframe mengikuti route dan template Angular yang berlaku.
2. Jika route, label, permission visibility, atau state berubah, perbarui
   dokumen ini dalam perubahan yang sama.
3. Jangan menambahkan field atau aksi yang tidak ada di PRD/ADR ke wireframe
   seolah-olah sudah disetujui.
4. Wireframe low-fidelity tidak menggantikan desain visual final; token dan
   komponen tetap mengikuti `frontend/src/styles.css` dan shared UI.
