package main

import (
	"fmt"
	"io" // omogucava citanje response-a 
	"net/http" // sadrzi funkcije za networking
)

func main() {
	resp, err := http.Get("http://google.com")
	if err != nil { // "ako varijabla err nije prazna"
		fmt.Println(err)
		return
	}
    defer resp.Body.Close() // zatvara konekciju koja je otvorena slanjem Get request-a, defer oznacava da se nece odmah zatvoriti vec na kraju funkcije main

    body, err := io.ReadAll(resp.Body) // pozivamo ReadAll funkciju iz io paketa koja cita sve iz response-a 
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(body)) // ispisujemo body response-a, potrebno je prvo konvertovati u string
}
