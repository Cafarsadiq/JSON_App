package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Payment struct {
	//// Opisaniye pokupki 
	Description string `json: "description"` 

	// Summa pokupki
	USD  int `json:"usd"`

	// Surname, Name, Father name
	FullName string `json:"fullName"`

	// Mesto propiski celoveka, soversayusego pokupki
	Adress string `json:"adress"`

	// Vrema oplati
	Time time.Time
}

func (p Payment) Println() {
	fmt.Println("Description:", p.Description)
	fmt.Println("USD: ", p.USD)
	fmt.Println("Fullname:", p.FullName)
	fmt.Println("Adress:", p.Adress)
}

var mtx = sync.Mutex{}
var money = 1000
var paymentHistory = make([]Payment, 0)

type HttpResponse struct {
	Money int `json: "money"`
	PaymentHistory []Payment `json:"history"`
}

func payHandler(w http.ResponseWriter, r *http.Request) {
	var payment Payment
	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
    fmt.Println("err:", err)
	w.WriteHeader(http.StatusInternalServerError)
	return
 }
   payment.Time = time.Now()
   
	payment.Println()
	mtx.Lock()
    if money - payment.USD >= 0 {
	money = money - payment.USD
	}

	paymentHistory = append(paymentHistory, payment)
    
	httpresponse := HttpResponse{
		Money: money,
		PaymentHistory: paymentHistory,
	}

	b, err := json.MarshalIndent(httpresponse, "", " ")
    if err != nil {
	fmt.Println("err", err)
    w.WriteHeader(http.StatusInternalServerError)    
	return
	}
	if _, err := w.Write(b); err !=nil {
		fmt.Println("err", err)
		return
	}


	fmt.Println("money:", money)
	fmt.Println("payment history:", paymentHistory)
    mtx.Unlock()
}

func main() {
http.HandleFunc("/pay", payHandler)

if err := http.ListenAndServe(":9091", nil); err != nil {
	fmt.Println("HTTP incorrect", err)
  
}
   
}