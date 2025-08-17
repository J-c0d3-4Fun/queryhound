package main

import "fmt"

type LdapInjector struct {
	Url      string
	Username string
}

func NewLdapInector(url, username) *LdapInjector {
	c := &LdapInjector{
		Url:      url,
		Username: username,
	}
}

func (li *LdapInjector) TestPass(password) (bool, error) {
	payload := fmt.Sprint(`{email":"%smin","password":"%smin}`, li.Username, password)

}

func main() {
	c := NewLdapInector("https://juice-shop.herokuapp.com/#/login", "admin")
}
