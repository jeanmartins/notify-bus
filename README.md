# notify-bus

Monitora viagens de Fortaleza para Itapipoca pela ClickBus e pela Guanabara. Requer Go 1.22 ou superior.

## Data da viagem

Defina `DEPARTURE_DATE` no arquivo `.env` na raiz do projeto. Se ele ainda não existir, copie `.env.example` para `.env`. Use o formato obrigatório `AAAA-MM-DD`.

```dotenv
DEPARTURE_DATE=2026-12-23
```

Reinicie o monitor após alterar a data. Para consultar outra data sem editar o arquivo, execute, por exemplo, `DEPARTURE_DATE=2026-12-28 go run ./cmd/notify-bus`. A data aparece no log de inicialização e nos alertas. Cada data mantém seu próprio histórico no SQLite.

## Execução

A ClickBus requer Chrome ou Chromium em modo headless para executar o JavaScript. O monitor procura o Chrome Headless Shell em `~/.local/share/notify-bus/chrome-headless-shell-linux64/` e os executáveis do navegador no PATH. Para escolher outro executável, defina `CHROME_PATH` com o caminho completo. No WSL, use um navegador Linux.

Na raiz do projeto, execute `go run ./cmd/notify-bus`. Cada fonte é consultada ao iniciar e a cada 60 segundos. Os endpoints leem o último resultado em memória.

- [GET /viagens](http://localhost:8080/viagens) reúne os resultados das duas fontes.
- [GET /clickbus](http://localhost:8080/clickbus) renderiza a página em um novo processo do navegador a cada consulta, com limite de 40 segundos. O campo `frase_no_html` indica se há “Essa linha não tem viagens” em `[data-testid="search-results"] div p` ou “Tente outra data ou cidade” em `[data-testid="search-results"] div h2`. Qualquer um dos avisos prevalece sobre cartões de datas alternativas. Sem aviso, a presença de `search-item-container` nos resultados indica disponibilidade. Sem ambos os sinais, a disponibilidade fica em `null`.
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

## Notificações no celular

A compilação com SQLite requer CGO habilitado e um compilador C, como GCC. Execute os comandos na raiz do projeto.

1. Instale o [ntfy](https://ntfy.sh/) e permita notificações.
2. Se não existir um arquivo `.env`, copie `.env.example` para `.env`, preencha `NTFY_TOPIC` com um valor aleatório (por exemplo, gere com `openssl rand -hex 24`) e defina `NTFY_ENABLED=true`.
3. No aplicativo, assine o tópico indicado em `NTFY_TOPIC` no servidor configurado em `NTFY_SERVER`. Mantenha o tópico em segredo. No servidor público, quem souber o nome de um tópico não reservado pode ler e publicar mensagens.
4. Execute `go run ./cmd/notify-bus -test-notification` para enviar uma mensagem de teste e encerrar. O teste independe de `NTFY_ENABLED` e não altera o SQLite.
5. Execute `go run ./cmd/notify-bus` e mantenha o processo ativo. Reinicie após alterar o arquivo de configuração. Variáveis já definidas no ambiente têm prioridade sobre o arquivo.

O pacote `internal/notification` envia um alerta por opção, site, rota e data. O campo `opcoes` da API lista os identificadores e detalhes extraídos. Na ClickBus, a chave combina horário de saída, classe, empresa e terminal visíveis no cartão. Opções indistinguíveis no HTML compartilham o mesmo alerta. Na Guanabara, o monitor usa `trip_id` e classe, com horário e local como alternativa quando o ID está ausente. Preço e assentos não alteram a chave.

Se uma opção desaparecer de uma consulta confirmada e voltar, ela gera novo alerta. Consultas inconclusivas preservam o histórico. A tabela `trip_alerts` é independente da tabela antiga `alerts`, que não identificava viagens individuais. Por isso a primeira execução após a atualização pode repetir um alerta.

O banco em `DATABASE_PATH` guarda o estado entre reinícios. Se o envio falhar, haverá uma nova tentativa na próxima consulta positiva. A confirmação do servidor ntfy não garante entrega no dispositivo. Se o servidor aceitar a mensagem e a conexão cair antes da confirmação, pode haver duplicidade.

Use `NTFY_PRIORITY` com um dos valores `min`, `low`, `default`, `high` ou `urgent`. Para manter apenas a API e o monitoramento, defina `NTFY_ENABLED=false`.
