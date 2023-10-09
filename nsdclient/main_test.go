package nsdclient

import (
	"fmt"
	"testing"
)

func TestApp(t *testing.T) {
	nc := New(nil)
	authCookies, _ := nc.Login("stock@kubank.ru", "KUbank1989")
	fmt.Print(authCookies)
}
