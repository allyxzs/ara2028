package main

// Page is the trilingual dashboard (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2028 — Smart Traffic Signal Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f8fafc;background:radial-gradient(900px 520px at 8%% -10%%,#c084fc55,transparent),radial-gradient(760px 520px at 108%% 112%%,#c084fc33,transparent),#070b14}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:800;cursor:pointer}
.pill button.on{background:#c084fc;color:#0b0f1a}.brand{padding:8px 12px;font-weight:900;letter-spacing:.04em}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 6px;line-height:1.05}.sub{color:#cbd5e1;max-width:760px;line-height:1.55;font-size:17px}
.layout{display:grid;grid-template-columns:minmax(0,5fr) minmax(0,7fr);gap:18px}.hero{grid-row:span 2}
@media(max-width:820px){.layout{grid-template-columns:1fr}.hero{grid-row:auto;order:0}}
.card{background:rgba(255,255,255,.065);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;min-width:0}
.hero-art{width:100%%;max-width:460px;height:auto}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.kpi{border-radius:20px;padding:16px;background:linear-gradient(150deg,rgba(255,255,255,.1),rgba(255,255,255,.03));border:1px solid #c084fc66;min-width:0}
.kpi b{display:block;font-size:clamp(24px,4vw,38px);color:#c084fc;overflow-wrap:anywhere}.kpi span{color:#cbd5e1;font-size:13px;line-height:1.35;display:block}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:center;padding:14px 16px;border-radius:18px;background:rgba(255,255,255,.055);margin-top:10px}
.row .det{color:#cbd5e1;font-size:14px;flex:1 1 260px;line-height:1.45}
.badge{border-radius:999px;padding:5px 12px;font-weight:800;font-size:13px;background:rgba(255,255,255,.1)}
.badge.good{color:#4ade80}.badge.watch{color:#facc15}.badge.critical{color:#f87171}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;flex:1 1 120px;min-width:90px}.bar i{display:block;height:100%%;background:linear-gradient(90deg,#c084fc,#fff)}
textarea{width:100%%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.22);background:#0a0f1c;color:#f1f5f9;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:900;background:#c084fc;color:#0b0f1a;cursor:pointer;margin:12px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.1);color:#f8fafc}.note{color:#a8b6c8;font-size:14px;line-height:1.6;margin-top:16px}
h2{margin:0 0 14px;font-size:22px}
</style></head><body><div class="wrap">
<header><div class="pill"><span class="brand">ARA 2028</span><span class="brand" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="layout">
<section class="card hero"><svg viewBox="0 0 380 190" class="hero-art" aria-hidden="true"><rect x="34" y="14" width="52" height="162" rx="18" fill="rgba(255,255,255,.08)" stroke="#c084fc"/><circle cx="60" cy="40" r="17" fill="#ef4444" opacity="0.35"/><circle cx="60" cy="86" r="17" fill="#f59e0b" opacity="0.35"/><circle cx="60" cy="132" r="17" fill="#22c55e" opacity="1"/><path d="M110 60 q60 -26 120 0 t120 0" fill="none" stroke="#c084fc" stroke-width="5" opacity="0.95" stroke-linecap="round"/><path d="M110 96 q60 -26 120 0 t120 0" fill="none" stroke="#c084fc" stroke-width="5" opacity="0.7" stroke-linecap="round"/><path d="M110 132 q60 -26 120 0 t120 0" fill="none" stroke="#c084fc" stroke-width="5" opacity="0.44999999999999996" stroke-linecap="round"/></svg></section>
<section class="card"><h2 data-i18n="metrics"></h2><div class="kpis" id="kpis"></div></section>
<section class="card"><h2 data-i18n="items"></h2><div id="rows"></div></section>
</div>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" spellcheck="false"></textarea><br>
<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demo"></button>
<p id="msg" class="note" role="status"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Smart Traffic Signal Lab", "subtitle": "Adaptive green splits and a green wave, tuned intersection by intersection — on your machine only.", "metrics": "Key numbers", "items": "Breakdown", "score": "score", "good": "good", "watch": "watch", "critical": "critical", "tryhint": "Paste JSON like the example file and run it locally — nothing leaves this machine.", "run": "Run scenario", "demo": "Reload demo", "limits": "Honest limits: a local planning lab using a simplified uniform-delay model and flows you supply. It does not control real signals and does not replace traffic engineering studies or the road authority; never change field timings from this alone.", "ok": "Scenario updated.", "err": "Invalid JSON or scenario.", "local": "Local only · 127.0.0.1", "try": "Try your own scenario", "m_intersections": "Intersections", "m_avg_delay_before_s": "Avg delay before (s)", "m_avg_delay_after_s": "Avg delay after (s)", "m_delay_saved_pct": "Delay saved (%)", "m_avg_cycle_s": "Avg cycle (s)"}, "pt": {"title": "Laboratório de Semáforos Inteligentes", "subtitle": "Tempos de verde adaptativos e onda verde, ajustados cruzamento a cruzamento — só na sua máquina.", "metrics": "Números-chave", "items": "Detalhamento", "score": "nota", "good": "bom", "watch": "atenção", "critical": "crítico", "tryhint": "Cole um JSON como o do arquivo de exemplo e rode localmente — nada sai desta máquina.", "run": "Rodar cenário", "demo": "Recarregar demo", "limits": "Limites honestos: laboratório local de planejamento com modelo simplificado de atraso uniforme e fluxos fornecidos por você. Não controla semáforos reais e não substitui estudos de engenharia de tráfego nem o órgão viário; nunca altere tempos em campo só com isto.", "ok": "Cenário atualizado.", "err": "JSON ou cenário inválido.", "local": "Só local · 127.0.0.1", "try": "Teste seu próprio cenário", "m_intersections": "Cruzamentos", "m_avg_delay_before_s": "Atraso médio antes (s)", "m_avg_delay_after_s": "Atraso médio depois (s)", "m_delay_saved_pct": "Atraso economizado (%)", "m_avg_cycle_s": "Ciclo médio (s)"}, "es": {"title": "Laboratorio de Semáforos Inteligentes", "subtitle": "Tiempos de verde adaptativos y onda verde, ajustados cruce a cruce — solo en tu máquina.", "metrics": "Cifras clave", "items": "Detalle", "score": "nota", "good": "bueno", "watch": "atención", "critical": "crítico", "tryhint": "Pega un JSON como el del archivo de ejemplo y ejecútalo localmente — nada sale de esta máquina.", "run": "Ejecutar escenario", "demo": "Recargar demo", "limits": "Límites honestos: laboratorio local de planificación con un modelo simplificado de demora uniforme y flujos que aportas. No controla semáforos reales y no sustituye estudios de ingeniería de tráfico ni a la autoridad vial; nunca cambies tiempos en campo solo con esto.", "ok": "Escenario actualizado.", "err": "JSON o escenario no válido.", "local": "Solo local · 127.0.0.1", "try": "Prueba tu propio escenario", "m_intersections": "Cruces", "m_avg_delay_before_s": "Demora media antes (s)", "m_avg_delay_after_s": "Demora media después (s)", "m_delay_saved_pct": "Demora ahorrada (%)", "m_avg_cycle_s": "Ciclo medio (s)"}};
const DEMO_INPUT={"intersections": [{"name": "Av. Central x Rua 1", "distance_m": 0, "speed_kmh": 40, "cycle_s": 90, "green_ns_s": 30, "ns_flow": 1150, "ew_flow": 620}, {"name": "Av. Central x Rua 4", "distance_m": 420, "speed_kmh": 40, "cycle_s": 90, "green_ns_s": 45, "ns_flow": 980, "ew_flow": 540}, {"name": "Av. Central x Rua 7", "distance_m": 860, "speed_kmh": 36, "cycle_s": 80, "green_ns_s": 25, "ns_flow": 1050, "ew_flow": 600}, {"name": "Av. Central x Rua 10", "distance_m": 1300, "speed_kmh": 40, "cycle_s": 100, "green_ns_s": 60, "ns_flow": 1320, "ew_flow": 410}]};
let lang=localStorage.getItem("ara2028-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c];});}
function fmt(v){return (typeof v==="number")?(Math.round(v*100)/100).toString():String(v);}
function render(){if(!data)return;const t=I18N[lang];
 document.getElementById("kpis").innerHTML=Object.keys(data.metrics).map(function(k){
  return '<div class="kpi"><b>'+esc(fmt(data.metrics[k]))+'</b><span>'+esc(t["m_"+k]||k)+'</span></div>';}).join("");
 document.getElementById("rows").innerHTML=data.items.map(function(it){
  const sc=Math.max(0,Math.min(100,it.score));
  return '<div class="row"><strong>'+esc(it.name)+'</strong><span class="badge '+esc(it.status)+'">'+esc(t[it.status]||it.status)+' · '+t.score+' '+fmt(it.score)+'</span><span class="bar"><i style="width:'+sc+'%"></i></span><span class="det">'+esc(it.detail)+'</span></div>';}).join("");}
function apply(){document.documentElement.lang=(lang==="pt"?"pt-BR":lang);
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n]||"";});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 render();}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara2028-lang",lang);apply();};});
function loadDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});}
document.getElementById("demoBtn").onclick=loadDemo;
document.getElementById("run").onclick=function(){
 fetch("/api/tune",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value})
 .then(function(r){if(!r.ok)throw new Error("bad");return r.json();})
 .then(function(d){data=d;render();document.getElementById("msg").textContent=I18N[lang].ok;})
 .catch(function(){document.getElementById("msg").textContent=I18N[lang].err;});};
document.getElementById("input").value=JSON.stringify(DEMO_INPUT,null,2);
apply();loadDemo();
</script></body></html>
`
