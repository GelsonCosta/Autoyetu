package maputil

import (
	"strconv"
	"strings"
	"time"
)

// GetString safely extracts a string value from a map with a default fallback.
func GetString(m map[string]any, key, def string) string {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	default:
		return def
	}
}

// GetBool safely extracts a boolean value from a map with a default fallback.
func GetBool(m map[string]any, key string, def ...bool) bool {
	defaultVal := false
	if len(def) > 0 {
		defaultVal = def[0]
	}
	if m == nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok || v == nil {
		return defaultVal
	}
	switch val := v.(type) {
	case bool:
		return val
	case string:
		s := strings.ToLower(strings.TrimSpace(val))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	case int:
		return val != 0
	case float64:
		return val != 0
	default:
		return defaultVal
	}
}

// GetFloat safely extracts a float64 value from a map with a default fallback.
func GetFloat(m map[string]any, key string, def ...float64) float64 {
	defaultVal := 0.0
	if len(def) > 0 {
		defaultVal = def[0]
	}
	if m == nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok || v == nil {
		return defaultVal
	}
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
			return f
		}
		return defaultVal
	default:
		return defaultVal
	}
}

// GetInt safely extracts an int value from a map with a default fallback.
func GetInt(m map[string]any, key string, def ...int) int {
	defaultVal := 0
	if len(def) > 0 {
		defaultVal = def[0]
	}
	if m == nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok || v == nil {
		return defaultVal
	}
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case string:
		if i, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return i
		}
		return defaultVal
	default:
		return defaultVal
	}
}

// GetInt64 safely extracts an int64 value from a map with a default fallback.
func GetInt64(m map[string]any, key string, def ...int64) int64 {
	defaultVal := int64(0)
	if len(def) > 0 {
		defaultVal = def[0]
	}
	if m == nil {
		return defaultVal
	}
	v, ok := m[key]
	if !ok || v == nil {
		return defaultVal
	}
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	case string:
		if i, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64); err == nil {
			return i
		}
		return defaultVal
	default:
		return defaultVal
	}
}

// GetMap safely extracts a nested map[string]any from a map.
func GetMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	if res, ok := v.(map[string]any); ok {
		return res
	}
	return nil
}

// GetSlice safely extracts a slice []any from a map.
func GetSlice(m map[string]any, key string) []any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	if res, ok := v.([]any); ok {
		return res
	}
	return nil
}

// GetDuration safely parses a duration string or seconds numeric value.
func GetDuration(m map[string]any, key string, def time.Duration) time.Duration {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch val := v.(type) {
	case string:
		if d, err := time.ParseDuration(strings.TrimSpace(val)); err == nil {
			return d
		}
		if s, err := strconv.ParseFloat(strings.TrimSpace(val), 64); err == nil {
			return time.Duration(s * float64(time.Second))
		}
		return def
	case float64:
		return time.Duration(val * float64(time.Second))
	case int:
		return time.Duration(val) * time.Second
	case int64:
		return time.Duration(val) * time.Second
	default:
		return def
	}
}
