package main

import (
	"fmt"
	"net/http"
	"strings"
)

type LdapInjector struct {
	Url      string
	Username string
}

func NewLdapInector(url, username) *LdapInjector {
	c := &LdapInjector{
		Url:      url,
		Username: username,
	}
	return c
}

func (li *LdapInjector) TestPass(password string) (bool, error) {
	payload := fmt.Sprintf(`{"email":"%s","password":"%s"}`, li.Username, password)
	req, err := http.NewRequest("POST", li.Url, strings.NewReader(payload))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Content-Type", "application/json")

	// // If you need to enable redirect
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	// // this executes after the request completes above
	defer resp.Body.Close()

	return resp.StatusCode == 302, nil

}

func main() {
	c := NewLdapInector("https://juice-shop.herokuapp.com/#/login", "admin")
	resp, err := c.TestPass("password")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Response:", resp)
}
