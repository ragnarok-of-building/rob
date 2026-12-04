package ui

import (
	"reflect"
	"testing"
)

func TestLevelsDesc(t *testing.T) {
	got := levelsDesc([][2]string{{"0", "—"}, {"1", "Nv. 1"}, {"2", "Nv. 2"}, {"3", "Nv. 3"}})
	want := [][2]string{{"0", "—"}, {"3", "Nv. 3"}, {"2", "Nv. 2"}, {"1", "Nv. 1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("levels: %v", got)
	}
	got = levelsDesc([][2]string{{"0", "—"}, {"1", "1"}, {"2", "2"}})
	if got[1][0] != "2" {
		t.Errorf("bare numbers: %v", got)
	}
	foods := [][2]string{{"0", "—"}, {"1", "Palitos de FOR"}, {"2", "Churrasco"}}
	if got := levelsDesc(foods); !reflect.DeepEqual(got, foods) {
		t.Errorf("foods reordered: %v", got)
	}
}
