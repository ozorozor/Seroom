-- Seroom schema. This file is applied manually; the service does not migrate it.
-- Safe to run repeatedly on a database created from this schema.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

DO $$ BEGIN
    CREATE TYPE status_ruang_enum AS ENUM ('Aktif', 'Tidak Aktif', 'Maintenance');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE status_jadwal_enum AS ENUM ('Disetujui', 'Dibatalkan', 'Selesai');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE jenis_peminjam_enum AS ENUM ('Dosen', 'Mahasiswa', 'Unit Kerja', 'Eksternal');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

DO $$ BEGIN
    CREATE TYPE role_user_enum AS ENUM ('Admin', 'Dosen', 'Mahasiswa', 'Staff');
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;

CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at := CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS users (
    id_user       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      VARCHAR(50) NOT NULL UNIQUE,
    password      VARCHAR(255) NOT NULL,
    nama_lengkap  VARCHAR(150) NOT NULL,
    email         VARCHAR(150),
    no_hp         VARCHAR(20),
    role          role_user_enum NOT NULL,
    status_data   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS master_program_studi (
    id_prodi           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kode_prodi         VARCHAR(20) NOT NULL UNIQUE,
    nama_program_studi VARCHAR(150) NOT NULL,
    status_data        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jenis_kegiatan (
    id_jenis_kegiatan   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama_jenis_kegiatan VARCHAR(100) NOT NULL,
    deskripsi           TEXT,
    status_data         BOOLEAN NOT NULL DEFAULT TRUE,
    created_by          UUID REFERENCES users(id_user),
    created_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS ruang (
    id_ruang     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama_ruang   VARCHAR(100) NOT NULL,
    kode_ruang   VARCHAR(50) NOT NULL UNIQUE,
    gedung       VARCHAR(100),
    lantai       INT,
    kapasitas    INT,
    fasilitas    JSONB,
    deskripsi    TEXT,
    status_ruang status_ruang_enum NOT NULL DEFAULT 'Aktif',
    status_data  BOOLEAN NOT NULL DEFAULT TRUE,
    id_prodi     UUID REFERENCES master_program_studi(id_prodi),
    created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jadwal_kegiatan (
    id_jadwal_kegiatan UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    id_ruang           UUID NOT NULL REFERENCES ruang(id_ruang),
    id_jenis_kegiatan  UUID NOT NULL REFERENCES jenis_kegiatan(id_jenis_kegiatan),
    nama_kegiatan      VARCHAR(150) NOT NULL,
    jumlah_peserta     INT,
    deskripsi          TEXT,
    peminjam           VARCHAR(100) NOT NULL,
    no_hp_peminjam     VARCHAR(20),
    jenis_peminjam     jenis_peminjam_enum NOT NULL,
    id_user_peminjam   UUID REFERENCES users(id_user),
    id_prodi           UUID REFERENCES master_program_studi(id_prodi),
    waktu_mulai        TIMESTAMP NOT NULL,
    waktu_selesai      TIMESTAMP NOT NULL,
    status_jadwal      status_jadwal_enum NOT NULL DEFAULT 'Disetujui',
    alasan_pembatalan  TEXT,
    dibatalkan_oleh    UUID REFERENCES users(id_user),
    status_data        BOOLEAN NOT NULL DEFAULT TRUE,
    created_by         UUID REFERENCES users(id_user),
    created_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_waktu CHECK (waktu_selesai > waktu_mulai)
);

CREATE INDEX IF NOT EXISTS idx_jadwal_ruang_waktu
    ON jadwal_kegiatan (id_ruang, waktu_mulai, waktu_selesai);

CREATE OR REPLACE FUNCTION fn_cegah_bentrok_jadwal()
RETURNS TRIGGER AS $$
DECLARE
    v_bentrok INT;
BEGIN
    SELECT COUNT(*) INTO v_bentrok
    FROM jadwal_kegiatan
    WHERE id_ruang = NEW.id_ruang
      AND id_jadwal_kegiatan != COALESCE(OLD.id_jadwal_kegiatan, gen_random_uuid())
      AND status_jadwal = 'Disetujui'
      AND status_data = TRUE
      AND NEW.waktu_mulai < waktu_selesai
      AND NEW.waktu_selesai > waktu_mulai;

    IF v_bentrok > 0 THEN
        RAISE EXCEPTION 'Ruangan sudah terjadwal pada rentang waktu tersebut';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

DROP TRIGGER IF EXISTS trg_prodi_updated_at ON master_program_studi;
CREATE TRIGGER trg_prodi_updated_at
BEFORE UPDATE ON master_program_studi FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

DROP TRIGGER IF EXISTS trg_jenis_kegiatan_updated_at ON jenis_kegiatan;
CREATE TRIGGER trg_jenis_kegiatan_updated_at
BEFORE UPDATE ON jenis_kegiatan FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

DROP TRIGGER IF EXISTS trg_ruang_updated_at ON ruang;
CREATE TRIGGER trg_ruang_updated_at
BEFORE UPDATE ON ruang FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

DROP TRIGGER IF EXISTS trg_jadwal_kegiatan_updated_at ON jadwal_kegiatan;
CREATE TRIGGER trg_jadwal_kegiatan_updated_at
BEFORE UPDATE ON jadwal_kegiatan FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

DROP TRIGGER IF EXISTS trg_cegah_bentrok_jadwal ON jadwal_kegiatan;
CREATE TRIGGER trg_cegah_bentrok_jadwal
BEFORE INSERT OR UPDATE ON jadwal_kegiatan
FOR EACH ROW EXECUTE FUNCTION fn_cegah_bentrok_jadwal();

CREATE OR REPLACE VIEW v_ruangan_terpakai_hari_ini AS
SELECT
    r.id_ruang,
    r.nama_ruang,
    r.gedung,
    r.lantai,
    jk.id_jadwal_kegiatan,
    jk.nama_kegiatan,
    jen.nama_jenis_kegiatan,
    jk.peminjam,
    jk.waktu_mulai,
    jk.waktu_selesai,
    jk.status_jadwal
FROM ruang r
JOIN jadwal_kegiatan jk ON jk.id_ruang = r.id_ruang
JOIN jenis_kegiatan jen ON jen.id_jenis_kegiatan = jk.id_jenis_kegiatan
WHERE jk.waktu_mulai < CURRENT_DATE + INTERVAL '1 day'
  AND jk.waktu_selesai > CURRENT_DATE
  AND jk.status_jadwal = 'Disetujui'
  AND jk.status_data = TRUE
ORDER BY r.nama_ruang, jk.waktu_mulai;
