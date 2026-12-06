// Package part1 contains part1 solution
package part1

import (
	"fmt"
	"iter"
	"regexp"
	"strconv"
	"strings"
)

func Solve(lines iter.Seq[string]) int {
	var microwave string
	for l := range lines {
		microwave = l
	}
	buttons := strings.Fields(microwave)

	distinctNumbers := make(map[int]struct{}, 0)

	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				distinctNumbers[calculateTime(b1, b2, b3)] = struct{}{}
			}
		}
	}

	sum := 0
	for number := range distinctNumbers {
		sum += number
	}

	return sum
}

func calculateTime(b1, b2, b3 string) int {
	appendX := regexp.MustCompile(`^\[(\d)\]$`)
	multiplyByX := regexp.MustCompile(`^\[\*(\d)\]$`)
	devideByX := regexp.MustCompile(`^\[/(\d)\]$`)
	replaceXWithY := regexp.MustCompile(`^\[(\d)->(\d)\]$`)

	display := []rune{'0'}

	for _, b := range []string{b1, b2, b3} {
		switch {
		case appendX.MatchString(b):
			x := appendX.FindStringSubmatch(b)
			display = append(display, []rune(x[1])[0])
		case multiplyByX.MatchString(b):
			num, err := strconv.Atoi(string(display))
			if err != nil {
				panic(err)
			}
			subs := multiplyByX.FindStringSubmatch(b)
			x, err := strconv.Atoi(subs[1])
			if err != nil {
				panic(err)
			}
			num *= x
			display = []rune(strconv.Itoa(num))
		case devideByX.MatchString(b):
			num, err := strconv.Atoi(string(display))
			if err != nil {
				panic(err)
			}
			subs := devideByX.FindStringSubmatch(b)
			x, err := strconv.Atoi(subs[1])
			if err != nil {
				panic(err)
			}
			num /= x
			display = []rune(strconv.Itoa(num))
		case replaceXWithY.MatchString(b):
			r := replaceXWithY.FindStringSubmatch(b)
			x := r[1]
			y := r[2]
			xRune := []rune(x)[0]
			yRune := []rune(y)[0]
			for i, d := range display {
				if d == xRune {
					display[i] = yRune
				}
			}
		case b == "[oct]":
			num, err := strconv.Atoi(string(display))
			if err != nil {
				panic(err)
			}
			display = []rune(fmt.Sprintf("%o", num))
		case b == "[bksp]":
			if len(display) == 1 {
				display = []rune{'0'}
			} else {
				display = display[:len(display)-1]
			}
		default:
			return -1
		}
	}
	value, err := strconv.Atoi(string(display))
	if err != nil {
		panic(err)
	}
	return value
}
