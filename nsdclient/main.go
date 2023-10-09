package nsdclient

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// NsdClient is a nsddata.ru client.
type NsdClient struct {
	authCookies []*http.Cookie
}

// New NsdClient instance.
func New(authCookies []*http.Cookie) *NsdClient {
	return &NsdClient{
		authCookies: authCookies,
	}
}

// Login to the nsddata.ru
func (nsdClient *NsdClient) Login(username string, password string) (authCookies []*http.Cookie, err error) {
	tokenRef, authURLRef, authCookies, err := getAuthToken()
	if err != nil {
		return
	}

	httpClient, err := newClient(authCookies)
	if err != nil {
		return
	}

	body := url.Values{
		"credentials": {username},
		"password":    {password},
		"CSRF":        {*tokenRef},
	}

	req, err := http.NewRequest("POST", *authURLRef, strings.NewReader(body.Encode()))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_14_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/71.0.3578.98 Safari/537.36")

	res, err := httpClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		buf := new(bytes.Buffer)
		buf.ReadFrom(res.Body)
		message := buf.String()
		err = fmt.Errorf("status code error: %d %s", res.StatusCode, message)
		return
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return
	}

	err = verifyAuthentication(doc)
	if err != nil {
		return
	}

	nsdClient.authCookies = authCookies

	log.Print("Successfuly logged in!")
	return
}

func (nsdClient *NsdClient) hasToken() bool {
	return nsdClient.authCookies != nil && len(nsdClient.authCookies) > 0
}

func newClient(cookies []*http.Cookie) (*http.Client, error) {
	cookieJar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	cookieURL, err := url.Parse("https://nsddata.ru/")
	if err != nil {
		return nil, err
	}

	cookieJar.SetCookies(cookieURL, cookies)

	return &http.Client{
		Timeout: time.Second * 10,
		Jar:     cookieJar,
	}, nil
}

func getAuthToken() (tokenRef *string, authURLRef *string, cookies []*http.Cookie, err error) {
	resp, err := http.Get("https://nsddata.ru/login?url=https://nsddata.ru/ru")
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		err = fmt.Errorf("status code error: %d %s", resp.StatusCode, resp.Status)
		return
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return
	}

	tokenSelection := doc.Find("input[name='CSRF']")
	token, ok := tokenSelection.Attr("value")
	if !ok {
		err = fmt.Errorf("token is not found")
		return
	}

	authURLSelection := doc.Find("#Form1")
	authURL, ok := authURLSelection.Attr("action")
	if !ok {
		err = fmt.Errorf("authentication url is not found")
		return
	}

	tokenRef = &token
	authURLRef = &authURL
	cookies = resp.Cookies()

	return
}

func (nsdClient *NsdClient) get(url string) (body io.ReadCloser, err error) {
	httpClient, err := newClient(nsdClient.authCookies)
	if err != nil {
		return
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_14_2) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/71.0.3578.98 Safari/537.36")

	res, err := httpClient.Do(req)
	if err != nil {
		return
	}

	if res.StatusCode != 200 {
		err = fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
		res.Body.Close()
		return
	}

	body = res.Body

	return
}

func verifyAuthentication(doc *goquery.Document) error {
	logoutSelection := doc.Find(".addnav .dropdown-menu [href='/logout']")
	if logoutSelection.Length() == 0 {
		return fmt.Errorf("login is failed")
	}

	return nil
}
