# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 612 — Formulários Vivos (Go, só biblioteca padrão),
  família 6xx Automação & Integrações.
- Triagem local de respostas: validação por tipo (texto, e-mail,
  telefone, número com faixa, escolha, caixa), obrigatórios, campos
  desconhecidos e duplicadas por e-mail, com motivos por ficha.
- Gavetas de destino: linha de planilha (CSV), cartão de CRM (JSON) ou
  revisão; estatísticas de taxa de válidas, erros por campo e escolhas.
- Integração externa só no comando `enviar`, com `--url` indicada pelo
  usuário (https, ou http em localhost) e credencial opcional em
  `ARA612_TOKEN`, sempre mascarada na saída. Demo/testes/CI offline.
- Prancheta de recepção em `127.0.0.1:6120`: folha do formulário presa
  na presilha e móvel de gavetas onde as fichas caem; API JSON com
  health, demo e processar. E-mails mascarados na interface.
- CLI `demo`, `processar`, `exportar`, `enviar`, `serve`, `grafico`,
  `versao` e `help`; gráfico SVG gerado pelo próprio código.
