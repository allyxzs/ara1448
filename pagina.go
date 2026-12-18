package main

// Trilingual page (EN default / PT / ES), crater relief map.
const pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1448 — Moon Crater Atlas</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:#0a0a0c;color:#f4f4f5}
.wrap{max-width:1180px;margin:0 auto;padding:28px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:16px;justify-content:space-between;align-items:flex-start}
h1{font-size:clamp(30px,5vw,52px);margin:4px 0}.tag{color:#b6b6c0;max-width:640px}
.kicker{color:#d4d4d8;font-weight:700;letter-spacing:.14em}
.langs{display:flex;gap:8px}.langs button{border:1px solid #3f3f46;background:#18181b;color:#e4e4e7;border-radius:999px;padding:9px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:#e4e4e7;color:#18181b}
.grid{display:grid;grid-template-columns:minmax(300px,560px) 1fr;gap:22px;margin-top:24px}
@media(max-width:820px){.grid{grid-template-columns:1fr}}
.panel{background:linear-gradient(160deg,rgba(212,212,216,.10),rgba(24,24,27,.95));border:1px solid #3f3f46;border-radius:26px;padding:24px;backdrop-filter:blur(8px)}
.moon{position:relative;width:min(100%,520px);aspect-ratio:1;margin:0 auto;border-radius:50%;
background:radial-gradient(circle at 36% 32%,#5b5b66,#33333c 58%,#1d1d23);border:2px solid #a1a1aa;overflow:hidden}
.feat{position:absolute;transform:translate(-50%,-50%);border-radius:50%;border:2px solid rgba(228,228,231,.75);
background:radial-gradient(circle,rgba(10,10,12,.72) 42%,rgba(212,212,216,.20) 72%,transparent)}
.feat.mare{border-color:rgba(161,161,170,.28);background:rgba(12,12,16,.45)}
.feat.hot{border-color:#fff;box-shadow:0 0 0 3px rgba(255,255,255,.35),0 0 22px rgba(255,255,255,.45)}
.controls{display:flex;flex-wrap:wrap;gap:16px;align-items:center;margin-bottom:16px}
.controls label{color:#b6b6c0;font-weight:650}input[type=range]{accent-color:#e4e4e7}
.pills{display:flex;gap:8px;flex-wrap:wrap}.pills button{border:1px solid #3f3f46;background:#18181b;color:#e4e4e7;border-radius:999px;padding:8px 15px;cursor:pointer;font-weight:700}
.pills button.on{background:#e4e4e7;color:#18181b}
.big{font-size:40px;font-weight:800}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px;margin:16px 0}
.stat{background:#131316;border:1px solid #3f3f46;border-radius:18px;padding:14px}.stat b{display:block;font-size:26px}
.stat span{color:#a8a8b4;font-size:13px}
ul{list-style:none;padding:0;margin:0;max-height:430px;overflow:auto}
li{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between;padding:11px 4px;border-bottom:1px solid #2c2c33}
li .meta{color:#a8a8b4}.note{color:#9d9daa;font-size:14px;margin-top:16px}
</style></head><body><div class="wrap">
<header><div><div class="kicker">ARA 1448 · 127.0.0.1:14480</div>
<h1 data-i18n="title"></h1><p class="tag" data-i18n="tagline"></p></div>
<nav class="langs"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<div class="grid">
<section class="panel"><div class="moon" id="moon"></div><p class="note" data-i18n="mapNote"></p></section>
<section class="panel">
<div class="controls">
<label><span data-i18n="minDiam"></span> <b id="minVal">0 km</b><br><input type="range" id="minD" min="0" max="250" step="10" value="0"></label>
<label><span data-i18n="phaseAge"></span> <b id="ageVal">9 d</b><br><input type="range" id="age" min="0" max="29" step="1" value="9"></label>
<div class="pills" id="hemi">
<button data-h="all" class="on" data-i18n="all"></button><button data-h="north" data-i18n="north"></button><button data-h="south" data-i18n="south"></button>
</div></div>
<div class="stats" id="stats"></div>
<ul id="list"></ul>
<p class="note" data-i18n="limits"></p></section></div>
</div><script>
const I18N={
"en":{"title":"Moon Crater Atlas","tagline":"A relief atlas of the Moon great craters and maria: filter, sort and check tonight terminator.","mapNote":"Near side of the Moon. Bright rings sit near the terminator, where relief shadows are longest.","minDiam":"Minimum diameter","phaseAge":"Moon phase age","all":"All","north":"North","south":"South","features":"Features","craters":"Craters","maria":"Maria","largest":"Largest","phase":"Phase","illuminated":"Illuminated","terminator":"Terminator lon","nearTerm":"Near terminator","diameter":"diameter","depth":"depth","limits":"Rounded published values; the terminator is a simple geometric estimate without libration. Cross-check observing plans with a current almanac."},
"pt":{"title":"Atlas de Crateras da Lua","tagline":"Um atlas em relevo das grandes crateras e mares da Lua: filtre, ordene e confira o terminador de hoje.","mapNote":"Lado visível da Lua. Anéis brilhantes ficam perto do terminador, onde as sombras do relevo são mais longas.","minDiam":"Diâmetro mínimo","phaseAge":"Idade da fase da Lua","all":"Tudo","north":"Norte","south":"Sul","features":"Formações","craters":"Crateras","maria":"Mares","largest":"Maior","phase":"Fase","illuminated":"Iluminada","terminator":"Lon. do terminador","nearTerm":"Perto do terminador","diameter":"diâmetro","depth":"profundidade","limits":"Valores publicados arredondados; o terminador é uma estimativa geométrica simples, sem libração. Confira planos de observação num almanaque atual."},
"es":{"title":"Atlas de Cráteres de la Luna","tagline":"Un atlas en relieve de los grandes cráteres y mares de la Luna: filtra, ordena y revisa el terminador de hoy.","mapNote":"Lado visible de la Luna. Los anillos brillantes están cerca del terminador, donde las sombras del relieve son más largas.","minDiam":"Diámetro mínimo","phaseAge":"Edad de la fase lunar","all":"Todo","north":"Norte","south":"Sur","features":"Formaciones","craters":"Cráteres","maria":"Mares","largest":"Mayor","phase":"Fase","illuminated":"Iluminada","terminator":"Lon. del terminador","nearTerm":"Cerca del terminador","diameter":"diámetro","depth":"profundidad","limits":"Valores publicados redondeados; el terminador es una estimación geométrica simple, sin libración. Contrasta los planes de observación con un almanaque actual."}};
let lang=localStorage.getItem("ara1448-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, hemi="all";
const t=k=>I18N[lang][k]||k;
function applyLang(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
 document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 localStorage.setItem("ara1448-lang",lang); if(data)render();}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;applyLang();});
function render(){const moon=document.getElementById("moon");moon.innerHTML="";
 const hot=new Set(data.near_terminator);
 data.features.forEach(f=>{const d=document.createElement("div");
  d.className="feat"+(f.type==="mare"?" mare":"")+(hot.has(f.name)?" hot":"");
  const size=Math.max(2.5,Math.min(46,f.diameter_km/3474*100*1.55));
  d.style.width=size+"%";d.style.height=size+"%";
  d.style.left=((f.lon+90)/180*100)+"%";d.style.top=((90-f.lat)/180*100)+"%";
  d.title=f.name+" · "+f.diameter_km+" km";moon.appendChild(d);});
 document.getElementById("stats").innerHTML=
  [[t("features"),data.count],[t("craters"),data.craters],[t("maria"),data.maria],
   [t("largest"),data.largest||"—"],[t("phase"),data.phase_name],
   [t("illuminated"),data.illuminated_pct+"%"],[t("terminator"),data.terminator_lon+"°"]]
  .map(([k,v])=>'<div class="stat"><span>'+k+'</span><b>'+v+'</b></div>').join("");
 document.getElementById("list").innerHTML=data.features.map(f=>
  '<li><span><b>'+f.name+'</b> <span class="meta">'+f.type+' · '+f.age+'</span></span>'
  +'<span class="meta">'+t("diameter")+' '+f.diameter_km+' km'+(f.depth_km?" · "+t("depth")+" "+f.depth_km+" km":"")+' · '+f.lat+'°, '+f.lon+'°</span></li>').join("")
  +(data.near_terminator.length?'<li><span><b>'+t("nearTerm")+'</b></span><span class="meta">'+data.near_terminator.join(", ")+'</span></li>':"");}
async function load(){const q={min_diameter_km:+document.getElementById("minD").value,
  hemisphere:hemi,type:"all",phase_age_days:+document.getElementById("age").value};
 document.getElementById("minVal").textContent=q.min_diameter_km+" km";
 document.getElementById("ageVal").textContent=q.phase_age_days+" d";
 const r=await fetch("/api/atlas",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(q)});
 data=await r.json();render();}
document.getElementById("minD").oninput=load;
document.getElementById("age").oninput=load;
document.querySelectorAll("#hemi button").forEach(b=>b.onclick=()=>{hemi=b.dataset.h;
 document.querySelectorAll("#hemi button").forEach(x=>x.classList.toggle("on",x===b));load();});
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;applyLang();});
applyLang();
</script></body></html>
`
