// Package part2 contains part2 solution
package part2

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
	display := []rune{'0'}

	for _, b := range buttons {
		displayCopy := make([]rune, len(display))
		copy(displayCopy, display)
		calculateTime(b, displayCopy, distinctNumbers, buttons)
	}

	sum := 0
	for number := range distinctNumbers {
		sum += number
	}

	return sum
}

func calculateTime(b string, display []rune,
	distinctNumbers map[int]struct{},
	buttons []string,
) {
	appendX := regexp.MustCompile(`^\[(\d)\]$`)
	multiplyByX := regexp.MustCompile(`^\[\*(\d)\]$`)
	devideByX := regexp.MustCompile(`^\[/(\d)\]$`)
	replaceXWithY := regexp.MustCompile(`^\[(\d)->(\d)\]$`)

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
		return
	}
	if len(display) > 4 {
		return
	}
	value, err := strconv.Atoi(string(display))
	if err != nil {
		panic(err)
	}
	if _, isVisited := distinctNumbers[value]; isVisited {
		return
	}

	distinctNumbers[value] = struct{}{}
	for _, button := range buttons {
		displayCopy := make([]rune, len(display))
		copy(displayCopy, display)
		calculateTime(button, displayCopy, distinctNumbers, buttons)
	}
}
