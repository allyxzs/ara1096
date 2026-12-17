package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1096 — Urban Agriculture Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#2a4d12,transparent),radial-gradient(820px 520px at 112% 112%,#173a1e,transparent),#070f05;color:#f2ffe0}
.wrap{max-width:1220px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(182,243,76,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dff2c4;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#b6f34c,#7ee787);color:#16290a}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;line-height:1.05}.sub{color:#bcd69b;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(290px,380px) 1fr;gap:18px;margin-top:22px;align-items:start}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(182,243,76,.22);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4)}
.ctl{margin:18px 0}.ctl label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;font-weight:700}
.ctl label output{color:#b6f34c;font-size:22px}
input[type=range]{width:100%;accent-color:#b6f34c;height:34px}
.seg{display:flex;flex-wrap:wrap;gap:8px;margin-top:10px}
.seg button{flex:1 1 auto;border:1px solid rgba(182,243,76,.35);border-radius:999px;padding:11px 12px;background:rgba(255,255,255,.05);color:#e8f7d2;font-weight:800;cursor:pointer}
.seg button.on{background:linear-gradient(90deg,#b6f34c,#7ee787);color:#16290a;border-color:transparent}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:rgba(255,255,255,.1);color:#f2ffe0;cursor:pointer;margin-top:8px;border:1px solid rgba(182,243,76,.4)}
.hero{display:flex;flex-wrap:wrap;gap:22px;align-items:center}
.ring{width:168px;height:168px;border-radius:50%;flex:none;display:grid;place-items:center;background:conic-gradient(#b6f34c calc(var(--p)*1%),rgba(255,255,255,.1) 0)}
.ring>div{width:128px;height:128px;border-radius:50%;background:#0c1a07;display:grid;place-items:center;text-align:center}
.ring b{font-size:48px;line-height:1}.ring span{color:#a8c98a;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.hero h2{font-size:clamp(28px,4vw,44px);margin:0 0 6px}.hero p{color:#cdeeb0;line-height:1.55;margin:6px 0;max-width:520px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(182,243,76,.2);border-radius:20px;padding:16px}
.kpi b{font-size:30px;display:block;color:#b6f34c}.kpi span{color:#a8c98a;font-size:13px;text-transform:uppercase;letter-spacing:.07em}
.crops{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:14px;margin-top:14px}
.crop{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.13);border-radius:22px;padding:17px}
.crop.top{border-color:#b6f34c;box-shadow:0 0 0 1px #b6f34c,0 14px 34px rgba(0,0,0,.35)}
.crop h3{margin:0 0 4px;font-size:20px}.score{font-size:38px;font-weight:850;color:#b6f34c;line-height:1}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden;margin:10px 0}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#7ee787,#b6f34c);border-radius:99px;transition:width .5s}
.meta{color:#bcd69b;font-size:14px;line-height:1.65}.tip{color:#e8f7d2;font-size:14px;line-height:1.5}
.chips{display:flex;flex-wrap:wrap;gap:6px;margin-top:10px}
.chip{font-size:12px;font-weight:700;border-radius:999px;padding:5px 10px;background:rgba(182,243,76,.14);color:#dff2c4;border:1px solid rgba(182,243,76,.3)}
.note{color:#9dbd7e;font-size:14px;line-height:1.55;margin-top:18px}
.sunrow{font-size:20px;letter-spacing:3px;color:#b6f34c}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1096 · 🌱</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="profile"></h2><p class="note" data-i18n="hint" style="margin-top:0"></p>
<div class="ctl"><label><span data-i18n="sun"></span><output id="o-sun"></output></label>
<div class="sunrow" id="sunrow">☀☀☀☀☀☀</div>
<input type="range" id="in-sun" min="0" max="12" step="0.5" value="6"></div>
<div class="ctl"><label><span data-i18n="space"></span><output id="o-space"></output></label>
<input type="range" id="in-space" min="0.2" max="20" step="0.2" value="2.4"></div>
<div class="ctl"><label><span data-i18n="container"></span></label>
<div class="seg" id="seg-container"><button data-v="pot" data-i18n="pot"></button><button data-v="bed" data-i18n="bed"></button></div></div>
<div class="ctl"><label><span data-i18n="water"></span><output id="o-water"></output></label>
<input type="range" id="in-water" min="0" max="40" step="0.5" value="6"></div>
<div class="ctl"><label><span data-i18n="experience"></span></label>
<div class="seg" id="seg-exp"><button data-v="beginner" data-i18n="beginner"></button><button data-v="intermediate" data-i18n="intermediate"></button><button data-v="advanced" data-i18n="advanced"></button></div></div>
<button class="btn" id="reset" data-i18n="demo_btn"></button>
<p id="msg" class="note"></p></section>
<div>
<section class="card hero"><div class="ring" id="ring" style="--p:0"><div><div><b id="best-score">–</b><br><span data-i18n="bestscore"></span></div></div></div>
<div><span class="chip" data-i18n="best"></span><h2 id="best-name">–</h2><p id="best-tip"></p><p class="meta" id="best-meta"></p></div></section>
<div class="kpis">
<div class="kpi"><span data-i18n="excellent"></span><b id="k-exc">–</b></div>
<div class="kpi"><span data-i18n="crops"></span><b id="k-crops">–</b></div>
<div class="kpi"><span data-i18n="planwater"></span><b id="k-water">–</b></div>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="ranking"></h2><div class="crops" id="crops"></div></section>
</div></div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Urban Agriculture Guide",subtitle:"Tell the guide about your sun, space, pots or beds, water and experience — it ranks twelve city crops for your exact corner, with scores, plant counts and practical tips. Local and private.",profile:"Your growing profile",hint:"Move the controls: the ranking updates instantly, on this machine only.",sun:"Sun hours per day",space:"Space (m²)",container:"Where will it grow?",pot:"🪴 Pots",bed:"🌿 Garden bed",water:"Water budget (L/day)",experience:"Experience",beginner:"Beginner",intermediate:"Intermediate",advanced:"Advanced",demo_btn:"Back to the demo balcony",best:"Best match for you",bestscore:"score / 100",excellent:"Excellent matches",crops:"Crops in catalog",planwater:"Top-3 plan water L/day",ranking:"Crop ranking for your profile",cycle:"cycle",days:"days",plants:"suggested plants",perday:"L/day each",sunneed:"ideal sun",tip:"Tip",limits:"Honest limits: a practical planning guide with illustrative catalog values. It does not replace an agronomist, a local extension service or official guidance — soil, pests, climate and local rules always have the last word. Demo data is fictional, fixed at 2026-12-17.",ok:"Ranking updated.",err:"Could not compute — check the profile.",v_excellent:"excellent",v_good:"good",v_possible:"possible",v_hard:"hard here",a_more_sun:"needs more sun",a_sun_ok:"sun is enough, not ideal",a_more_space:"needs more space",a_more_water:"water budget too low",a_water_limits:"water limits plant count",a_needs_bed:"needs a bed, not a pot",a_needs_pot:"keep it in its own pot",a_skill_stretch:"a stretch for your level",a_go_ahead:"go ahead"},
pt:{title:"Guia de Agricultura Urbana",subtitle:"Conte ao guia seu sol, espaço, vasos ou canteiro, água e experiência — ele classifica doze culturas urbanas para o seu cantinho exato, com notas, quantidade de plantas e dicas práticas. Local e privado.",profile:"Seu perfil de cultivo",hint:"Mexa nos controles: o ranking atualiza na hora, só nesta máquina.",sun:"Horas de sol por dia",space:"Espaço (m²)",container:"Onde vai crescer?",pot:"🪴 Vasos",bed:"🌿 Canteiro",water:"Água disponível (L/dia)",experience:"Experiência",beginner:"Iniciante",intermediate:"Intermediário",advanced:"Avançado",demo_btn:"Voltar à varanda da demo",best:"Melhor escolha para você",bestscore:"nota / 100",excellent:"Escolhas excelentes",crops:"Culturas no catálogo",planwater:"Água do plano top-3 L/dia",ranking:"Ranking de culturas para seu perfil",cycle:"ciclo",days:"dias",plants:"plantas sugeridas",perday:"L/dia cada",sunneed:"sol ideal",tip:"Dica",limits:"Limites honestos: guia prático de planejamento com valores ilustrativos de catálogo. Não substitui agrônomo, assistência técnica local nem orientação oficial — solo, pragas, clima e regras locais têm sempre a última palavra. Dados da demo são fictícios, fixos em 2026-12-17.",ok:"Ranking atualizado.",err:"Não deu para calcular — confira o perfil.",v_excellent:"excelente",v_good:"boa",v_possible:"possível",v_hard:"difícil aqui",a_more_sun:"precisa de mais sol",a_sun_ok:"sol suficiente, não ideal",a_more_space:"precisa de mais espaço",a_more_water:"água disponível baixa demais",a_water_limits:"a água limita as plantas",a_needs_bed:"precisa de canteiro, não vaso",a_needs_pot:"mantenha em vaso próprio",a_skill_stretch:"desafio para seu nível",a_go_ahead:"pode plantar"},
es:{title:"Guía de Agricultura Urbana",subtitle:"Cuéntale a la guía tu sol, espacio, macetas o bancal, agua y experiencia: clasifica doce cultivos urbanos para tu rincón exacto, con puntuaciones, cantidad de plantas y consejos prácticos. Local y privado.",profile:"Tu perfil de cultivo",hint:"Mueve los controles: la clasificación se actualiza al instante, solo en esta máquina.",sun:"Horas de sol al día",space:"Espacio (m²)",container:"¿Dónde crecerá?",pot:"🪴 Macetas",bed:"🌿 Bancal",water:"Agua disponible (L/día)",experience:"Experiencia",beginner:"Principiante",intermediate:"Intermedio",advanced:"Avanzado",demo_btn:"Volver al balcón de la demo",best:"Mejor opción para ti",bestscore:"puntuación / 100",excellent:"Opciones excelentes",crops:"Cultivos en el catálogo",planwater:"Agua del plan top-3 L/día",ranking:"Clasificación de cultivos para tu perfil",cycle:"ciclo",days:"días",plants:"plantas sugeridas",perday:"L/día cada una",sunneed:"sol ideal",tip:"Consejo",limits:"Límites honestos: guía práctica de planificación con valores ilustrativos de catálogo. No sustituye a un agrónomo, a la asistencia técnica local ni a la orientación oficial: el suelo, las plagas, el clima y las normas locales tienen siempre la última palabra. Los datos de la demo son ficticios, fijos al 2026-12-17.",ok:"Clasificación actualizada.",err:"No se pudo calcular: revisa el perfil.",v_excellent:"excelente",v_good:"buena",v_possible:"posible",v_hard:"difícil aquí",a_more_sun:"necesita más sol",a_sun_ok:"sol suficiente, no ideal",a_more_space:"necesita más espacio",a_more_water:"agua disponible demasiado baja",a_water_limits:"el agua limita las plantas",a_needs_bed:"necesita bancal, no maceta",a_needs_pot:"déjala en su propia maceta",a_skill_stretch:"un reto para tu nivel",a_go_ahead:"a plantar"}};
let lang=localStorage.getItem("ara1096-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const prof=JSON.parse("{\"sun_hours\":6,\"space_m2\":2.4,\"container\":\"pot\",\"water_l_per_day\":6,\"experience\":\"beginner\"}");
function name(c){return lang==="pt"?c.name_pt:lang==="es"?c.name_es:c.name_en;}
function tip(c){return lang==="pt"?c.tip_pt:lang==="es"?c.tip_es:c.tip_en;}
function syncControls(){
 document.getElementById("in-sun").value=prof.sun_hours;
 document.getElementById("in-space").value=prof.space_m2;
 document.getElementById("in-water").value=prof.water_l_per_day;
 document.getElementById("o-sun").textContent=prof.sun_hours+" h";
 document.getElementById("o-space").textContent=prof.space_m2+" m²";
 document.getElementById("o-water").textContent=prof.water_l_per_day+" L";
 document.getElementById("sunrow").textContent="☀".repeat(Math.max(0,Math.round(prof.sun_hours)))||"☁";
 document.querySelectorAll("#seg-container button").forEach(b=>b.classList.toggle("on",b.dataset.v===prof.container));
 document.querySelectorAll("#seg-exp button").forEach(b=>b.classList.toggle("on",b.dataset.v===prof.experience));
}
function render(){if(!data)return;const t=I18N[lang],d=data,best=d.recommendations[0];
 document.getElementById("ring").style.setProperty("--p",best.score);
 document.getElementById("best-score").textContent=best.score;
 document.getElementById("best-name").textContent=name(best.crop);
 document.getElementById("best-tip").textContent=tip(best.crop);
 document.getElementById("best-meta").textContent=t.cycle+" "+best.crop.cycle_days+" "+t.days+" · "+best.suggested_plants+" "+t.plants+" · "+best.crop.water_l_per_plant_day+" "+t.perday;
 document.getElementById("k-exc").textContent=d.excellent_count;
 document.getElementById("k-crops").textContent=d.catalog_size;
 document.getElementById("k-water").textContent=d.top_plan_water_l_per_day;
 document.getElementById("crops").innerHTML=d.recommendations.map((r,i)=>
  '<article class="crop'+(i===0?" top":"")+'"><div style="display:flex;justify-content:space-between;gap:10px;align-items:start"><h3>'+name(r.crop)+'</h3><div class="score">'+r.score+'</div></div>'+
  '<div class="bar"><i style="width:'+r.score+'%"></i></div>'+
  '<div class="meta"><strong>'+t["v_"+r.verdict]+'</strong> · '+t.sunneed+' '+r.crop.ideal_sun_hours+' h · '+t.cycle+' '+r.crop.cycle_days+' '+t.days+'<br>'+r.suggested_plants+' '+t.plants+' · '+r.crop.water_l_per_plant_day+' '+t.perday+'</div>'+
  '<p class="tip">'+t.tip+': '+tip(r.crop)+'</p>'+
  '<div class="chips">'+r.advice.map(a=>'<span class="chip">'+t["a_"+a]+'</span>').join("")+'</div></article>').join("");
}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 syncControls();render();}
let timer=null;
async function update(){try{const r=await fetch("/api/recommend",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(prof)});
 if(!r.ok)throw 0;data=await r.json();render();document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}}
function queue(){syncControls();clearTimeout(timer);timer=setTimeout(update,120);}
document.getElementById("in-sun").oninput=e=>{prof.sun_hours=+e.target.value;queue();};
document.getElementById("in-space").oninput=e=>{prof.space_m2=+e.target.value;queue();};
document.getElementById("in-water").oninput=e=>{prof.water_l_per_day=+e.target.value;queue();};
document.querySelectorAll("#seg-container button").forEach(b=>b.onclick=()=>{prof.container=b.dataset.v;queue();});
document.querySelectorAll("#seg-exp button").forEach(b=>b.onclick=()=>{prof.experience=b.dataset.v;queue();});
document.getElementById("reset").onclick=()=>{prof.sun_hours=6;prof.space_m2=2.4;prof.container="pot";prof.water_l_per_day=6;prof.experience="beginner";queue();};
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1096-lang",lang);apply();});
apply();update();
</script></body></html>`
