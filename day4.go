package main

import (
	"strings"
)

func day4_part1(data string) int {
	barcodes := strings.Split(strings.TrimRight(data, "\n"), "\n")

	result := 0

	for _, barcode := range barcodes {
		for i := 1; i < len(barcode)+1; i++ {
			prefix := barcode[:i]

			possible := []byte(prefix)
			impossible := false

			for j := i; j < len(barcode); j++ {
				current := barcode[j]
				if current != '?' {
					if possible[j%i] == '?' {
						possible[j%i] = current
					} else if possible[j%i] != current {
						impossible = true
						break
					}
				}
			}

			if impossible {
				continue
			}

			result += i
			break
		}
	}
	return result
}

func day4_part2(data string) int {
	barcode := strings.ReplaceAll(data, "\n", "")

	result := 0

	for i := 1; i < len(barcode)+1; i++ {
		prefix := barcode[:i]

		possible := []byte(prefix)
		impossible := false

		for j := i; j < len(barcode); j++ {
			current := barcode[j]
			if current != '?' {
				if possible[j%i] == '?' {
					possible[j%i] = current
				} else if possible[j%i] != current {
					impossible = true
					break
				}
			}
		}

		if impossible {
			continue
		}

		result += i
		break
	}
	return result
}

func day4(part int, data string) int {
	if part == 1 {
		return day4_part1(data)
	} else {
		return day4_part2(data)
	}
}
