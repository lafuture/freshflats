package parser

import (
	"fmt"
	"math/rand"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func SplitTitle(title string) (rooms int, squares float64, apartfloor, housefloor int) {
	title = strings.ReplaceAll(title, "эт.", "")
	title = strings.ReplaceAll(title, "этаж", "")
	title = strings.ReplaceAll(title, "\u00A0", " ")

	reSq := regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*м²`)
	if m := reSq.FindStringSubmatch(title); len(m) > 1 {
		s := strings.ReplaceAll(m[1], ",", ".")
		squares, _ = strconv.ParseFloat(s, 64)
	}

	if strings.Contains(strings.ToLower(title), "студ") {
		rooms = 0
	} else {
		reRooms := regexp.MustCompile(`(\d+)[-\s]*к`)
		if m := reRooms.FindStringSubmatch(title); len(m) > 1 {
			rooms, _ = strconv.Atoi(m[1])
		}
	}

	reFl := regexp.MustCompile(`(\d+)\s*\/\s*(\d+)`)
	if m := reFl.FindStringSubmatch(title); len(m) == 3 {
		apartfloor, _ = strconv.Atoi(m[1])
		housefloor, _ = strconv.Atoi(m[2])
	}

	return
}

func SplitAdd(add string) (deposit, comission int) {
	parts := strings.Split(add, " · ")

	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.ReplaceAll(p, "\u00A0", " ")
		pl := strings.ToLower(p)

		if strings.Contains(pl, "без залога") {
			deposit = 0
		} else if strings.Contains(pl, "залог") {
			re := regexp.MustCompile(`(\d[\d\s]*)`)
			if m := re.FindStringSubmatch(p); len(m) > 1 {
				num := strings.ReplaceAll(m[1], " ", "")
				deposit, _ = strconv.Atoi(num)
			}
		}

		if strings.Contains(pl, "без комиссии") {
			comission = 0
		} else if strings.Contains(pl, "комис") {
			re := regexp.MustCompile(`(\d[\d\s]*)`)
			if m := re.FindStringSubmatch(p); len(m) > 1 {
				num := strings.ReplaceAll(m[1], " ", "")
				comission, _ = strconv.Atoi(num)
			}
		}
	}

	return
}

func InDigits(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func RefactorTimeToMetro(timeToMetro string) int {
	s := strings.Split(strings.Replace(timeToMetro, "–", " ", -1), " ")
	res := 0
	for _, t := range s {
		if InDigits(t) {
			tdigit, _ := strconv.Atoi(t)
			if tdigit > res {
				res = tdigit
			}
		}
	}

	return res
}

func IsCaptchaPage(html string) bool {
	return strings.Contains(html, "Доступ ограничен: проблема с IP") ||
		strings.Contains(html, "капч")
}

func randomFraction() float64 {
	return 0.5 + rand.Float64()*0.25
}

func parseProxy(raw string) (server, username, password string, err error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", "", err
	}
	server = fmt.Sprintf("%s://%s", u.Scheme, u.Host)
	if u.User != nil {
		username = u.User.Username()
		password, _ = u.User.Password()
	}
	return server, username, password, nil
}

func pickRandomUA() string {
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0",
		"Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; WOW64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.5756.197 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/113.0.5672 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/104.0.5112.79 Safari/537.36",
	}

	rand.Seed(time.Now().UnixNano())
	return userAgents[rand.Intn(len(userAgents))]
}
