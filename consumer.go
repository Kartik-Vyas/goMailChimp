package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {

	defer wg.Done()

	for recepient := range ch {

		smtpHost := "localhost"
		smtpPort := "1025"

		// formatedMsg := fmt.Sprintf("To : %s\r\nSubject: Test Email\r\n\r\n%s\r\n", recepient.Email, "Just for testinng email campaign.")
		// msg := []byte(formatedMsg)

		msg, err := executeTemplate(recepient)
		if err != nil {
			fmt.Printf("Error in worker %d, for the email%s", id, recepient.Email)
			continue
		}

		fmt.Printf("Worker : %d, sending email to %s", id, recepient.Email)

		if err := smtp.SendMail(smtpHost+":"+smtpPort, nil, "vyaskartik1996@gmail.com", []string{recepient.Email}, []byte(msg)); err != nil {
			log.Fatal()
		}

		time.Sleep(50 * time.Millisecond)

		fmt.Printf("Worker : %d, sent email to %s", id, recepient.Email)

	}

}
