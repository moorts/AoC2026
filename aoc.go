package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

var SOLVERS = map[int](func(int, string) int){
	1: day1,
	2: day2,
	3: day3,
	4: day4,
	5: day5,
}

var SESSION_COOKIE string = "53616c7465645f5fcb56e92b444264f739427de855efcc2e1d8c3fb4cdba0ae97625d4c894a7fd62173d1f812be9f8498c9ea6331d14bfe5487325f8c1142c3d"
var YEAR int = 2026
var DAY int = 5

var SUBMIT bool = false
var PART int = 2
var TEST bool = true

func main() {
	data, _ := os.ReadFile(fmt.Sprintf("data/day%v_input.txt", DAY))

	answer := SOLVERS[DAY](PART, string(data))

	fmt.Println("Answer:", answer)

	if TEST {
		test_data, _ := os.ReadFile(fmt.Sprintf("data/day%v_test.txt", DAY))
		test_answer := SOLVERS[DAY](PART, string(test_data))

		fmt.Println("Test Answer:", test_answer)
	}

	if SUBMIT {
		result := submitDay(DAY, PART, strconv.Itoa(answer))
		fmt.Println(result)
	}
}

func submitDay(day int, level int, answer string) string {
	client := &http.Client{}

	PostData := url.Values{}
	PostData.Set("answer", answer)
	PostData.Set("level", strconv.Itoa(level))

	submit_url := fmt.Sprintf("https://adventofcode.com/%v/day/%v/answer", YEAR, day)

	req, err := http.NewRequest("POST", submit_url, strings.NewReader(PostData.Encode()))

	if err != nil {
		fmt.Printf("error = %s \n", err)
	}

	req.Header.Set("Cookie", "session="+SESSION_COOKIE)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)

	if err != nil {
		fmt.Printf("error = %s \n", err)
	}

	data, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		fmt.Printf("error = %s \n", err)
	}

	return string(data)
}
