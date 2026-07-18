# Analisis Sistem SPSE ICB (D:\SPSEICB)

## Ringkasan

**SPSE ICB** adalah **Sistem Pengadaan Secara Elektronik (SPSE)** versi **3.6-SP1** yang dikhususkan untuk mendukung proses pengadaan dengan metode **International Competitive Bidding (ICB)**. Sistem ini dikembangkan oleh **LKPP (Lembaga Kebijakan Pengadaan Barang/Jasa Pemerintah)** dan digunakan oleh **LPSE (Layanan Pengadaan Secara Elektronik)** di seluruh Indonesia untuk mengelola proses lelang/tender pemerintah.

Berdasarkan konfigurasi, sistem ini dioperasikan untuk **Kementerian PUPR (Ministry of Public Works and Housing)** dengan dukungan pendanaan internasional (ADB - Asian Development Bank).

---

## Tech Stack

| Komponen | Teknologi | Versi |
|---|---|---|
| **Bahasa** | Java | 8 (minimum update 40) |
| **Web Framework** | Apache Tapestry | 5.3.8 |
| **IoC / DI** | Spring Framework | 4.2.0.RELEASE |
| **Database** | PostgreSQL | 9.4 (JDBC driver) |
| **Connection Pool** | HikariCP | 4.0.3 |
| **Embedded Server** | Jetty (dev) / Tomcat (prod) | Jetty 9.3.30 |
| **Build Tool** | Maven + Ant | - |
| **Frontend** | jQuery + Bootstrap | jQuery 1.11.3, Bootstrap 3.x |
| **Template Engine** | Tapestry TML + Velocity | 1.7 |
| **PDF Generation** | iTextPDF + Flying Saucer | 5.4.4 / 9.0.3 |
| **Caching** | EhCache | 2.2.0 |
| **Scheduler** | Quartz | 1.5.2 |
| **Security / Crypto** | Bouncy Castle + Blowfish | 1.46 |
| **Web Service** | XFire + Jersey (REST) | 1.2.6 / 1.9.1 |
| **Email** | JavaMail | 1.4.7 |
| **ORM / Query** | Spring JDBC + Sql2o + SimpleFlatMapper | - |

---

## Arsitektur Aplikasi

```mermaid
graph TB
    subgraph "Frontend (Browser)"
        UI["Tapestry TML Templates<br/>+ jQuery + Bootstrap CSS"]
    end

    subgraph "Web Layer"
        Pages["Tapestry Pages<br/>(pages/)"]
        Components["Tapestry Components<br/>(components/)"]
        WS["Web Services<br/>(webservice/)"]
    end

    subgraph "Business Logic"
        Engine["Engine<br/>(Metode, Tahap, Evaluasi)"]
        Service["Service / Facade<br/>(EpnsSecureFacade, LelangFacade, dll)"]
        Beans["Beans / POJO"]
    end

    subgraph "Data Layer"
        DAO["DAO Classes<br/>(BaseDaoImpl, Spring JDBC)"]
        DB[("PostgreSQL<br/>epns-esp-adb")]
    end

    subgraph "Infrastructure"
        Security["Security<br/>(Blowfish, RSA, Bouncy Castle)"]
        Email["Email Service"]
        Cache["EhCache"]
        DCE["DCE Integration<br/>(Data Collection Engine)"]
    end

    UI --> Pages
    Pages --> Components
    Pages --> Service
    WS --> Service
    Service --> Engine
    Service --> DAO
    Engine --> DAO
    DAO --> DB
    Service --> Security
    Service --> Email
    Service --> Cache
    Service --> DCE
```

---

## Struktur Package Java

```
com.iaodt.epns/
├── EmbeddedServer.java          # Main class untuk menjalankan embedded Jetty
├── ApplicationConfig.java       # Konfigurasi Spring
├── ApplicationWebconfig.java    # Konfigurasi Web
├── UpdateManager.java           # Manajemen update database
├── UserContext.java             # Context user yang sedang login
│
├── beans/                       # POJO / Data Transfer Objects
├── model/                       # Select Models (dropdown UI)
│   ├── KategoriModel            # Kategori pengadaan
│   ├── KualifikasiModel         # Kualifikasi vendor
│   ├── SumberDanaModel          # Sumber dana (APBN, APBD, Loan)
│   └── ...
│
├── engine/                      # Business Rules Engine
│   ├── Metode.java              # Metode pengadaan
│   ├── MetodeLelang.java        # Metode lelang (ICB, NCB, dll)
│   ├── MetodeEvaluasi.java      # Metode evaluasi penawaran
│   ├── MetodeKualifikasi.java   # Pre/Post Qualification
│   ├── MetodePemilihan.java     # Metode pemilihan penyedia
│   ├── Tahap.java               # Tahapan lelang (20KB - sangat kompleks)
│   ├── Kategori.java            # Kategori: Works, Goods, Consulting
│   ├── JenisKontrak.java        # Jenis kontrak
│   ├── StatusLelang.java        # Status proses lelang
│   └── ...
│
├── dao/                         # Data Access Layer
│   ├── BaseDaoImpl.java         # Base DAO dengan Spring JDBC
│   ├── lelang/                  # DAO untuk proses lelang
│   │   ├── JadwalDao.java       # Manajemen jadwal (59KB - terbesar)
│   │   ├── Lelang_seleksiDao    # Data paket lelang/seleksi
│   │   ├── EvaluasiDao          # Evaluasi penawaran
│   │   ├── PesertaDao           # Peserta lelang
│   │   ├── Nilai_evaluasiDao    # Nilai hasil evaluasi
│   │   ├── SanggahanDao         # Proses sanggahan
│   │   └── ...
│   ├── agency/                  # DAO untuk instansi
│   ├── rekanan/                 # DAO untuk vendor/penyedia
│   ├── secman/                  # Security management
│   ├── panel/                   # Panel evaluasi
│   └── auditor/                 # Audit trail
│
├── service/                     # Business Service Layer
│   ├── EpnsSecureFacade.java    # Facade utama (75KB - core logic)
│   ├── LelangFacade.java        # Facade proses lelang
│   ├── LogFacade.java           # Audit & logging
│   ├── CertificateFacade.java   # Sertifikat digital
│   ├── ResetDatabaseFacade.java # Reset DB untuk training
│   └── TtpEprocClient.java     # Integrasi dengan TTP (Trusted Third Party)
│
├── web/                         # Presentation Layer (Tapestry)
│   ├── pages/                   # Halaman-halaman web
│   │   ├── Index.java/tml       # Halaman utama
│   │   ├── Login.java/tml       # Login
│   │   ├── Lelang.java/tml      # Informasi lelang
│   │   ├── agency/              # Halaman admin instansi
│   │   ├── panitia/             # Halaman panitia pengadaan
│   │   ├── ppk/                 # Halaman PPK (Pejabat Pembuat Komitmen)
│   │   ├── ppe/                 # Halaman Admin PPE
│   │   ├── rekanan/             # Halaman vendor/penyedia
│   │   ├── verifikator/         # Halaman verifikator
│   │   ├── auditor/             # Halaman auditor
│   │   ├── trainer/             # Halaman mode pelatihan
│   │   ├── panel/               # Halaman panel evaluasi
│   │   ├── sanggahan/           # Halaman proses sanggahan
│   │   ├── penjelasan/          # Halaman aanwijzing
│   │   └── helpdesk/            # Halaman helpdesk
│   ├── components/              # Komponen UI reusable
│   ├── services/                # Tapestry IoC services
│   └── webservice/              # REST/SOAP web services
│
├── security/                    # Modul keamanan
├── dce/ & dce2/                 # Data Collection Engine (integrasi LKPP)
├── jasper/                      # Report generation
├── resource/                    # Resources
└── util/                        # Utility classes
```

---

## Modul Fungsional / Peran Pengguna

Sistem ini mendukung **14 peran pengguna** yang masing-masing memiliki halaman dan fungsionalitas tersendiri:

### 1. **Public** (Tanpa Login)
- Lihat daftar lelang (nasional/umum)
- FAQ, Berita, Regulasi, Tentang Kami
- Standar dokumen, Pakta Integritas

### 2. **Rekanan / Vendor** (`rekanan/`)
- Registrasi dan verifikasi akun
- Input data kualifikasi (identitas, pengurus, pemilik, neraca, peralatan, pengalaman, staf ahli)
- Upload dokumen penawaran (format `.rhs` terenkripsi)
- Kirim dokumen kualifikasi
- Ikut aanwijzing (penjelasan dokumen lelang)
- Kirim sanggahan
- Mendukung **Joint Venture**
- Mendukung **vendor asing** (`vendorAsing.enabled=true`)

### 3. **Panitia Pengadaan** (`panitia/`)
- Buat & kelola paket lelang
- Atur jadwal lengkap (dari pengumuman s.d. kontrak)
- Upload dokumen lelang
- Buka dokumen penawaran
- Evaluasi: Administrasi → Teknis → Harga → Kualifikasi
- Penetapan pemenang & pengumuman
- Kirim adendum
- Balas aanwijzing & sanggahan

### 4. **PPK - Pejabat Pembuat Komitmen** (`ppk/`)
- Persetujuan paket lelang
- Buat SPPBJ (Surat Penunjukan Penyedia Barang/Jasa)
- Input data kontrak

### 5. **Admin Agency / Instansi** (`agency/`)
- Kelola data pegawai & satuan kerja
- Atur kepanitiaan
- Konfigurasi instansi

### 6. **Admin PPE** (`ppe/`)
- Administrasi sistem LPSE
- Kelola konfigurasi global
- Ubah jadwal tanpa batasan

### 7. **Verifikator** (`verifikator/`)
- Verifikasi pendaftaran vendor
- Approve/reject rekanan
- Suspend akun vendor

### 8. **Auditor** (`auditor/`)
- Lihat seluruh data lelang (read-only)
- Log akses peserta lelang
- Surat tugas audit
- Summary report

### 9. **Panel** (`panel/`)
- Evaluasi oleh panel (jika `panel.enabled=true`)

### 10. **Trainer** (`trainer/`)
- Simulasi proses lelang lengkap untuk pelatihan
- Kirim dokumen kualifikasi & penawaran otomatis

### 11. **Helpdesk** (`helpdesk/`)
- Manajemen tiket (Trouble Ticketing Management)

---

## Fitur ICB (International Competitive Bidding)

Berdasarkan skrip database dan konfigurasi (`standar.icb.enabled=true`), sistem ini mendukung metode pengadaan internasional:

| Metode | Keterangan |
|---|---|
| **ICB** | International Competitive Bidding |
| **NCB** | National Competitive Bidding |
| **QCBS** | Quality and Cost-Based Selection |
| **QBS** | Quality-Based Selection |
| **CQS** | Consultants' Qualifications Selection |
| **LCS/FBS** | Least Cost / Fixed Budget Selection |
| **SSS/SEB** | Single Source / Direct Selection |
| **Shopping** | Pengadaan langsung |

### Tahapan ICB yang didukung:
- Pre-Qualification & Post-Qualification
- Pre-Proposal/Pre-Bid Conference
- Bid Submission
- Bid Opening (Technical & Financial)
- Technical Evaluation
- Financial Evaluation  
- Combined Evaluation
- **Standstill Period** (periode tunggu sebelum penunjukan pemenang)
- **Notification of Intention to Award**
- **Notification of Award**
- Contract Signing

---

## Database

- **Engine**: PostgreSQL (koneksi ke `10.1.30.151:5432/epns-esp-adb`)
- **60+ skrip migrasi SQL** di folder [db/](file:///D:/SPSEICB/db) — menunjukkan evolusi skema yang ekstensif
- **Backup tersedia**: `esp_clean.backup` dan `spse3_esp_150516.backup`
- Tabel utama meliputi: `lelang_seleksi`, `jadwal`, `peserta`, `evaluasi`, `nilai_evaluasi`, `sanggahan`, `berita_acara`, `blob_table`, `panel`, `joint_venture`, dll.

---

## Keamanan

| Fitur | Detail |
|---|---|
| **Enkripsi dokumen** | Blowfish + RSA (enkripsi file `.rhs`) |
| **Sertifikat digital** | Java KeyStore (JKS), Bouncy Castle |
| **CAPTCHA** | Kaptcha di halaman FAQ |
| **CSRF Protection** | `tapestry-csrf-protection` |
| **Integrity Check** | Pengecekan integritas file (`digest.json`) |
| **NTP Time Check** | Validasi waktu server dari NTP |
| **DCE Security** | Enkripsi web service data dengan `dce-security-2.1.jar` |
| **JCE Policy** | Unlimited strength (`jce_policy-8.zip`) |
| **SSL/TLS** | TrustStore untuk KMS dan TTP |

---

## Web Services

Sistem menyediakan API untuk integrasi:
- **DCE (Data Collection Engine)**: Penarikan data untuk reporting/data warehouse LKPP
  - `appwsdce/csv2.1/structure/{table}` — Struktur tabel
  - `appwsdce/csv2.1/data/{query}` — Query data (encrypted + gzipped CSV)
- **REST API**: Jersey-based endpoints
- **SOAP**: XFire-based web services
- **Integrasi TTP** (Trusted Third Party / e-Proc)

---

## Cara Menjalankan

```bash
# Linux/Unix
./spse3           # start
./stop.sh         # stop

# Windows  
spse3.bat         # start
stop.bat          # stop
```

- Sudah include **embedded Tomcat/Jetty** — tidak perlu konfigurasi app server terpisah
- Main class: `com.iaodt.epns.EmbeddedServer`
- Minimum requirement: **Java 8 update 40**

---

## Diagram Alur Proses Lelang

```mermaid
flowchart TD
    A["PPK Buat Paket"] --> B["Panitia Isi Detail & Jadwal"]
    B --> C["Pengumuman Lelang"]
    C --> D["Pendaftaran Peserta"]
    D --> E["Pre-Bid Conference / Aanwijzing"]
    E --> F["Upload Dokumen Penawaran"]
    F --> G["Pembukaan Penawaran"]
    G --> H["Evaluasi Administrasi"]
    H --> I["Evaluasi Teknis"]
    I --> J["Evaluasi Harga"]
    J --> K{"ICB?"}
    K -->|Ya| L["Standstill Period"]
    K -->|Tidak| M["Penetapan Pemenang"]
    L --> N["Notification of Intent to Award"]
    N --> O["Sanggahan / Debriefing"]
    O --> P["Notification of Award"]
    P --> Q["SPPBJ oleh PPK"]
    M --> Q
    Q --> R["Kontrak"]

    style K fill:#f9a825,stroke:#f57f17
    style L fill:#42a5f5,stroke:#1565c0,color:#fff
    style N fill:#42a5f5,stroke:#1565c0,color:#fff
    style P fill:#42a5f5,stroke:#1565c0,color:#fff
```

---

## Kesimpulan

SPSE ICB adalah sistem e-procurement pemerintah Indonesia yang **sangat komprehensif** dengan:
- **~14 peran pengguna** dengan hak akses berbeda
- Dukungan metode pengadaan **nasional dan internasional** (ICB/ADB)
- **Keamanan berlapis** (enkripsi, sertifikat digital, integrity check)
- **Sejarah pengembangan panjang** (sejak 2008, 450+ release notes)
- Arsitektur **monolith Java** dengan embedded server
- Database PostgreSQL dengan **60+ skrip migrasi**
