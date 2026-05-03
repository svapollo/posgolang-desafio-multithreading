# CEP Race - Buscar o endereço mais rápido entre duas APIs

Resumo
- Projeto em Go que realiza requisições concorrentes para duas APIs de CEP (BrasilAPI e ViaCEP) e usa a primeira resposta válida.
- Usa Goroutines, Channels e `select` com timeout de 1 segundo.

APIs usadas
- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

Pré-requisitos
- Go instalado. Versão mínima recomendada: `go 1.20+`.

Execução (terminal - Windows)
1. Abra o terminal (PowerShell ou CMD) na raiz do repositório.
2. Execute o comando:
    ```bash
    go run main.go
    ```

Observação sobre o CEP
- O CEP está definido em `main.go` na variável `cep := "01001000"`. 
Edite esse valor antes de executar para testar outros CEPs.

Saída esperada
- Quando uma API responder primeiro, verá algo como:
    - `Resposta da brasilapi.com.br: { ...JSON do endereço... }`
    - ou `Resposta da viacep.com.br: { ...JSON do endereço... }`
- Se nenhuma responder em 1 segundo:
    - `Tempo esgotado para obter resposta das APIs.`
