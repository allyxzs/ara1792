package main

const Page = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1792 — Fan Chant and Culture Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(1000px 500px at 80% -10%,#fbbf2433,transparent),#0b1020;color:#e5e7eb}
.wrap{max-width:1080px;margin:0 auto;padding:24px 16px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,4vw,42px);margin:4px 0}.slogan{color:#fbbf24;font-size:18px;margin:2px 0}
.sub{color:#94a3b8}.pill{background:#ffffff14;border:1px solid #ffffff2a;border-radius:999px;padding:6px 14px;color:#cbd5e1}
.langs button{background:#ffffff10;color:#e5e7eb;border:1px solid #ffffff2e;border-radius:999px;padding:7px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#fbbf24;color:#0b1020;border-color:#fbbf24}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:18px;margin-top:20px}
.card{background:linear-gradient(160deg,#ffffff14,#ffffff07);border:1px solid #ffffff22;border-radius:22px;padding:20px;backdrop-filter:blur(8px)}
.big{font-size:52px;font-weight:800;color:#fbbf24;line-height:1}
textarea{width:100%;min-height:210px;background:#0f172acc;color:#e5e7eb;border:1px solid #ffffff2a;border-radius:14px;padding:12px;font-family:ui-monospace,monospace}
.btn{background:#fbbf24;color:#0b1020;border:0;border-radius:999px;padding:11px 22px;font-weight:800;cursor:pointer;margin:10px 8px 0 0}
.btn.ghost{background:#ffffff12;color:#e5e7eb;border:1px solid #ffffff2e}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:10px 0;border-bottom:1px solid #ffffff14}
.bar{height:9px;background:#ffffff18;border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#fbbf24,#ffffff88)}
footer{color:#94a3b8;margin-top:26px}svg{width:100%;height:auto}
</style></head><body><div class="wrap">
<header><div><span class="pill">ARA 1792 · terrace banner wall</span><h1 data-i="title"></h1>
<p class="slogan" data-i="slogan"></p><p class="sub" data-i="sub"></p></div>
<nav class="langs"><button data-lang="en">EN</button> <button data-lang="pt">PT</button> <button data-lang="es">ES</button></nav></header>
<section class="card"><h2 data-i="hero"></h2><svg viewBox="0 0 640 360" role="img"><rect x="50" y="60" width="540" height="70" rx="10" fill="#fbbf24" opacity=".85"/><rect x="80" y="150" width="480" height="60" rx="10" fill="none" stroke="#fbbf24" stroke-width="4"/><rect x="110" y="228" width="420" height="52" rx="10" fill="#fbbf24" opacity=".45"/><text x="320" y="108" fill="#111827" font-size="34" font-weight="800" text-anchor="middle">ALLEZ · VAMOS · BORA</text><text x="320" y="190" fill="#e5e7eb" font-size="24" text-anchor="middle">EST. 1924 — NORTH END</text></svg></section>
<div class="grid">
<section class="card"><h2 data-i="input"></h2><textarea id="inp">{
 &quot;items&quot;: [
  {
   &quot;name&quot;: &quot;Opening roar&quot;,
   &quot;energy&quot;: 10,
   &quot;singalong&quot;: 9,
   &quot;lines&quot;: 4,
   &quot;bpm&quot;: 132
  },
  {
   &quot;name&quot;: &quot;Scarf sway&quot;,
   &quot;energy&quot;: 6,
   &quot;singalong&quot;: 10,
   &quot;lines&quot;: 6,
   &quot;bpm&quot;: 84
  },
  {
   &quot;name&quot;: &quot;Derby classic&quot;,
   &quot;energy&quot;: 9,
   &quot;singalong&quot;: 8,
   &quot;lines&quot;: 12,
   &quot;bpm&quot;: 118
  },
  {
   &quot;name&quot;: &quot;Last-minute push&quot;,
   &quot;energy&quot;: 10,
   &quot;singalong&quot;: 7,
   &quot;lines&quot;: 3,
   &quot;bpm&quot;: 145
  }
 ]
}</textarea>
<button class="btn" id="run" data-i="run"></button><button class="btn ghost" id="demo" data-i="demo"></button></section>
<section class="card"><h2 data-i="results"></h2><div id="out"></div></section>
</div><footer data-i="footer"></footer></div>
<script>
var I18N={"en": {"sub": "Local and private · 127.0.0.1 only", "demo": "Load demo", "run": "Run plan", "input": "Items (JSON)", "results": "Results", "score": "Score", "average": "Average", "best": "Best", "items": "Items", "empty": "Run the demo or paste your JSON.", "footer": "Zero dependencies · no network · your data stays on this machine", "hero": "At a glance", "title": "Fan Chant and Culture Notebook", "slogan": "Keep the terrace singing, in order."}, "pt": {"sub": "Local e privado · só 127.0.0.1", "demo": "Carregar demo", "run": "Executar plano", "input": "Itens (JSON)", "results": "Resultados", "score": "Nota", "average": "Média", "best": "Melhor", "items": "Itens", "empty": "Execute a demo ou cole seu JSON.", "footer": "Zero dependências · sem rede · seus dados ficam nesta máquina", "hero": "Resumo visual", "title": "Caderno de Cantos e Cultura da Torcida", "slogan": "Mantenha a arquibancada cantando, em ordem."}, "es": {"sub": "Local y privado · solo 127.0.0.1", "demo": "Cargar demo", "run": "Ejecutar plan", "input": "Elementos (JSON)", "results": "Resultados", "score": "Nota", "average": "Media", "best": "Mejor", "items": "Elementos", "empty": "Ejecuta la demo o pega tu JSON.", "footer": "Cero dependencias · sin red · tus datos quedan en esta máquina", "hero": "Resumen visual", "title": "Cuaderno de Cánticos y Cultura de la Hinchada", "slogan": "Mantén la grada cantando, en orden."}};
var lang=localStorage.getItem('ara1792-lang')||'en'; if(!I18N[lang]) lang='en';
function apply(l){lang=l;localStorage.setItem('ara1792-lang',l);document.documentElement.lang=l;
 document.querySelectorAll('[data-i]').forEach(function(e){e.textContent=I18N[l][e.getAttribute('data-i')]||'';});
 document.querySelectorAll('[data-lang]').forEach(function(b){b.className=b.getAttribute('data-lang')===l?'on':'';});
 if(!window._done) document.getElementById('out').textContent=I18N[l].empty;}
document.querySelectorAll('[data-lang]').forEach(function(b){b.onclick=function(){apply(b.getAttribute('data-lang'));};});
function render(d){window._done=true;var t=I18N[lang];var h='<div class="big">'+d.average+'</div><p>'+t.average+' · '+t.items+': '+d.count+' · '+t.best+': <b>'+d.best+'</b></p>';
 d.items.forEach(function(r){h+='<div class="row"><span>'+r.name+'</span><b>'+r.score+'</b></div><div class="bar"><i style="width:'+r.score+'%"></i></div><p class="sub">'+t.score+' · '+r.verdict+'</p>';});
 document.getElementById('out').innerHTML=h;}
document.getElementById('demo').onclick=function(){fetch('/api/demo').then(function(r){return r.json();}).then(render);};
document.getElementById('run').onclick=function(){fetch('/api/notebook',{method:'POST',headers:{'Content-Type':'application/json'},body:document.getElementById('inp').value}).then(function(r){return r.json();}).then(function(d){if(d.error){document.getElementById('out').textContent=d.error;}else render(d);});};
apply(lang);
</script></body></html>`
