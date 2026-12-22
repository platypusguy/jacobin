module jacobin

// go 1.18
// go 1.19   // as of 2022-08 (v. 0.2.1)
// go 1.20   // as of 2023-03-25
// go 1.21   // as of 2023-08-11 (v. 0.4.0)   per JACOBIN-330
// go 1.21.4 // as of 2023-11-08
// go 1.24.0 // as of 2025-02-27 (v. 0.7.0)   per JACOBIN-636
// go 1.25   // as of 2026-02-05 (v. 0.8.113) per JACOBIN-867
// go 1.26.1 // as of 2026-03-10 (v. 0.9.0)   per JACOBIN-863
go 1.27.1 // as of 2026-09-30 (v. 0.9.1)   per JACOBIN-979

require (
	github.com/cespare/xxhash/v2 v2.3.0
	github.com/cloudflare/circl v1.6.3
	github.com/unix-world/smartgo v0.0.0-20260117025406-ff3ea76b574d
	golang.org/x/crypto v0.47.0
	golang.org/x/term v0.39.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0 // indirect
	software.sslmate.com/src/go-pkcs12 v0.8.0 // indirect
)

tool golang.org/x/tools/cmd/deadcode
