package gamedata

import (
	"bytes"
	"path/filepath"
	"reflect"
	"testing"
)

// The web page's gob catalog holds what the JSON one does (empty slices
// and maps may come back nil).
func TestGobRoundTrip(t *testing.T) {
	c, err := Load(filepath.Join("..", "..", "data", "gen", "catalog.json.gz"))
	if err != nil {
		t.Skip("no committed catalog:", err)
	}
	var buf bytes.Buffer
	if err := WriteGob(&buf, c); err != nil {
		t.Fatal(err)
	}
	got, err := ReadGob(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if path := firstDiff("Catalog", reflect.ValueOf(c), reflect.ValueOf(got)); path != "" {
		t.Errorf("differs at %s", path)
	}
}

// firstDiff is reflect.DeepEqual that takes nil and empty as equal; it
// returns where a and b first differ, or "".
func firstDiff(path string, a, b reflect.Value) string {
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			if a.IsNil() != b.IsNil() {
				return path
			}
			return ""
		}
		return firstDiff(path, a.Elem(), b.Elem())
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if !a.Type().Field(i).IsExported() {
				continue // gob leaves these out; none hold catalog data
			}
			if d := firstDiff(path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i)); d != "" {
				return d
			}
		}
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return path
		}
		for i := 0; i < a.Len(); i++ {
			if d := firstDiff(path+"[]", a.Index(i), b.Index(i)); d != "" {
				return d
			}
		}
	case reflect.Map:
		if a.Len() != b.Len() {
			return path
		}
		for _, k := range a.MapKeys() {
			bv := b.MapIndex(k)
			if !bv.IsValid() {
				return path + "{missing key}"
			}
			if d := firstDiff(path+"{}", a.MapIndex(k), bv); d != "" {
				return d
			}
		}
	default:
		if !reflect.DeepEqual(a.Interface(), b.Interface()) {
			return path
		}
	}
	return ""
}
