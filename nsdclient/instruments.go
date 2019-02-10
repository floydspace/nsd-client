package nsdclient

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const (
	code            = "code_ndc"
	issuerShortName = "issuer_short_name"
	isin            = "isin"
	instrType       = "instr_type_id"
	regNumber       = "mixed_number"
	status          = "issue_state"
	isForQualOnly   = "for_qi_only"
	dateFrom        = "date_from"
	dateTo          = "date_to"
	currency        = "currency_code"
)

var instrumentsListURL = fmt.Sprintf("https://nsddata.ru/ru/disc/sec?set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&view_all_records=1",
	code, issuerShortName, isin, instrType, regNumber, status, isForQualOnly, dateFrom, dateTo, currency)

// InstrumentItem is a NSD instrument model representation.
type InstrumentItem struct {
	ID              int
	URL             string
	Code            string
	IssuerShortName string
	InstrumentName  string
	Isin            string
	InstrTypeSlug   string
	InstrType       string
	RegNumber       string
	Status          string
	IsForQualOnly   bool
	DateFrom        string
	DateTo          string
	Currency        string
}

// FetchInstruments function fetches the list of all NSD instruments.
func (nsdClient *NsdClient) FetchInstruments(term *string) (instruments []InstrumentItem, isLogout bool, err error) {
	if !nsdClient.hasToken() {
		isLogout = true
		return
	}
	resp, err := nsdClient.get(instrumentsListURL + "&issuer=" + *term) //+"&register_organ0=1&register_num_str=RU000A0JTN43")
	if err != nil {
		return
	}
	defer resp.Close()

	doc, err := goquery.NewDocumentFromReader(resp)
	if err != nil {
		return
	}

	if verifyAuthentication(doc) != nil {
		isLogout = true
		return
	}

	table := doc.Find("#view_search_rezults table:not(.page_navig)")

	columnIndexMap := make(map[string]int)
	table.Find("tr[align] th a").Each(func(i int, s *goquery.Selection) {
		if attrValue, ok := s.Attr("onclick"); ok {
			re := regexp.MustCompile("sort_records\\('([^']+)'\\);return false;")
			submatch := re.FindStringSubmatch(attrValue)
			columnIndexMap[submatch[1]] = i
		}
	})

	dataRows := table.Find("tr:not([align]):not([style])")

	instruments = make([]InstrumentItem, dataRows.Length())

	dataRows.Each(func(i int, s *goquery.Selection) {
		col := s.Find("td")
		href, _ := s.Find("td a").Attr("href")
		secURL, _ := url.Parse(fmt.Sprintf("https://nsddata.ru/ru/disc/sec%s", href))
		id, _ := strconv.Atoi(secURL.Query().Get("id"))
		issuerShortName := col.Eq(columnIndexMap[issuerShortName]).Text()
		useless := []string{"ОАО", "АО", "ЗАО", "ПАО", "ООО", "(ОАО)", "(АО)", "(ЗАО)", "(ПАО)", "(ООО)"}
		instrumentName := strings.Join(filter(strings.FieldsFunc(issuerShortName, func(r rune) bool {
			return r == ' ' || r == '"'
		}), func(s string) bool {
			return !contains(useless, s)
		}), " ")
		instruments[i] = InstrumentItem{
			ID:              id,
			URL:             secURL.String(),
			InstrTypeSlug:   secURL.Query().Get("type"),
			Code:            col.Eq(columnIndexMap[code]).Text(),
			IssuerShortName: issuerShortName,
			InstrumentName:  instrumentName,
			Isin:            col.Eq(columnIndexMap[isin]).Text(),
			InstrType:       col.Eq(columnIndexMap[instrType]).Text(),
			RegNumber:       col.Eq(columnIndexMap[regNumber]).Text(),
			Status:          col.Eq(columnIndexMap[status]).Text(),
			IsForQualOnly:   col.Eq(columnIndexMap[isForQualOnly]).Text() == "Да",
			DateFrom:        col.Eq(columnIndexMap[dateFrom]).Text(),
			DateTo:          col.Eq(columnIndexMap[dateTo]).Text(),
			Currency:        col.Eq(columnIndexMap[currency]).Text(),
		}
	})

	return
}

func filter(ss []string, test func(string) bool) (ret []string) {
	for _, s := range ss {
		if test(s) {
			ret = append(ret, s)
		}
	}
	return
}

func contains(a []string, x string) bool {
	for _, n := range a {
		if x == n {
			return true
		}
	}
	return false
}
