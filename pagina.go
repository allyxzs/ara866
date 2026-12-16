package main

// PaginaHTML é o palco de foley: assoalho de tábuas, portinhas em
// miniatura, caixas de areia/cascalho e a folha de cues pregada na parede.
const PaginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 866 · Foley Studio — palco de ruídos</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;font-family:Georgia,'Times New Roman',serif;color:#3a2a18;
    background:repeating-linear-gradient(90deg,#4a3421 0 92px,#42301e 92px 96px,#503a25 96px 188px,#42301e 188px 192px)}
  .palco{max-width:1040px;margin:0 auto;padding:24px 20px 40px}
  header{display:flex;justify-content:space-between;align-items:baseline;gap:12px;flex-wrap:wrap}
  h1{color:#f0dfc2;margin:0;font-size:30px;text-shadow:0 2px 0 #241a12}
  h1 b{color:#d9a441}
  .placa{color:#e8d5ae;border:2px solid #8a6a3b;border-radius:4px;padding:3px 10px;
    background:#38281a;font-size:13px}
  p.sub{color:#e8d5ae;max-width:760px}
  .cenario{display:grid;grid-template-columns:150px 1fr 150px;gap:16px;align-items:end;margin:18px 0}
  .portinha{background:linear-gradient(#7a5636,#65452a);border:4px solid #38281a;border-radius:6px 6px 0 0;
    height:190px;position:relative;box-shadow:inset 0 0 0 6px #00000022}
  .portinha::before,.portinha::after{content:"";position:absolute;left:16px;right:16px;height:64px;
    border:3px solid #4a3421;border-radius:4px}
  .portinha::before{top:16px}.portinha::after{bottom:16px}
  .macaneta{position:absolute;right:12px;top:92px;width:14px;height:14px;border-radius:50%;
    background:#d9a441;border:2px solid #8a6a3b}
  .caixas{display:grid;grid-template-columns:1fr 1fr 1fr;gap:14px}
  .caixa{border:5px solid #5d4128;border-radius:4px;height:104px;position:relative;
    box-shadow:inset 0 -14px 0 #00000033}
  .caixa span{position:absolute;left:0;right:0;bottom:-30px;text-align:center;color:#e8d5ae;font-size:13px}
  .areia{background:radial-gradient(circle at 20% 30%,#e6cf9e 2px,transparent 3px),
    radial-gradient(circle at 70% 60%,#d9bc7e 2px,transparent 3px),#cdb07c;background-size:26px 22px,34px 28px,auto}
  .cascalho{background:radial-gradient(circle at 30% 40%,#9a958c 5px,transparent 7px),
    radial-gradient(circle at 75% 25%,#7d786f 6px,transparent 8px),
    radial-gradient(circle at 55% 75%,#b0aa9f 5px,transparent 7px),#8d877d;background-size:44px 36px,58px 42px,50px 40px,auto}
  .tabuas{background:repeating-linear-gradient(0deg,#8a6238 0 22px,#75522e 22px 26px)}
  .folha{background:#f6ecd4;border-radius:3px;padding:20px 24px;margin-top:44px;
    box-shadow:0 10px 26px #00000066;transform:rotate(-.3deg)}
  .folha h2{margin:0 0 6px;font-size:21px}
  textarea{width:100%;min-height:150px;font-family:ui-monospace,Menlo,monospace;font-size:13px;
    background:#fffaf0;border:1px solid #c9ab7c;border-radius:4px;padding:10px;color:#3a2a18}
  button{font:inherit;cursor:pointer;background:#8a5a24;color:#fff6e3;border:2px solid #65420f;
    border-radius:6px;padding:10px 18px;margin-top:10px}
  button:hover{background:#a06a2c}
  .erro{color:#a02c1c;min-height:20px}
  table{border-collapse:collapse;width:100%;font-size:14px;margin-top:8px}
  th,td{border-bottom:1px dashed #c9ab7c;padding:7px 8px;text-align:left;vertical-align:top}
  th{font-variant:small-caps;letter-spacing:1px;color:#7a5a2e}
  .num{font-family:ui-monospace,monospace;font-weight:bold;color:#8a5a24;white-space:nowrap}
  .materiais{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}
  .chip{background:#eeddB8;border:1px solid #c9ab7c;border-radius:20px;padding:4px 12px;font-size:13px}
  .aviso{color:#a02c1c}
  footer{color:#c9ab7c;font-size:13px;margin-top:20px}
  @media(max-width:760px){.cenario{grid-template-columns:90px 1fr 90px}.caixas{grid-template-columns:1fr}}
</style></head><body>
<div class="palco">
  <header><h1>ARA 866 · <b>Foley Studio</b></h1>
    <span class="placa">PALCO DE RUÍDOS · 127.0.0.1:8660 · sem nuvem</span></header>
  <p class="sub">Passos, portas e mundos inteiros feitos com tralha de casa.
  Descreva as cenas e os ruídos; o palco devolve a cue sheet numerada, o objeto
  substituto de cada som e a lista do que separar na bancada.</p>

  <div class="cenario" aria-hidden="true">
    <div class="portinha"><div class="macaneta"></div></div>
    <div class="caixas">
      <div class="caixa areia"><span>caixa de areia</span></div>
      <div class="caixa cascalho"><span>caixa de cascalho</span></div>
      <div class="caixa tabuas"><span>tábuas que rangem</span></div>
    </div>
    <div class="portinha"><div class="macaneta"></div></div>
  </div>

  <section class="folha">
    <h2>Folha de cues</h2>
    <p>Edite o projeto (JSON) e monte a folha. Intensidade de 1 (sussurro) a 5 (estrondo).</p>
    <textarea id="projeto" spellcheck="false"></textarea>
    <button id="montar">Montar cue sheet</button>
    <p class="erro" id="erro"></p>
    <div id="resultado"></div>
  </section>
  <footer>CLI: <code>ara866 cuesheet exemplo/cena-demo.json</code> · <code>ara866 catalogo</code> ·
  API: GET /api/health · GET /api/demo · GET /api/catalogo · POST /api/cuesheet</footer>
</div>
<script>
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"]/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));
const tempo = s => Math.floor(s/60) + ":" + (s%60).toFixed(1).padStart(4,"0");
fetch("/api/demo-projeto").then(r=>r.json()).then(d=>{
  $("projeto").value = JSON.stringify(d, null, 2);
  montar();
});
async function montar(){
  $("erro").textContent = "";
  let corpo;
  try { corpo = JSON.parse($("projeto").value); }
  catch(e){ $("erro").textContent = "JSON inválido: " + e.message; return; }
  const r = await fetch("/api/cuesheet", {method:"POST",
    headers:{"content-type":"application/json"}, body:JSON.stringify(corpo)});
  const d = await r.json();
  if(!d.ok){ $("erro").textContent = d.erro; return; }
  let h = "<h2>" + esc(d.titulo) + "</h2><p>" + d.total_cues + " cues · filme de " +
    tempo(d.duracao_total_s) + " · sessão estimada de " +
    Math.ceil(d.sessao_estimada_s/60) + " min (3 takes por cue)</p>";
  for(const cena of d.cenas){
    h += "<h3>Cena: " + esc(cena.nome) + " (" + tempo(cena.inicio_s) + "–" + tempo(cena.fim_s) + ")</h3>";
    h += "<table><tr><th>cue</th><th>tempo</th><th>ruído</th><th>objeto substituto</th><th>gesto</th><th>mic</th></tr>";
    for(const c of cena.cues)
      h += "<tr><td class='num'>" + c.numero + "</td><td>" + tempo(c.tempo_abs_s) + "</td><td>" +
        esc(c.acao) + " <em>(" + esc(c.rotulo_forca) + ")</em>" +
        (c.detalhe ? "<br><small>" + esc(c.detalhe) + "</small>" : "") + "</td><td>" +
        esc(c.objeto_substituto) + "</td><td>" + esc(c.como_gravar) + "</td><td>" + c.mic_cm + " cm</td></tr>";
    h += "</table>";
  }
  h += "<h3>Separar na bancada</h3><div class='materiais'>" +
    d.materiais.map(m=>"<span class='chip'>" + esc(m.material) + " ×" + m.usos + "</span>").join("") + "</div>";
  for(const a of d.avisos) h += "<p class='aviso'>! " + esc(a) + "</p>";
  h += "<h3>Gravação caseira guiada</h3><ol>" +
    d.passos_gravacao.map(p=>"<li>" + esc(p) + "</li>").join("") + "</ol>";
  $("resultado").innerHTML = h;
}
$("montar").addEventListener("click", montar);
</script></body></html>
`
