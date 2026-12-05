package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func oct(state int) int {
	n, _ := strconv.Atoi(fmt.Sprintf("%o", state))
	return n
}

func bksp(state int) int {
	return state / 10
}

func day5_part1(data string) int {
	cmds := strings.Split(strings.TrimRight(data, "\n"), " ")
	buttons := [](func(state int) int){}
	// state := 26

	for _, cmd := range cmds {
		if cmd == "[oct]" {
			buttons = append(buttons, oct)
		} else if cmd == "[bksp]" {
			buttons = append(buttons, bksp)
		} else {
			re := regexp.MustCompile("\\[([0-9])\\]")
			matches := re.FindStringSubmatch(cmd)
			if len(matches) > 0 {
				digit, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state*10 + digit
				}

				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[\\*([0-9])\\]")
			matches = re.FindStringSubmatch(cmd)

			if len(matches) > 0 {
				multiplier, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state * multiplier
				}
				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[/([1-9])\\]")
			matches = re.FindStringSubmatch(cmd)

			if len(matches) > 0 {
				dividend, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state / dividend
				}
				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[([0-9])->([0-9])\\]")
			matches = re.FindStringSubmatch(cmd)
			if len(matches) > 0 {
				source := matches[1]
				target := matches[2]
				button := func(state int) int {
					if state == 0 && source == "0" {
						res, _ := strconv.Atoi(target)
						return res
					}
					res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(state), source, target))
					return res
				}
				buttons = append(buttons, button)
				continue
			}
		}
	}

	num_presses := 3

	states := map[int]bool{
		0: true,
	}

	achieved := map[int]bool{
		0: true,
	}

	for i := 1; i < num_presses+1; i++ {
		new_states := map[int]bool{}
		for _, btn := range buttons {
			for state, _ := range states {
				new_state := btn(state)
				new_states[new_state] = true
				achieved[new_state] = true
			}
		}
		states = new_states
	}

	result := 0

	for state, _ := range achieved {
		result += state
	}

	return result
}

func day5_part2(data string) int {
	cmds := strings.Split(strings.TrimRight(data, "\n"), " ")
	buttons := [](func(state int) int){}
	// state := 26

	for _, cmd := range cmds {
		if cmd == "[oct]" {
			buttons = append(buttons, oct)
		} else if cmd == "[bksp]" {
			buttons = append(buttons, bksp)
		} else {
			re := regexp.MustCompile("\\[([0-9])\\]")
			matches := re.FindStringSubmatch(cmd)
			if len(matches) > 0 {
				digit, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state*10 + digit
				}

				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[\\*([0-9])\\]")
			matches = re.FindStringSubmatch(cmd)

			if len(matches) > 0 {
				multiplier, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state * multiplier
				}
				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[/([1-9])\\]")
			matches = re.FindStringSubmatch(cmd)

			if len(matches) > 0 {
				dividend, _ := strconv.Atoi(matches[1])
				button := func(state int) int {
					return state / dividend
				}
				buttons = append(buttons, button)
				continue
			}

			re = regexp.MustCompile("\\[([0-9])->([0-9])\\]")
			matches = re.FindStringSubmatch(cmd)
			if len(matches) > 0 {
				source := matches[1]
				target := matches[2]
				button := func(state int) int {
					if state == 0 && source == "0" {
						res, _ := strconv.Atoi(target)
						return res
					}
					res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(state), source, target))
					return res
				}
				buttons = append(buttons, button)
				continue
			}
		}
	}

	states := map[int]bool{
		0: true,
	}

	achieved := map[int]bool{
		0: true,
	}

	keep_going := false

	for true {
		new_states := map[int]bool{}
		keep_going = false
		for _, btn := range buttons {
			for state, _ := range states {
				new_state := btn(state)
				str := strconv.Itoa(new_state)
				if len(str) > 4 {
					continue
				}
				if !achieved[new_state] {
					keep_going = true
					new_states[new_state] = true
					achieved[new_state] = true
				}
			}
		}
		if !keep_going {
			break
		}
		states = new_states
	}

	result := 0

	for state, _ := range achieved {
		result += state
	}

	return result
}

func day5(level int, data string) int {
	if level == 1 {
		return day5_part1(data)
	}
	return day5_part2(data)
}
