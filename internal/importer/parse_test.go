package importer

import (
	"errors"
	"strconv"
	"testing"

	"github.com/ductvh-3178/golib/internal/catalog"
)

func TestParseLine(t *testing.T) {
	want := catalog.Book{ISBN: "9786041000001", Title: "Go", Year: 2015, Copies: 1, Available: 1}
	for _, line := range []string{"9786041000001;Go;2015", " 9786041000001 ; Go ; 2015\r"} {
		got, err := parseLine(line)
		if err != nil || got != want {
			t.Errorf("parseLine(%q) = %+v, %v; want %+v", line, got, err, want)
		}
	}
}

func TestParseLineRejectsBadLines(t *testing.T) {
	for _, line := range []string{
		"",
		"bad-line",
		"9786041000001;Go",
		"9786041000001;Go;2015;extra",
		"9786041000001;Go;",
		"9786041000001;Go;năm nay",
		"123;Go;2015",
		"9786041000001; ;2015",
	} {
		if b, err := parseLine(line); err == nil {
			t.Errorf("parseLine(%q) = %+v, want error", line, b)
		}
	}
}

func TestParseLineKeepsCause(t *testing.T) {
	if _, err := parseLine("9786041000001;Go;x"); !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("bad year: err = %v, want ErrSyntax in chain", err)
	}
	_, err := parseLine("123;Go;2015")
	if ve, ok := errors.AsType[*catalog.ValidationError](err); !ok || ve.Field != "ISBN" {
		t.Errorf("bad ISBN: err = %v, want ValidationError on ISBN", err)
	}
}
