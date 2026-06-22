package main

import (
	"strings"
	"testing"
	"time"
)

func TestSearchCEP_ValidCEP(t *testing.T) {
	result, err := searchCEP("01001-000")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if result.Cep == "" {
		t.Error("CEP não pode ser vazio")
	}

	if result.Api != "BrasilAPI" && result.Api != "ViaCEP" {
		t.Errorf("API inválida: %s", result.Api)
	}
}

func TestSearchCEP_Timeout(t *testing.T) {
	_, err := searchCEP("00000-000")
	if err == nil {
		t.Skip("API pode ter retornado para CEP inválido")
	}

	if !strings.Contains(err.Error(), "timeout") {
		t.Errorf("esperava erro de timeout, got: %v", err)
	}
}

func TestSearchCEP_NoHyphen(t *testing.T) {
	result, err := searchCEP("01001000")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	if result.Cep == "" {
		t.Error("CEP não pode ser vazio")
	}
}

func TestSearchCEP_ConcurrentAccess(t *testing.T) {
	ch := make(chan Address, 2)

	go fetchBrasilAPI("01001000", ch)
	go fetchViaCEP("01001000", ch)

	select {
	case result := <-ch:
		if result.Api != "BrasilAPI" && result.Api != "ViaCEP" {
			t.Errorf("API inválida: %s", result.Api)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout no teste de concorrência")
	}
}
