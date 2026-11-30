package logging

import "go.uber.org/zap"

// New membuat logger Zap production untuk environment production dan logger development
// untuk environment lainnya.
//
// Parameters:
//   - appEnv: nama environment aplikasi yang menentukan konfigurasi logger.
//
// Returns:
//   - *zap.Logger: logger yang sesuai dengan environment aplikasi.
//   - error: kesalahan ketika konfigurasi logger gagal dibuat.
func New(appEnv string) (*zap.Logger, error) {
	if appEnv == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}
