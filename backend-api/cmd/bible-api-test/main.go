package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	// Testar API bible-api.com (gratuita, sem autenticação)
	url := "https://bible-api.com/john+3:16?translation=almeida"
	
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("❌ Erro: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("❌ Status: %d\n", resp.StatusCode)
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("Resposta: %s\n", string(body))
		return
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		fmt.Printf("❌ Erro ao decodificar: %v\n", err)
		return
	}

	fmt.Printf("✅ Sucesso!\n")
	fmt.Printf("Referência: %v\n", result["reference"])
	fmt.Printf("Texto: %v\n", result["text"])
}
