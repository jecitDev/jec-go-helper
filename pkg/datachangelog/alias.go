package datachangelog

import "strings"

// findEntityConfig mengembalikan konfigurasi entity pertama yang domain-nya cocok.
func findEntityConfig(cfg *Config, domain string) *EntityConfig {
	if cfg == nil {
		return nil
	}
	for i := range cfg.Entities {
		if cfg.Entities[i].Domain == domain {
			return &cfg.Entities[i]
		}
	}
	return nil
}

// resolveOperation menentukan operasi untuk sebuah method gRPC dan apakah method itu
// boleh dicatat menurut config entity.
//
// Urutan:
//  1. Alias eksplisit di config, format "OPERASI:NamaMethod" (contoh "CREATE:CreatePolyclinic").
//     Method yang namanya cocok persis (tidak peka huruf besar/kecil) memakai operasi dari alias.
//  2. Entri biasa tanpa ":" (contoh "UPDATE") dicocokkan dengan operasi yang ditebak
//     dari nama method lewat inferOperation (perilaku lama, tetap berlaku).
//
// Method yang tidak cocok dengan keduanya dikembalikan allowed=false.
func resolveOperation(entityCfg *EntityConfig, methodName string) (operation string, allowed bool) {
	inferred := inferOperation(methodName)
	if entityCfg == nil {
		return inferred, false
	}

	for _, entry := range entityCfg.Operations {
		op, method, hasAlias := strings.Cut(entry, ":")
		if hasAlias && strings.EqualFold(strings.TrimSpace(method), methodName) {
			return strings.ToUpper(strings.TrimSpace(op)), true
		}
	}

	for _, entry := range entityCfg.Operations {
		if !strings.Contains(entry, ":") && strings.EqualFold(strings.TrimSpace(entry), inferred) {
			return inferred, true
		}
	}

	return inferred, false
}

// resolveConfigDomain menentukan "domain" mana yang dipakai untuk mencari config entity.
//
// Secara bawaan domain dipakai apa adanya. Bila ada blok config OPSIONAL dengan domain
// "<domain>.<service>", blok itu dipakai untuk service tersebut. Nama service ditulis huruf
// kecil, dan akhiran "service" boleh dihilangkan. Contoh, untuk service
// StandardReferenceItemService di domain "standardreference", kedua penulisan ini diterima:
//
//	domain: "standardreference.standardreferenceitem"
//	domain: "standardreference.standardreferenceitemservice"
//
// Dengan begitu dua service di satu domain bisa punya primary key dan operasi berbeda, tanpa
// mengubah config domain yang sudah ada. Nama domain tidak pernah memuat titik, jadi blok
// "<domain>.<service>" tidak mungkin bertabrakan dengan blok biasa. Tanpa blok seperti itu,
// hasilnya selalu sama dengan domain.
func resolveConfigDomain(cfg *Config, domain, service string) string {
	if service == "" || service == domain {
		return domain
	}

	candidates := []string{service}
	if trimmed := strings.TrimSuffix(service, "service"); trimmed != "" && trimmed != service {
		candidates = append(candidates, trimmed)
	}

	for _, c := range candidates {
		qualified := domain + "." + c
		if findEntityConfig(cfg, qualified) != nil {
			return qualified
		}
	}
	return domain
}
