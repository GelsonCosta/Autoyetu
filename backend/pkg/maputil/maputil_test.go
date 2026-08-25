package maputil_test

import (
	"testing"
	"time"

	"github.com/gelsoncosta/autoyetu/pkg/maputil"
)

func TestMapUtil_GetString(t *testing.T) {
	data := map[string]any{
		"name":   "Autoyetu",
		"empty":  "",
		"number": 123,
	}

	if got := maputil.GetString(data, "name", "default"); got != "Autoyetu" {
		t.Errorf("GetString(name) = %v, want Autoyetu", got)
	}
	if got := maputil.GetString(data, "empty", "default"); got != "" {
		t.Errorf("GetString(empty) = %v, want ''", got)
	}
	if got := maputil.GetString(data, "missing", "default"); got != "default" {
		t.Errorf("GetString(missing) = %v, want default", got)
	}
	if got := maputil.GetString(data, "number", "default"); got != "123" {
		t.Errorf("GetString(number) = %v, want '123'", got)
	}
}

func TestMapUtil_GetBool(t *testing.T) {
	data := map[string]any{
		"enabled":  true,
		"disabled": false,
		"strTrue":  "true",
		"strFalse": "false",
		"str1":     "1",
	}

	if got := maputil.GetBool(data, "enabled", false); got != true {
		t.Errorf("GetBool(enabled) = %v, want true", got)
	}
	if got := maputil.GetBool(data, "disabled", true); got != false {
		t.Errorf("GetBool(disabled) = %v, want false", got)
	}
	if got := maputil.GetBool(data, "strTrue", false); got != true {
		t.Errorf("GetBool(strTrue) = %v, want true", got)
	}
	if got := maputil.GetBool(data, "strFalse", true); got != false {
		t.Errorf("GetBool(strFalse) = %v, want false", got)
	}
	if got := maputil.GetBool(data, "str1", false); got != true {
		t.Errorf("GetBool(str1) = %v, want true", got)
	}
	if got := maputil.GetBool(data, "missing", true); got != true {
		t.Errorf("GetBool(missing) = %v, want true", got)
	}
}

func TestMapUtil_GetFloat(t *testing.T) {
	data := map[string]any{
		"f":   3.14,
		"i":   42,
		"s":   "99.9",
		"bad": "invalid",
	}

	if got := maputil.GetFloat(data, "f", 0); got != 3.14 {
		t.Errorf("GetFloat(f) = %v, want 3.14", got)
	}
	if got := maputil.GetFloat(data, "i", 0); got != 42.0 {
		t.Errorf("GetFloat(i) = %v, want 42.0", got)
	}
	if got := maputil.GetFloat(data, "s", 0); got != 99.9 {
		t.Errorf("GetFloat(s) = %v, want 99.9", got)
	}
	if got := maputil.GetFloat(data, "bad", 5.0); got != 5.0 {
		t.Errorf("GetFloat(bad) = %v, want 5.0", got)
	}
}

func TestMapUtil_GetInt(t *testing.T) {
	data := map[string]any{
		"i":   100,
		"f":   200.0,
		"s":   "300",
		"bad": "nope",
	}

	if got := maputil.GetInt(data, "i", 0); got != 100 {
		t.Errorf("GetInt(i) = %v, want 100", got)
	}
	if got := maputil.GetInt(data, "f", 0); got != 200 {
		t.Errorf("GetInt(f) = %v, want 200", got)
	}
	if got := maputil.GetInt(data, "s", 0); got != 300 {
		t.Errorf("GetInt(s) = %v, want 300", got)
	}
	if got := maputil.GetInt(data, "bad", 10); got != 10 {
		t.Errorf("GetInt(bad) = %v, want 10", got)
	}
}

func TestMapUtil_GetDuration(t *testing.T) {
	data := map[string]any{
		"secs": 15,
		"str":  "30s",
	}

	if got := maputil.GetDuration(data, "secs", 0); got != 15*time.Second {
		t.Errorf("GetDuration(secs) = %v, want 15s", got)
	}
	if got := maputil.GetDuration(data, "str", 0); got != 30*time.Second {
		t.Errorf("GetDuration(str) = %v, want 30s", got)
	}
	if got := maputil.GetDuration(data, "missing", 5*time.Second); got != 5*time.Second {
		t.Errorf("GetDuration(missing) = %v, want 5s", got)
	}
}
