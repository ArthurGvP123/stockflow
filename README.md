# StockFlow

Aplikasi mini ERP (*Inventory & Sales*) untuk pencatatan stok gudang barang, penyesuaian stok, dan pencatatan *sales orders*.

## Struktur Repositori

- `backend/` - Layanan API Go (`cmd/`, `internal/`)
- `frontend/` - Antarmuka pengguna React + TypeScript (Vite)
- `docker-compose.yml` - Konfigurasi layanan Docker (PostgreSQL dengan migrasi dan *seed data*, akan ditambahkan pada tahap setup backend)
- `README.md` - Dokumentasi proyek
