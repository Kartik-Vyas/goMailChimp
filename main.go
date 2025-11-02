package main

import (
	"bytes"
	"fmt"
	"sync"
	"text/template"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {
	fmt.Println("welcome to email dispatcher")

	wg := &sync.WaitGroup{}

	recipientChan := make(chan Recipient)

	go loadRecipient("/Users/kartikvyas/Desktop/go_practice/email-dispatcher/email.csv", recipientChan)

	workerEmail := 5

	for i := 1; i <= workerEmail; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChan, wg)
	}
	wg.Wait()
}

func executeTemplate(rec Recipient) (string, error) {

	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}

	var tpl bytes.Buffer

	if err = t.Execute(&tpl, rec); err != nil {
		return "", err
	}
	return tpl.String(), nil
}
