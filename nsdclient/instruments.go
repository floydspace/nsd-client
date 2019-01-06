package nsdclient

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"github.com/PuerkitoBio/goquery"
)

const (
	code            = "code_ndc"
	issuerShortName = "issuer_short_name"
	isin            = "isin"
	instrType       = "instr_type_id"
	mixedNumber     = "mixed_number"
	status          = "issue_state"
	isForQualOnly   = "for_qi_only"
	dateFrom        = "date_from"
	dateTo          = "date_to"
	currency        = "currency_code"
)

var securitiesListURL = fmt.Sprintf("https://nsddata.ru/ru/disc/sec?set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&view_all_records=1",
	code, issuerShortName, isin, instrType, mixedNumber, status, isForQualOnly, dateFrom, dateTo, currency)

// SecurityItem is a NSD security model representation.
type SecurityItem struct {
	ID              int
	Code            string
	IssuerShortName string
	Isin            string
	InstrTypeSlug   string
	InstrType       string
	MixedNumber     string
	Status          string
	IsForQualOnly   bool
	DateFrom        string
	DateTo          string
	Currency        string
}

// GetInstruments function fetches the list of all NSD instruments.
func (nsdClient *NsdClient) GetInstruments() {
	httpClient, err := newClient(nsdClient.authCookies)
	if err != nil {
		return
	}
	req, err := http.NewRequest("GET", securitiesListURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_14_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/71.0.3578.98 Safari/537.36")
	res, err := httpClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return
	}

	table := doc.Find("#view_search_rezults table")

	columnIndexMap := make(map[string]int)
	table.Find("tr[align] th a").Each(func(i int, s *goquery.Selection) {
		if attrValue, ok := s.Attr("onclick"); ok {
			re := regexp.MustCompile("sort_records\\('([^']+)'\\);return false;")
			submatch := re.FindStringSubmatch(attrValue)
			columnIndexMap[submatch[1]] = i
		}
	})

	table.Find("tr:not([align]):not([style])").Each(func(i int, s *goquery.Selection) {
		col := s.Find("td")
		href, _ := s.Find("td a").Attr("href")
		secURL, _ := url.Parse(fmt.Sprintf("https://nsddata.ru/ru/disc/sec%s", href))
		id, _ := strconv.Atoi(secURL.Query().Get("id"))
		sec := &SecurityItem{
			ID:              id,
			Code:            col.Eq(columnIndexMap[code]).Text(),
			IssuerShortName: col.Eq(columnIndexMap[issuerShortName]).Text(),
			Isin:            col.Eq(columnIndexMap[isin]).Text(),
			InstrType:       col.Eq(columnIndexMap[instrType]).Text(),
			MixedNumber:     col.Eq(columnIndexMap[mixedNumber]).Text(),
			Status:          col.Eq(columnIndexMap[status]).Text(),
			IsForQualOnly:   col.Eq(columnIndexMap[isForQualOnly]).Text() == "Да",
			DateFrom:        col.Eq(columnIndexMap[dateFrom]).Text(),
			DateTo:          col.Eq(columnIndexMap[dateTo]).Text(),
			Currency:        col.Eq(columnIndexMap[currency]).Text(),
		}
		fmt.Printf("Review %d: %+v\n", i, sec)
		sec = nil
	})

	return
}
