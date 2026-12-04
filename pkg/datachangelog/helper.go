package datachangelog

import (
	"fmt"
	"strings"
)

func normalizePatchChangeData(reqData map[string]interface{}) map[string]interface{} {
	if reqData == nil {
		return nil
	}

	out := make(map[string]interface{})

	// Copy non-"data" fields first
	for k, v := range reqData {
		if k != "data" {
			out[k] = v
		}
	}

	rawData, ok := reqData["data"]
	if !ok {
		return out
	}

	items, ok := rawData.([]interface{})
	if !ok {
		return out
	}

	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		field, fOk := m["field"].(string)
		value, vOk := m["value"]
		if fOk && vOk {
			out[field] = value
		}
	}

	return out
}

func capitalizeFirstLetter(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// maxKeySearchDepth membatasi kedalaman pencarian key di dalam objek bersarang.
const maxKeySearchDepth = 4

// lookupKeyValue mencari nilai untuk satu spesifikasi key di dataMap.
//
// Format spesifikasi (config primary_key.composite_keys / single_key):
//
//	"group_id"                       nama key biasa (lihat aturan pencarian di bawah)
//	"accessgroup.group_id"           path eksplisit ke objek bersarang (dipisah titik)
//	"accessgroup.group_id|group_id"  beberapa alternatif dipisah "|", dicoba berurutan
//
// Aturan untuk nama key biasa (tanpa titik):
//  1. Key di level atas dipakai lebih dulu. Ini perilaku lama, jadi config yang sudah ada
//     menghasilkan primary key yang sama persis seperti sebelumnya.
//  2. Bila tidak ada di level atas, key dicari di dalam objek bersarang, level demi level
//     (paling dangkal dulu) sampai maxKeySearchDepth.
//  3. Pada satu level, bila ditemukan lebih dari satu nilai BERBEDA (ambigu), key dianggap
//     tidak ditemukan. Untuk kasus itu, tulis path eksplisit ("objek.key") di config.
//
// Array tidak ditelusuri.
func lookupKeyValue(data map[string]interface{}, spec string) (string, bool) {
	for _, alt := range strings.Split(spec, "|") {
		alt = strings.TrimSpace(alt)
		if alt == "" {
			continue
		}

		var (
			value string
			ok    bool
		)
		if strings.Contains(alt, ".") {
			value, ok = lookupPath(data, strings.Split(alt, "."))
		} else {
			value, ok = findKeyAnywhere(data, alt)
		}
		if ok {
			return value, true
		}
	}
	return "", false
}

// lookupPath menelusuri path eksplisit, mis. ["accessgroup", "group_id"].
func lookupPath(data map[string]interface{}, path []string) (string, bool) {
	var current interface{} = data
	for _, segment := range path {
		m, ok := current.(map[string]interface{})
		if !ok {
			return "", false
		}
		current, ok = m[segment]
		if !ok || current == nil {
			return "", false
		}
	}
	return formatKeyValue(current)
}

// findKeyAnywhere mencari key dengan nama tertentu: level atas dulu, lalu objek bersarang
// level demi level. Bila satu level memuat lebih dari satu nilai berbeda, hasilnya tidak
// ditemukan (ambigu) supaya tidak salah memilih.
func findKeyAnywhere(data map[string]interface{}, name string) (string, bool) {
	level := []map[string]interface{}{data}

	for depth := 0; depth <= maxKeySearchDepth && len(level) > 0; depth++ {
		found := make(map[string]struct{})
		var next []map[string]interface{}

		for _, m := range level {
			if raw, ok := m[name]; ok && raw != nil {
				if s, ok := formatKeyValue(raw); ok {
					found[s] = struct{}{}
				}
			}
			for _, v := range m {
				if child, ok := v.(map[string]interface{}); ok {
					next = append(next, child)
				}
			}
		}

		switch len(found) {
		case 0:
			level = next // belum ada, lanjut ke level berikutnya
		case 1:
			for s := range found {
				return s, true
			}
		default:
			return "", false // ambigu
		}
	}

	return "", false
}

// formatKeyValue mengubah nilai hasil JSON menjadi string untuk primary key.
// Format nilai sengaja sama dengan perilaku lama (fmt "%v"), supaya primary_key_str
// untuk service yang sudah memakai audit log tidak berubah. Objek dan array tidak
// dianggap sebagai nilai key.
func formatKeyValue(v interface{}) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case map[string]interface{}, []interface{}:
		return "", false
	default:
		return fmt.Sprintf("%v", t), true
	}
}
