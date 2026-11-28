package main

/*

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Payment struct {
	//// Opisaniye pokupki 
	Description string

	// Summa pokupki
	USD  int
}

var mtx = sync.Mutex{}
var money = 1000
var paymentHistory = make([]Payment, 0)


func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body) /* • r.Body — это «тело» запроса. Когда клиент отправляет данные
	 (например, JSON с номером карты), они приходят в виде потока байтов именно сюда.
• io.ReadAll(...) — функция из стандартного пакета io. Она берет этот поток и вычитывает его полностью от 
начала до конца, превращая в обычный массив байтов ([]byte), чтобы с ним можно было работать в коде
 (например, распарсить JSON).
• httpRequestBody — переменная, куда сохранятся прочитанные байты.
• err — переменная для ошибки. Если во время чтения оборвется интернет или клиент закроет соединение, 
сюда запишется описание проблемы*/
/*	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // osibka servera ukazivayet
		return
	}

	httpRequestBodyString := string(httpRequestBody)
	parts := strings.SplitN(httpRequestBodyString, ",", 2) // делит строку по запятой "," максимум на 2 части.

	if len(parts) != 2 {
	w.WriteHeader(http.StatusBadRequest) // Отправляет клиенту числовой код статуса ответа (200, 400, 404, 500).
	return 
 }    
    usd, err := strconv.Atoi(parts[0])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // ukazivayet osiblu klienta
	}

	payment := Payment{
		Description: parts[1],
		USD: usd,
	}
	mtx.Lock()
    if money - usd >= 0 {
	money = money - usd
	}

	paymentHistory = append(paymentHistory, payment)
	fmt.Println("money:", money)
	fmt.Println("payment history:", paymentHistory)
    mtx.Unlock()
}

func main() {
http.HandleFunc("/pay", payHandler)

if err := http.ListenAndServe(":9091", nil); err != nil {
	fmt.Println("HTTP incorrect", err)
  
}
   
} */