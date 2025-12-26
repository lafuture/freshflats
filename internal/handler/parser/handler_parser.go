package parser

import (
	"context"
	"errors"
	"fmt"
	"log"
	"parser/config"
	"parser/internal/database"
	"parser/internal/models"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/playwright-community/playwright-go"
)

type Searcher struct {
	Url string
	Db  *database.Postgres

	Pw      *playwright.Playwright
	Browser playwright.Browser
	Context playwright.BrowserContext
	Page    playwright.Page
}

func (s *Searcher) Shutdown() {
	if s.Context != nil {
		_ = s.Context.Close()
	}
	if s.Browser != nil {
		_ = s.Browser.Close()
	}
	if s.Pw != nil {
		_ = s.Pw.Stop()
	}
}

func (s *Searcher) NewBrowser() error {
	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("playwright run: %w", err)
	}
	s.Pw = pw

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(false),
		Args: []string{
			"--blink-settings=imagesEnabled=false",
			"--disable-background-networking",
			"--disable-component-update",
			"--no-pings",
			"--mute-audio",
		},
	})
	if err != nil {
		_ = pw.Stop()
		return fmt.Errorf("chromium launch: %w", err)
	}
	s.Browser = browser
	return nil
}

func (s *Searcher) StartBrowser(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	// 1) выбираешь прокси + UA (как ты хочешь ротировать)
	proxyRaw := config.Proxy
	server, user, pass, err := parseProxy(proxyRaw)
	if err != nil {
		return "", err
	}
	ua := pickRandomUA()

	// 2) создаёшь контекст с proxy + userAgent
	brCtx, err := s.Browser.NewContext(playwright.BrowserNewContextOptions{
		Proxy: &playwright.Proxy{
			Server:   server,
			Username: playwright.String(user),
			Password: playwright.String(pass),
		},
		UserAgent: playwright.String(ua),
	})
	if err != nil {
		return "", fmt.Errorf("new context: %w", err)
	}
	defer brCtx.Close() // важно: закрыть контекст после запроса [web:16]

	// 3) страница внутри контекста
	page, err := brCtx.NewPage()
	if err != nil {
		return "", fmt.Errorf("new page: %w", err)
	}

	_, err = page.Goto(s.Url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(120_000),
	})
	if err != nil {
		return "", fmt.Errorf("goto: %w", err)
	}

	startHTML, err := page.Content()
	if err != nil {
		return "", fmt.Errorf("content page: %w", err)
	}
	if IsCaptchaPage(startHTML) {
		return "", errors.New("captcha page")
	}

	_, err = page.WaitForSelector(`div[data-marker="item"]`, playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(120_000),
		State:   playwright.WaitForSelectorStateAttached,
	})
	if err != nil {
		return "", fmt.Errorf("wait item: %w", err)
	}

	page.WaitForTimeout(3000)

	scroll := randomFraction()
	js := fmt.Sprintf(`window.scrollBy(0, document.body.scrollHeight * %f)`, scroll)
	_, err = page.Evaluate(js)
	if err != nil {
		return "", fmt.Errorf("scroll evaluate: %w", err)
	}

	mainHTML, err := page.Content()
	if err != nil {
		return "", fmt.Errorf("content main: %w", err)
	}

	page.WaitForTimeout(3000)

	return mainHTML, nil
}
func (s *Searcher) Search(ctx context.Context) error {
	resp, err := s.StartBrowser(ctx)
	if err != nil {
		return err
	}

	log.Printf("✅ Search: HTML size bytes: %d", len(resp))

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(resp))
	if err != nil {
		return err
	}

	res := make([]error, 0)
	log.Printf("✅ Search: Парсинг начался")
	count := 0

	doc.Find(`div[data-marker="item"]`).Each(func(i int, g *goquery.Selection) {
		id, _ := g.Attr("data-item-id")
		intid, _ := strconv.ParseInt(id, 10, 64)

		v, err := s.Db.IsApartInTable(intid)
		if err != nil {
			res = append(res, err)
			return
		}
		if v {
			return
		}

		title := strings.TrimSpace(g.Find(`a[data-marker="item-title"]`).Text())
		rooms, squares, apartfloor, housefloor := SplitTitle(title)

		price, _ := strconv.Atoi(g.Find("p[data-marker='item-price'] meta[itemprop='price']").AttrOr("content", ""))
		add := strings.TrimSpace(g.Find(`p[data-marker="item-specific-params"]`).Text())
		deposit, comission := SplitAdd(add)

		metro := strings.TrimSpace(g.Find(`div[data-marker="item-location"] p`).Eq(1).Find("span").Eq(1).Text())
		timetometro := RefactorTimeToMetro(strings.TrimSpace(g.Find(`div[data-marker="item-location"] p`).Eq(1).Find("span").Eq(2).Text()))

		link, _ := g.Find("a").Attr("href")
		if !strings.HasPrefix(link, "http") {
			link = "https://www.avito.ru" + link
		}

		m := &models.Ad{
			Id:          intid,
			Title:       title,
			Link:        link,
			Price:       price,
			Comission:   comission,
			Squares:     squares,
			ApartFloor:  apartfloor,
			HouseFloor:  housefloor,
			Rooms:       rooms,
			Deposit:     deposit,
			Metro:       metro,
			TimeToMetro: timetometro,
		}

		if err := s.Db.AddApart(*m); err != nil {
			res = append(res, err)
			return
		}

		log.Printf("✅ Search: Добавлено новое объявление: %s", title)
		count++
	})

	if len(res) != 0 {
		return errors.Join(res...)
	}

	log.Printf("✅ Search: Парсинг закончился, всего добавлено объявлений: %v", count)

	return nil
}
