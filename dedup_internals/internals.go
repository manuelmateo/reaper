package dedupinternals

import (
	"fmt"
	"strings"
	"unicode"
)

type ComparisonResult int

const (
	Exact ComparisonResult = iota
	Insertion
	Deletion
	Modification
	Unknown
)

func Some_func() {

}

func Compare_lines(s1 string, s2 string) ComparisonResult {
	if s1 == s2 {
		return Exact
	}

	if strings.Contains(s1, s2) || strings.Contains(s2, s1) {
		return Modification
	}
	return Unknown
}

func Print_matrix(s1 string, s2 string, matrix [][]ComparisonResult) {

}

func Get_comparison_matrix(s1 string, s2 string) [][]ComparisonResult {
	_lines1 := strings.Split(s1, "\n")
	_lines2 := strings.Split(s2, "\n")

	// size := max(len(_lines1), len(_lines2))

	var lines1 []string
	var lines2 []string
	max_size := max(len(_lines1), len(_lines2))
	min_size := min(len(_lines1), len(_lines2))

	if len(_lines1) >= len(_lines2) {
		lines1 = _lines1
		lines2 = _lines2

	} else {
		fmt.Println("here")
		lines1 = _lines2
		lines2 = _lines1

	}

	result := make([][]ComparisonResult, min_size)
	for i := range result {
		result[i] = make([]ComparisonResult, max_size)
	}

	for line1 := range lines1 {
		for line2 := range lines2 {
			l1 := Strip_whitespace(lines1[line1])
			l2 := Strip_whitespace(lines2[line2])

			result[line2][line1] = Compare_lines(l1, l2)
		}
	}

	fmt.Println(result)
	return result
}

func Strip_whitespace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}
