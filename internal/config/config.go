package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string
	Port   string
}

// Load membaca konfigurasi dari environment dan memuat file .env apabila tersedia.
// Nilai APP_ENV dan PORT kemudian diproses serta divalidasi oleh LoadFrom.
//
// Parameters:
//   - Tidak ada.
//
// Returns:
//   - Config: konfigurasi aplikasi yang telah diproses.
//   - error: kesalahan pemuatan .env atau validasi konfigurasi.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	return LoadFrom(os.Getenv)
}

// LoadFrom membaca APP_ENV dan PORT melalui fungsi getenv, menggunakan nilai default
// untuk konfigurasi yang kosong, dan menolak PORT di luar rentang 1 sampai 65535.
//
// Parameters:
//   - getenv: fungsi untuk mengambil nilai environment berdasarkan nama variabel.
//
// Returns:
//   - Config: konfigurasi aplikasi dengan APP_ENV dan PORT yang telah diproses.
//   - error: kesalahan apabila PORT bukan bilangan bulat dalam rentang yang diizinkan.
func LoadFrom(getenv func(string) string) (Config, error) {
	appEnv := getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
	}

	return Config{AppEnv: appEnv, Port: port}, nil
}
