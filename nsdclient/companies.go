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
	companyCode      = "code_ndc_comp"
	companyShortName = "short_name_comp"
	companyFullName  = "full_name_comp"
	country          = "country_name"
	companyEngName   = "full_name_en_comp"
	oksm             = "oksm_code"
	companyStatus    = "company_state"
	ogrn             = "ogrn"
	lei              = "lei_code"
	companyType      = "comp_type_name"
	marketSector     = "market_sector"
	regDate          = "state_reg_date_rule"
	registrar        = "registrar_name"
	managingCompany  = "full_name_managing"
	specDepo         = "spec_dep_name"
	inn              = "inn"
	isBank           = "is_bank_4_non_resident"
)

var companiesListURL = fmt.Sprintf("https://nsddata.ru/ru/disc/org?set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&set_column_%s=on&view_all_records=1",
	companyCode, companyShortName, companyFullName, country, companyEngName, oksm, companyStatus, ogrn, lei, companyType, marketSector, regDate, registrar, managingCompany, specDepo, inn, isBank)

// CompanyItem is a NSD organization model representation.
type CompanyItem struct {
	ID               int
	URL              string
	Code             string
	ShortName        string
	ShortNameNoLegal string
	FullName         string
	Country          string
	EngName          string
	Oksm             string
	Status           string
	Ogrn             string
	Lei              string
	LegalForm        string
	Type             int
	MarketSector     string
	RegDate          string
	Registrar        string
	ManagingCompany  string
	SpecDepo         string
	Inn              string
	IsBank           bool
}

// FetchCompanies function fetches the list of all NSD instruments.
func (nsdClient *NsdClient) FetchCompanies(term *string) (companies []CompanyItem, isLogout bool, err error) {
	if !nsdClient.hasToken() {
		isLogout = true
		return
	}
	resp, err := nsdClient.get(companiesListURL + "&name_comp=" + *term)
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

	companies = make([]CompanyItem, dataRows.Length())

	dataRows.Each(func(i int, s *goquery.Selection) {
		col := s.Find("td")
		href, _ := s.Find("td a").Attr("href")
		orgURL, _ := url.Parse(fmt.Sprintf("https://nsddata.ru/ru/disc/org%s", href))
		id, _ := strconv.Atoi(orgURL.Query().Get("id"))
		compType, _ := strconv.Atoi(orgURL.Query().Get("type"))
		shortName := col.Eq(columnIndexMap[companyShortName]).Text()
		useless := []string{"ОАО", "АО", "ЗАО", "ПАО", "ООО", "(ОАО)", "(АО)", "(ЗАО)", "(ПАО)", "(ООО)"}
		shortNameNoLegal := strings.Join(filter(strings.FieldsFunc(shortName, func(r rune) bool {
			return r == ' ' || r == '"'
		}), func(s string) bool {
			return !contains(useless, s)
		}), " ")
		companies[i] = CompanyItem{
			ID:               id,
			Type:             compType,
			URL:              orgURL.String(),
			Code:             col.Eq(columnIndexMap[companyCode]).Text(),
			ShortName:        shortName,
			ShortNameNoLegal: shortNameNoLegal,
			FullName:         col.Eq(columnIndexMap[companyFullName]).Text(),
			Country:          col.Eq(columnIndexMap[country]).Text(),
			EngName:          col.Eq(columnIndexMap[companyEngName]).Text(),
			Oksm:             col.Eq(columnIndexMap[oksm]).Text(),
			Status:           col.Eq(columnIndexMap[companyStatus]).Text(),
			Ogrn:             col.Eq(columnIndexMap[ogrn]).Text(),
			Lei:              col.Eq(columnIndexMap[lei]).Text(),
			LegalForm:        col.Eq(columnIndexMap[companyType]).Text(),
			MarketSector:     col.Eq(columnIndexMap[marketSector]).Text(),
			RegDate:          col.Eq(columnIndexMap[regDate]).Text(),
			Registrar:        col.Eq(columnIndexMap[registrar]).Text(),
			ManagingCompany:  col.Eq(columnIndexMap[managingCompany]).Text(),
			SpecDepo:         col.Eq(columnIndexMap[specDepo]).Text(),
			Inn:              col.Eq(columnIndexMap[inn]).Text(),
			IsBank:           col.Eq(columnIndexMap[isBank]).Text() == "Да",
		}
	})

	return
}
