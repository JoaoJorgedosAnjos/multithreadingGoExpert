package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type APIResponse struct {
	Source string
	Data   string
}

func main() {
	zipCode := "73150150"

	resultCh := make(chan APIResponse, 2)

	go fetchAddress("BrasilAPI", "https://brasilapi.com.br/api/cep/v1/"+zipCode, resultCh)
	go fetchAddress("ViaCEP", "http://viacep.com.br/ws/"+zipCode+"/json/", resultCh)

	select {
	case res := <-resultCh:
		fmt.Printf("API Vencedora: %s\n", res.Source)
		fmt.Printf("Dados: %s\n", res.Data)

	case <-time.After(1 * time.Second):
		fmt.Println("Erro: Timeout. Nenhuma API respondeu em 1 segundo.")

	}
}

func fetchAddress(source, url string, ch chan<- APIResponse) {

	resp, err := http.Get(url)
	if err != nil {
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	ch <- APIResponse{
		Source: source,
		Data:   string(body),
	}
}
