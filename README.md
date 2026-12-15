<p align="center">
  <img src="assets/logo.svg" width="180" alt="Prancheta de recepção com a folha do formulário e o carimbo">
</p>

<h1 align="center">ARA 612 — Formulários Vivos</h1>

<p align="center"><em>Resposta na planilha e no CRM — cada ficha na gaveta certa.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="As oito fichas fictícias da demo caindo uma a uma nas gavetas CRM + planilha, Revisão e Duplicadas">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Prancheta com a folha da Oficina de Cerâmica ao lado do móvel de gavetas já arquivado">
</p>

O **Formulários Vivos** é a prancheta da recepção dos seus formulários:
você define os campos (nome, tipo, obrigatoriedade, opções, faixa) e
cada resposta que chega é **validada campo a campo** e arquivada na
gaveta certa — **linha de planilha (CSV)**, **cartão de CRM (JSON)** ou
**revisão**, com o motivo escrito na ficha. E-mail repetido cai na
gaveta de **duplicadas** e não gera cartão novo. Tudo **100% na sua
máquina**: Go só com a biblioteca padrão, sem nuvem, sem conta, sem
telemetria. É o agente **612** da família ARA, família 6xx de Automação
& Integrações.

## A triagem de demonstração

`./bin/ara612 demo` arquiva oito fichas **fictícias** da “Inscrição —
Oficina de Cerâmica”, sempre com os mesmos valores, offline:

| Ficha | Quem | Gaveta | Motivo |
|---|---|---|---|
| 1 | Marina Duarte | CRM + planilha | — |
| 2 | Paulo Serra | CRM + planilha | — |
| 3 | Marina Duarte | duplicada | e-mail já recebido na ficha 1 |
| 4 | Lia Prado | revisão | `email: e-mail inválido` |
| 5 | (sem nome) | revisão | `nome: obrigatório vazio` |
| 6 | Theo Ramos | revisão | `turma: opção fora da lista` |
| 7 | Bia Lemos | CRM + planilha | — |
| 8 | Caio Melo | revisão | `vagas: acima do máximo 4` |

Placar: **planilha 3 linhas · CRM 3 cartões · revisão 4 · duplicadas
1 · taxa de válidas 37,5% (3 de 8)**. Erros por campo: `email 1 ·
nome 1 · turma 1 · vagas 1`. Turmas das válidas: manhã 1, tarde 1,
noite 1. Na recepção os e-mails aparecem mascarados (`ma•••@exemplo.com`);
o CSV/JSON exportado é o arquivo seu, com os dados completos das
respostas válidas.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico de barras das fichas da demo por gaveta, gerado pelo próprio código">
</p>

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara612 demo        # triagem das 8 fichas fictícias
./bin/ara612 serve       # prancheta web em http://127.0.0.1:6120
./bin/ara612 help        # ajuda completa
```

O lançador `bin/ara612` compila o binário na primeira chamada (e quando
o código muda). Também dá para usar o `Makefile` (`make test`,
`make demo`, `make check`).

## Com seus formulários de verdade

A definição e as respostas são JSON — veja `exemplo/formulario.json` e
`exemplo/respostas.json` (os mesmos dados da demo):

```sh
./bin/ara612 processar exemplo/formulario.json exemplo/respostas.json
./bin/ara612 exportar  exemplo/formulario.json exemplo/respostas.json planilha.csv crm.json
```

Tipos de campo: `texto`, `email`, `telefone`, `numero` (com `minimo`/
`maximo`), `escolha` (com `opcoes`) e `caixa` (sim/não). Campo
obrigatório vazio, valor fora do tipo e campo que não existe no
formulário vão para a revisão com motivo — nada some em silêncio.

## Integração externa (só quando você mandar)

Demo, `processar` e `exportar` são locais: planilha e CRM são arquivos
na sua máquina, rotulados como simulação local. Para enviar os cartões
válidos a um serviço real (webhook da sua planilha/CRM), indique a URL
explicitamente; a credencial vai na variável de ambiente e **nunca é
impressa** (só mascarada, ex.: `••••1234`):

```sh
ARA612_TOKEN='seu-token' ./bin/ara612 enviar formulario.json respostas.json \
  --url https://seu-servico.exemplo/hook
```

Sem `--url` o comando recusa o envio. A URL precisa ser `https://`
(http só é aceito em localhost, para teste). Demo, testes e CI nunca
tocam a rede.

## Interface web

`./bin/ara612 serve` sobe a recepção em **http://127.0.0.1:6120** (só
localhost): a folha do formulário presa na presilha da prancheta e o
móvel de gavetas ao lado. Edite o JSON das fichas recebidas, aperte
“Carimbar e arquivar fichas” e veja cada ficha cair na gaveta certa,
com motivos e e-mails mascarados.

## API JSON local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara612",…}` |
| `GET /api/demo` | triagem completa da demo (fichas, gavetas, taxa) |
| `POST /api/processar` | corpo `{"formulario":{…},"respostas":[…]}` → mesma triagem |

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + grafico byte a byte + demo + exemplo
```

Os testes cobrem os valores fixos da demo, CSV/CRM gerados, validação
de cada tipo de campo, formulário inválido, formulário sem e-mail
(só planilha), máscaras de e-mail/segredo, as rotas do servidor e o
envio contra um servidor local de teste (nenhum serviço externo).

## Privacidade

Local e privado por desenho: nenhum dado sai da máquina sem o comando
`enviar` com a sua URL; segredos só via variável de ambiente e sempre
mascarados na saída; nenhum exemplo contém credencial real.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
