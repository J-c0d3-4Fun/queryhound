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
	payload := fmt.Sprint(``)

}

func main() {
	c := NewLdapInector("https://0a9e008304bb623381a9204800d200a9.web-security-academy.net", "admin")
}
