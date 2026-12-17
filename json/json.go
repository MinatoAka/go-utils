package json

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Read membaca file JSON dan mem-parsing-nya langsung dari stream (hemat RAM).
func Read[T any](path string) (T, error) {
	var result T
	file, err := os.Open(path)
	if err != nil {
		return result, err
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&result)
	return result, err
}

// writeAtomic menulis JSON ke file secara atomik: encode langsung ke file
// temp di direktori yang sama (tanpa menahan seluruh []byte di RAM), lalu
// rename. Sengaja tanpa fsync demi kecepatan maksimal (trade-off: daya
// hilang mendadak bisa meninggalkan file temp, tapi file tujuan tidak
// pernah korup).
func writeAtomic(path string, encode func(enc *json.Encoder) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".json-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}

	if err := encode(json.NewEncoder(tmp)); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Write menulis struct ke file JSON satu baris (tanpa pretty-print) secepat mungkin.
func Write[T any](path string, v T) error {
	return writeAtomic(path, func(enc *json.Encoder) error {
		return enc.Encode(v)
	})
}

// WritePretty menulis struct ke file JSON dengan format rapi (indented).
// Gunakan ini hanya untuk file yang butuh dibaca manusia (misal config atau debug).
func WritePretty[T any](path string, v T) error {
	return writeAtomic(path, func(enc *json.Encoder) error {
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	})
}

// LoadOrCreate membaca file, atau membuat file baru dengan nilai default jika belum ada.
// Sangat berguna untuk inisialisasi.
func LoadOrCreate[T any](path string, defaultVal T) (T, error) {
	result, err := Read[T](path)
	if err == nil {
		return result, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return result, err
	}
	// File belum ada, tulis nilai default.
	if err := Write(path, defaultVal); err != nil {
		return defaultVal, err
	}
	return defaultVal, nil
}

// Update adalah fungsi "Read-Modify-Write" untuk mengubah sebagian data dengan aman.
func Update[T any](path string, updateFn func(*T)) error {
	// 1. Baca data saat ini
	data, err := Read[T](path)
	if err != nil {
		return err
	}

	// 2. Modifikasi data via callback
	updateFn(&data)

	// 3. Simpan kembali (Atomic)
	return Write(path, data)
}

// MarshalPretty mengubah struct menjadi string JSON yang rapi (indented).
// Berguna untuk keperluan print ke terminal atau log.
func MarshalPretty[T any](v T) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
