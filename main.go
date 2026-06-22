package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type Address struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Cidade     string `json:"cidade"`
	Uf         string `json:"uf"`
	Api        string `json:"-"`
}

type brasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
}

type viaCEPResponse struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
}

func fetchBrasilAPI(cep string, ch chan<- Address) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var brasilResp brasilAPIResponse
	if err := json.Unmarshal(body, &brasilResp); err != nil {
		return
	}

	ch <- Address{
		Cep:        brasilResp.Cep,
		Logradouro: brasilResp.Street,
		Bairro:     brasilResp.Neighborhood,
		Cidade:     brasilResp.City,
		Uf:         brasilResp.State,
		Api:        "BrasilAPI",
	}
}

func fetchViaCEP(cep string, ch chan<- Address) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}

	var viaResp viaCEPResponse
	if err := json.Unmarshal(body, &viaResp); err != nil {
		return
	}

	ch <- Address{
		Cep:        viaResp.Cep,
		Logradouro: viaResp.Logradouro,
		Bairro:     viaResp.Bairro,
		Cidade:     viaResp.Localidade,
		Uf:         viaResp.Uf,
		Api:        "ViaCEP",
	}
}

var cep string

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: busca-cep <CEP>")
		fmt.Println("Exemplo: busca-cep 01001-000")
		os.Exit(1)
	}

	cep = os.Args[1]

	result, err := searchCEP(cep)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("CEP retorna de: %s\n", result.Api)
	fmt.Printf("CEP: %s\n", result.Cep)
	fmt.Printf("Logradouro: %s\n", result.Logradouro)
	fmt.Printf("Bairro: %s\n", result.Bairro)
	fmt.Printf("Cidade: %s\n", result.Cidade)
	fmt.Printf("UF: %s\n", result.Uf)
}

func searchCEP(cep string) (Address, error) {
	cep = strings.ReplaceAll(cep, "-", "")
	cep = strings.ReplaceAll(cep, ".", "")

	matched, _ := regexp.MatchString(`^\d{8}$`, cep)
	if !matched {
		return Address{}, fmt.Errorf("CEP inválido: %s. Use o formato 00000-000 ou 00000000", cep)
	}

	ch := make(chan Address)

	go fetchBrasilAPI(cep, ch)
	go fetchViaCEP(cep, ch)

	select {
	case result := <-ch:
		return result, nil
	case <-time.After(1 * time.Second):
		return Address{}, fmt.Errorf("timeout: nenhuma API respondeu após 1 segundo")
	}
}
