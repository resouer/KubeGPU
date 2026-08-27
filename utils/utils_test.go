package utils

import (
	"reflect"
	"testing"
)

func TestUniqueSortedStrings(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "duplicates removed",
			in:   []string{"b", "a", "b", "a", "c"},
			want: []string{"a", "b", "c"},
		},
		{
			name: "unsorted input is sorted",
			in:   []string{"gamma", "alpha", "beta"},
			want: []string{"alpha", "beta", "gamma"},
		},
		{
			name: "empty input",
			in:   []string{},
			want: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UniqueSortedStrings(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("UniqueSortedStrings(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestUniqueSortedStringsDoesNotMutateInput(t *testing.T) {
	in := []string{"b", "a", "b", "c"}
	orig := make([]string, len(in))
	copy(orig, in)

	_ = UniqueSortedStrings(in)

	if !reflect.DeepEqual(in, orig) {
		t.Errorf("input was mutated: got %v, want %v", in, orig)
	}
}
