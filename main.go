package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	brasilAPIURL = "https://brasilapi.com.br/api/cep/v1/%s"
	viaCepURL    = "http://viacep.com.br/ws/%s/json/"
)

type apiResult struct {
	body   string
	source string
}

func main() {
	cep := "01001000"
	client := &http.Client{Timeout: time.Second}

	brasilCh := chamarApi(client, brasilAPIURL, cep)
	viaCh := chamarApi(client, viaCepURL, cep)

	select {
	case res := <-brasilCh:
		fmt.Println("Resposta da", res.source+":", res.body)
	case res := <-viaCh:
		fmt.Println("Resposta da", res.source+":", res.body)
	case <-time.After(time.Second):
		fmt.Println("Tempo esgotado para obter resposta das APIs.")
	}
}

func chamarApi(client *http.Client, urlFmt string, cep string) <-chan apiResult {
	ch := make(chan apiResult)
	go func() {
		defer close(ch)
		fullURL := fmt.Sprintf(urlFmt, cep)
		source := urlFmt
		parts := strings.Split(fullURL, "/")
		if len(parts) >= 3 {
			source = parts[2]
		}

		resp, err := client.Get(fullURL)
		if err != nil {
			ch <- apiResult{fmt.Sprintf("Erro ao chamar %s: %v", source, err), source}
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			ch <- apiResult{fmt.Sprintf("Erro ao ler resposta de %s: %v", source, err), source}
			return
		}
		ch <- apiResult{string(body), source}
	}()
	return ch
}
