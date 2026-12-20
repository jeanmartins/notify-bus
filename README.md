# notify-bus

Monitora viagens de Fortaleza para Itapipoca em 23/12/2026 pela ClickBus e pela Guanabara. Requer Go 1.22 ou superior.

## Execução

A ClickBus requer Chrome ou Chromium em modo headless para executar o JavaScript. O monitor procura o Chrome Headless Shell em `~/.local/share/notify-bus/chrome-headless-shell-linux64/` e os executáveis do navegador no PATH. Para escolher outro executável, defina `CHROME_PATH` com o caminho completo. No WSL, use um navegador Linux.

Na raiz do projeto, execute `go run ./cmd/notify-bus`. Cada fonte é consultada ao iniciar e a cada 60 segundos. Os endpoints leem o último resultado em memória.

- [GET /viagens](http://localhost:8080/viagens) reúne os resultados das duas fontes.
- [GET /clickbus](http://localhost:8080/clickbus) renderiza a página em um novo processo do navegador a cada consulta, com limite de 40 segundos. O campo `frase_no_html` indica se o aviso aparece em um parágrafo de `[data-testid="search-results"] div p`. O aviso prevalece sobre cartões de datas alternativas. Sem aviso, a presença de `search-item-container` nos resultados indica disponibilidade. Sem ambos os sinais, a disponibilidade fica em `null`.
- [GET /guanabara](http://localhost:8080/guanabara) conta os itens de `trips`.

Em `/viagens`, o campo `viagens_disponiveis` vale `true` se qualquer fonte indicar viagens, `false` se ambas indicarem ausência e `null` nos demais casos.

## Desenvolvimento

Execute `go test ./...` para testar sem consultar os sites.

- `cmd/notify-bus` configura as URLs, o intervalo e o servidor.
- `internal/provider` consulta os sites e interpreta as respostas.
- `internal/model` define o resultado e a regra de disponibilidade conjunta.
- `internal/monitor` executa as consultas periódicas e guarda o último resultado de cada fonte.
- `internal/api` registra as rotas e responde em JSON.
# notify-bus
