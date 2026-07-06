package main

import "testing"

func TestSoma(t *testing.T) {
	result := Soma(15, 15)
	if result != 30 {
		t.Errorf("Resultado da soma é inválido: %d", result)
	}
}
