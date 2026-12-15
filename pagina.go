// pagina.go — a prancheta de recepção do ARA 612.
// Objeto: prancheta de madeira com presilha metálica segurando a folha
// do formulário à esquerda; à direita, o móvel de gavetas (CRM +
// planilha, Revisão, Duplicadas) onde as fichas caem ao processar.
package main

import (
	"encoding/json"
	"strings"
)

func paginaHTML() string {
	formJSON, _ := json.MarshalIndent(formularioDemo(), "", "  ")
	respJSON, _ := json.MarshalIndent(respostasDemo(), "", "  ")
	pagina := strings.Replace(paginaModelo, "__FORMULARIO__", string(formJSON), 1)
	return strings.Replace(pagina, "__RESPOSTAS__", string(respJSON), 1)
}

const paginaModelo = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 612 — Formulários Vivos</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif;
         background: repeating-linear-gradient(90deg,#5d4630 0 90px,#55402b 90px 180px);
         color:#33271a; min-height:100vh; padding:26px 18px 40px; }
  .balcao { max-width:1060px; margin:0 auto; }
  .placa { text-align:center; color:#f3e7cf; margin-bottom:20px; }
  .placa h1 { margin:0; font-size:34px; letter-spacing:.5px; font-variant:small-caps; }
  .placa p { margin:4px 0 0; font-style:italic; opacity:.9; }
  .mesa { display:grid; grid-template-columns: 1fr 1fr; gap:26px; align-items:start; }
  @media (max-width:820px){ .mesa{grid-template-columns:1fr;} }
  /* prancheta */
  .prancheta { background:linear-gradient(160deg,#a4713f,#8a5a2e); border-radius:14px;
    padding:34px 22px 22px; position:relative; box-shadow:0 14px 30px rgba(0,0,0,.45), inset 0 0 0 3px #75501f; }
  .presilha { position:absolute; top:-14px; left:50%; transform:translateX(-50%);
    width:150px; height:44px; background:linear-gradient(#d9d9d9,#9a9a9a);
    border-radius:10px 10px 4px 4px; box-shadow:0 4px 8px rgba(0,0,0,.4);
    display:flex; align-items:center; justify-content:center; }
  .presilha::after { content:""; width:26px; height:26px; border-radius:50%;
    background:radial-gradient(circle at 35% 35%,#fff,#8c8c8c); border:2px solid #6f6f6f; }
  .folha { background:#fffdf4; border-radius:3px; padding:20px 22px;
    box-shadow:0 3px 10px rgba(0,0,0,.3);
    background-image:repeating-linear-gradient(#fffdf4 0 27px,#e8e0c8 27px 28px); }
  .folha h2 { margin:0 0 2px; font-size:21px; }
  .folha .sub { font-style:italic; color:#7a6a4a; margin-bottom:14px; font-size:14px; }
  .campo { margin:11px 0; font-size:15px; }
  .campo b { display:inline-block; min-width:128px; }
  .campo .tipo { color:#8a5a2e; font-size:12.5px; text-transform:uppercase; letter-spacing:.6px; }
  .campo .obrig { color:#b3543f; font-weight:bold; }
  textarea { width:100%; height:150px; margin-top:14px; font-family:ui-monospace,Menlo,monospace;
    font-size:12px; border:1px dashed #b8a67e; border-radius:4px; background:#fffef9; padding:8px; }
  label.rot { display:block; margin-top:14px; font-size:13px; font-style:italic; color:#6b5836; }
  button.carimbo { margin-top:16px; width:100%; padding:13px; font-family:inherit; font-size:18px;
    font-variant:small-caps; letter-spacing:1.5px; cursor:pointer; color:#fff8ea;
    background:linear-gradient(#2e7d5b,#256349); border:3px double #dcefe2; border-radius:8px; }
  button.carimbo:active { transform:translateY(2px); }
  /* móvel de gavetas */
  .movel { background:linear-gradient(180deg,#6e5136,#5d4429); border-radius:12px; padding:18px;
    box-shadow:0 14px 30px rgba(0,0,0,.45), inset 0 0 0 3px #4c3820; }
  .movel h2 { color:#f3e7cf; margin:2px 4px 14px; font-variant:small-caps; letter-spacing:1px; font-size:20px;}
  .gaveta { background:linear-gradient(180deg,#8a6a44,#7a5c39); border:2px solid #4c3820;
    border-radius:8px; margin-bottom:14px; padding:12px 14px 10px; position:relative;
    box-shadow:inset 0 2px 0 rgba(255,255,255,.18); min-height:92px; }
  .gaveta .etiqueta { display:inline-block; background:#f7f1e3; border:1px solid #b8a67e;
    border-radius:3px; padding:2px 14px; font-variant:small-caps; letter-spacing:1px; font-size:15px; }
  .gaveta .puxador { position:absolute; top:14px; right:16px; width:52px; height:14px;
    border:3px solid #3d2c17; border-top:none; border-radius:0 0 26px 26px; }
  .gaveta .conta { float:right; margin-right:76px; color:#f3e7cf; font-size:22px; }
  .fichas { margin-top:10px; display:flex; flex-direction:column; gap:7px; }
  .ficha { background:#fffdf4; border-left:6px solid #2e7d5b; border-radius:2px;
    padding:6px 10px; font-size:14px; box-shadow:0 2px 5px rgba(0,0,0,.25);
    animation:cair .45s ease both; }
  .ficha.revisao { border-left-color:#b3543f; }
  .ficha.duplicada { border-left-color:#c9a227; }
  .ficha small { display:block; color:#8a4a38; font-style:italic; }
  .ficha .mail { color:#7a6a4a; font-size:12.5px; }
  @keyframes cair { from { transform:translateY(-26px) rotate(-2deg); opacity:0; }
                    to { transform:none; opacity:1; } }
  .vazia { color:#e6d9bd; font-style:italic; font-size:14px; margin-top:8px; }
  .placar { color:#f3e7cf; text-align:center; font-size:16px; margin-top:4px; min-height:22px; }
  .nota { text-align:center; color:#e6d9bd; font-size:13px; font-style:italic; margin-top:18px; }
</style>
</head>
<body>
<div class="balcao">
  <div class="placa">
    <h1>Recepção · Formulários Vivos</h1>
    <p>ARA 612 — cada resposta cai na gaveta certa: planilha, CRM ou revisão.</p>
  </div>
  <div class="mesa">
    <section class="prancheta" aria-label="Prancheta com o formulário">
      <div class="presilha"></div>
      <div class="folha">
        <h2 id="nome-form">Inscrição — Oficina de Cerâmica</h2>
        <div class="sub">folha de inscrição presa na prancheta · simulação local, nada sai da máquina</div>
        <div id="campos"></div>
        <label class="rot" for="respostas">Fichas recebidas (JSON — edite e processe de novo):</label>
        <textarea id="respostas" spellcheck="false"></textarea>
        <button class="carimbo" id="processar">Carimbar e arquivar fichas</button>
      </div>
    </section>
    <section class="movel" aria-label="Móvel de gavetas">
      <h2>Arquivo de gavetas</h2>
      <div class="gaveta" id="g-crm">
        <span class="etiqueta">CRM + planilha</span><span class="conta" id="c-crm">–</span><span class="puxador"></span>
        <div class="fichas"></div>
      </div>
      <div class="gaveta" id="g-revisao">
        <span class="etiqueta">Revisão</span><span class="conta" id="c-revisao">–</span><span class="puxador"></span>
        <div class="fichas"></div>
      </div>
      <div class="gaveta" id="g-duplicada">
        <span class="etiqueta">Duplicadas</span><span class="conta" id="c-duplicada">–</span><span class="puxador"></span>
        <div class="fichas"></div>
      </div>
      <div class="placar" id="placar"></div>
    </section>
  </div>
  <p class="nota">E-mails aparecem mascarados na recepção. Enviar a planilha/CRM de verdade só pelo comando
  <code>enviar</code>, com a URL e a credencial que você indicar.</p>
</div>
<script>
const FORMULARIO = __FORMULARIO__;
const RESPOSTAS = __RESPOSTAS__;
document.getElementById('respostas').value = JSON.stringify(RESPOSTAS, null, 2);
document.getElementById('nome-form').textContent = FORMULARIO.nome;
document.getElementById('campos').innerHTML = FORMULARIO.campos.map(c =>
  '<div class="campo"><b>' + c.rotulo + (c.obrigatorio ? ' <span class="obrig">*</span>' : '') +
  '</b> <span class="tipo">' + c.tipo + (c.opcoes ? ': ' + c.opcoes.join(' / ') : '') + '</span></div>').join('');

async function processar() {
  let respostas;
  try { respostas = JSON.parse(document.getElementById('respostas').value); }
  catch (e) { document.getElementById('placar').textContent = 'JSON das fichas inválido: ' + e.message; return; }
  const r = await fetch('/api/processar', { method:'POST', headers:{'Content-Type':'application/json'},
    body: JSON.stringify({ formulario: FORMULARIO, respostas }) });
  const dados = await r.json();
  if (!r.ok) { document.getElementById('placar').textContent = 'Erro: ' + (dados.erro || r.status); return; }
  const destino = { crm:'g-crm', planilha:'g-crm', revisao:'g-revisao', duplicada:'g-duplicada' };
  for (const id of ['g-crm','g-revisao','g-duplicada'])
    document.querySelector('#' + id + ' .fichas').innerHTML = '';
  dados.fichas.forEach((f, i) => {
    const el = document.createElement('div');
    el.className = 'ficha ' + f.gaveta;
    el.style.animationDelay = (i * 0.12) + 's';
    el.innerHTML = '<b>' + f.resumo + '</b> <span class="mail">' + (f.email_mascarado || '') + '</span>' +
      (f.motivos ? f.motivos.map(m => '<small>↳ ' + m + '</small>').join('') : '');
    document.querySelector('#' + destino[f.gaveta] + ' .fichas').appendChild(el);
  });
  for (const id of ['g-crm','g-revisao','g-duplicada']) {
    const caixa = document.querySelector('#' + id + ' .fichas');
    if (!caixa.children.length) caixa.innerHTML = '<div class="vazia">gaveta vazia por enquanto</div>';
  }
  document.getElementById('c-crm').textContent = dados.crm;
  document.getElementById('c-revisao').textContent = dados.revisao;
  document.getElementById('c-duplicada').textContent = dados.duplicadas;
  document.getElementById('placar').textContent =
    dados.total + ' fichas · ' + dados.planilha + ' linhas de planilha · ' +
    dados.taxa_validas_pct.toFixed(1).replace('.', ',') + '% válidas';
}
document.getElementById('processar').addEventListener('click', processar);
processar();
</script>
</body>
</html>
`
