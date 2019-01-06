package nsdclient

import (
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
	tokenRef, authCookies, err := getAuthToken()
	if err != nil {
		return
	}

	// cookiesBytes, _ := json.Marshal(nsdClient.authCookies)
	// cookiesJson := string(cookiesBytes)
	// log.Print(cookiesJson)

	// cookiesBytes1 := []byte(cookiesJson)

	// var dat []*http.Cookie

	// if err := json.Unmarshal(cookiesBytes1, &dat); err != nil {
	// 	panic(err)
	// }
	// fmt.Println(dat)

	httpClient, err := newClient(authCookies)
	if err != nil {
		return
	}

	body := url.Values{
		"_csrf":               {*tokenRef},
		"LoginForm[username]": {username},
		"LoginForm[password]": {password},
	}

	req, err := http.NewRequest("POST", "https://nsddata.ru/ru", strings.NewReader(body.Encode()))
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
		err = fmt.Errorf("status code error: %d %s", res.StatusCode, res.Status)
		return
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return
	}

	logoutSelection := doc.Find(".addnav .dropdown-menu [href='/logout']")
	if logoutSelection.Length() == 0 {
		err = fmt.Errorf("login is failed")
		return
	}

	nsdClient.authCookies = authCookies

	log.Print("Successfuly logged in!")
	return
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

func getAuthToken() (tokenRef *string, cookies []*http.Cookie, err error) {
	resp, err := http.Get("https://nsddata.ru/ru")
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

	tokenSelection := doc.Find("meta[name='csrf-token']")
	token, ok := tokenSelection.Attr("content")
	if !ok {
		err = fmt.Errorf("token is not found")
		return
	}

	tokenRef = &token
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
