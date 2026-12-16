package importer

import (
	"fmt"
	"slices"
	"testing"
)

func TestPipelineParsesAndDropsBadLines(t *testing.T) {
	lines := []string{"9786041000001;Go;2015", "bad-line", "9786041000002;Rust;2018", "9786041000003;C;1978"}
	for _, parsers := range []int{0, 1, 3} {
		t.Run(fmt.Sprintf("parsers=%d", parsers), func(t *testing.T) {
			var titles []string
			for b := range Pipeline(t.Context(), parsers, lines...) {
				t.Log("tiêu đề:", b.Title)
				titles = append(titles, b.Title)
			}
			slices.Sort(titles)
			if want := []string{"C", "Go", "Rust"}; !slices.Equal(titles, want) {
				t.Errorf("titles = %q, want %q", titles, want)
			}
		})
	}
}

func TestPipelineWithoutLinesCloses(t *testing.T) {
	for b := range Pipeline(t.Context(), 3) {
		t.Errorf("unexpected book %+v", b)
	}
}
