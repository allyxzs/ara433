package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Porta fixa da família: ARA 433 → 4330, só em 127.0.0.1.
const Port = 4330

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NewHandler monta as rotas. Separado do Listen para os testes
// exercitarem 200/400/404/405 sem abrir porta.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/demo", handleDemo)
	mux.HandleFunc("/api/sbom", handleSBOM)
	mux.HandleFunc("/api/scan", handleScan)
	return mux
}

func methodGuard(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method == allowed {
		return true
	}
	w.Header().Set("Allow", allowed)
	writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "método não permitido: use " + allowed})
	return false
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeJSON(w, http.StatusNotFound, apiError{Error: "rota não encontrada: " + r.URL.Path})
		return
	}
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": "ara433", "port": Port})
}

func handleDemo(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, DemoReport())
}

// handleSBOM devolve o documento SBOM da demo; com ?path=<pasta>, o da pasta.
func handleSBOM(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodGet) {
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		writeJSON(w, http.StatusOK, BuildSBOM(DemoReport()))
		return
	}
	report, err := ScanDir(path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, BuildSBOM(report))
}

func handleScan(w http.ResponseWriter, r *http.Request) {
	if !methodGuard(w, r, http.MethodPost) {
		return
	}
	var body struct {
		Path string `json:"path"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "JSON inválido: " + err.Error()})
		return
	}
	if body.Path == "" {
		writeJSON(w, http.StatusBadRequest, apiError{Error: "campo path é obrigatório"})
		return
	}
	report, err := ScanDir(body.Path)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func Serve() error {
	addr := fmt.Sprintf("127.0.0.1:%d", Port)
	fmt.Printf("ARA 433 — Inventário · arquivo de museu em http://%s (Ctrl+C para fechar a gaveta)\n", addr)
	return http.ListenAndServe(addr, NewHandler())
}

const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 433 — Inventário · arquivo de museu</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;min-height:100vh;padding:28px 16px 48px;color:#2e2114;
    font-family:Georgia,"Times New Roman",serif;
    background:
      radial-gradient(ellipse at 50% -10%,#5a4630 0,transparent 55%),
      repeating-linear-gradient(0deg,#33261a 0 3px,#2e2118 3px 6px),#2e2118}
  /* O armário: moldura de madeira com cornija e rodapé */
  .cabinet{max-width:1120px;margin:0 auto;background:linear-gradient(180deg,#6d4a2c,#5a3d24 12%,#54381f);
    border:4px solid #3a2716;border-radius:8px;box-shadow:0 30px 60px rgba(0,0,0,.55),inset 0 0 0 2px #7d5636;
    padding:0 26px 26px}
  .cornice{margin:0 -26px 0;height:22px;background:linear-gradient(180deg,#7d5636,#4c3319);
    border-bottom:3px solid #3a2716;border-radius:6px 6px 0 0}
  .plaque{width:fit-content;margin:22px auto 6px;padding:10px 34px;text-align:center;
    background:linear-gradient(180deg,#dcb968,#c9a24b 55%,#b08c36);border:2px solid #8a6d2a;border-radius:4px;
    box-shadow:inset 0 1px 0 #f0d896,0 3px 8px rgba(0,0,0,.4);position:relative}
  .plaque:before,.plaque:after{content:"";position:absolute;top:50%;width:9px;height:9px;border-radius:50%;
    background:radial-gradient(circle at 35% 35%,#f0d896,#8a6d2a);transform:translateY(-50%)}
  .plaque:before{left:10px}.plaque:after{right:10px}
  .plaque h1{margin:0;font-size:24px;letter-spacing:5px;color:#3a2c10;font-weight:700}
  .plaque p{margin:3px 0 0;font-style:italic;font-size:14px;color:#54401a;letter-spacing:1px}
  /* Etiqueta de prateleira: papel creme preso com percevejos */
  .shelf-label{position:relative;margin:18px auto 0;max-width:880px;background:#f3ead2;
    border:1px solid #cbbd93;padding:12px 20px 10px;text-align:center;font-size:15px;line-height:1.55;
    box-shadow:0 4px 10px rgba(0,0,0,.35)}
  .shelf-label:before,.shelf-label:after{content:"";position:absolute;top:7px;width:10px;height:10px;border-radius:50%;
    background:radial-gradient(circle at 35% 35%,#e8c96a,#8a6d2a);box-shadow:0 1px 2px rgba(0,0,0,.5)}
  .shelf-label:before{left:10px}.shelf-label:after{right:10px}
  .shelf-label b{color:#6d2f22}
  .shelf-label .verdict{font-style:italic;color:#54401a}
  /* Gavetas de fichário */
  .drawers{display:grid;grid-template-columns:repeat(5,1fr);gap:14px;margin:22px 0 0}
  @media(max-width:820px){.drawers{grid-template-columns:repeat(2,1fr)}}
  .drawer{appearance:none;cursor:pointer;text-align:center;padding:14px 8px 16px;border-radius:4px;
    background:linear-gradient(180deg,#75502e,#654324 60%,#5c3c20);border:2px solid #402a17;
    box-shadow:inset 0 0 0 2px #7d5636,inset 0 -14px 18px rgba(0,0,0,.25),0 4px 8px rgba(0,0,0,.35);
    font-family:inherit;transition:transform .18s ease}
  .drawer:hover{transform:translateY(2px)}
  .drawer.open{transform:translateY(7px);box-shadow:inset 0 0 0 2px #c9a24b,inset 0 -8px 14px rgba(0,0,0,.35),0 1px 3px rgba(0,0,0,.4)}
  .drawer .holder{display:block;margin:0 auto 10px;width:82%;background:#f3ead2;border:2px solid #8a6d2a;
    padding:5px 2px 4px;color:#3a2c18;font-size:15px;letter-spacing:1px}
  .drawer .holder small{display:block;font-size:11px;color:#7a6742;letter-spacing:2px;text-transform:uppercase}
  .drawer .pull{display:block;margin:0 auto;width:56px;height:13px;border-radius:7px;
    background:linear-gradient(180deg,#e8c96a,#c9a24b 55%,#96762c);border:1px solid #8a6d2a;
    box-shadow:0 3px 4px rgba(0,0,0,.45)}
  /* Balcão de consulta: papeleta pautada */
  .slip{margin:22px 0 0;background:#f7f0da;border:1px solid #cbbd93;padding:14px 18px;
    background-image:repeating-linear-gradient(180deg,transparent 0 27px,#d8cba4 27px 28px);
    box-shadow:0 4px 10px rgba(0,0,0,.3);display:flex;flex-wrap:wrap;gap:10px;align-items:center}
  .slip label{font-style:italic;color:#54401a}
  .slip input[type=text]{flex:1 1 260px;font-family:"Courier New",monospace;font-size:14px;padding:7px 10px;
    background:rgba(255,255,255,.55);border:1px solid #b3a075;color:#2e2114}
  .slip input[type=search]{flex:0 1 200px;font-family:inherit;font-size:14px;padding:7px 10px;
    background:rgba(255,255,255,.55);border:1px solid #b3a075;color:#2e2114}
  .stamp-btn{cursor:pointer;font-family:"Courier New",monospace;font-weight:700;letter-spacing:1px;
    font-size:13px;padding:8px 14px;background:transparent;border:2px solid #6d2f22;color:#6d2f22;
    border-radius:3px;transform:rotate(-1deg)}
  .stamp-btn:hover{background:rgba(109,47,34,.08)}
  .stamp-btn.green{border-color:#3f5c39;color:#3f5c39;transform:rotate(1deg)}
  .slip .check{font-size:14px;display:flex;gap:6px;align-items:center}
  .error{display:none;margin:14px 0 0;background:#f6e3d8;border:1px dashed #a83a2e;color:#7c271c;
    padding:10px 16px;font-family:"Courier New",monospace;font-size:14px}
  /* Gaveta aberta: bandeja com as fichas */
  .tray{margin:22px 0 0;background:linear-gradient(180deg,#3d2a17,#4c351d);
    border:3px solid #2e1e0f;border-radius:4px;padding:22px 20px 26px;
    box-shadow:inset 0 14px 24px rgba(0,0,0,.55)}
  .tray h2{margin:0 0 4px;color:#e8d9b8;font-size:17px;letter-spacing:3px;font-weight:400;text-transform:uppercase}
  .tray .findings{margin:0 0 18px;padding:0;list-style:none;color:#d8c69a;font-size:14px;line-height:1.6}
  .tray .findings li:before{content:"✎ ";color:#c9a24b}
  .fichas{display:grid;grid-template-columns:repeat(auto-fill,minmax(240px,1fr));gap:18px}
  .ficha{position:relative;background:#f7f0da;border:1px solid #cbbd93;padding:14px 16px 34px;min-height:168px;
    background-image:linear-gradient(90deg,transparent 0 34px,rgba(168,58,46,.45) 34px 35px,transparent 35px),
      repeating-linear-gradient(180deg,transparent 0 25px,#ddd0ab 25px 26px);
    box-shadow:0 6px 12px rgba(0,0,0,.4)}
  .ficha:nth-child(3n+1){transform:rotate(-.7deg)}
  .ficha:nth-child(3n+2){transform:rotate(.5deg)}
  .ficha .tombo{position:absolute;top:8px;right:12px;font-family:"Courier New",monospace;
    font-size:12px;color:#7a6742;letter-spacing:1px}
  .ficha .eco{font-size:11px;letter-spacing:3px;text-transform:uppercase;color:#8a6d2a}
  .ficha h3{margin:2px 0 8px;font-size:18px;color:#2e2114;word-break:break-all;padding-right:64px}
  .ficha dl{margin:0;font-size:13.5px;line-height:26px}
  .ficha dt{display:inline;color:#7a6742;font-style:italic}
  .ficha dd{display:inline;margin:0 0 0 6px;font-family:"Courier New",monospace;font-size:13px}
  .ficha .row{display:block}
  .stamp{position:absolute;right:12px;bottom:12px;padding:3px 9px;border:2.5px solid;border-radius:3px;
    font-family:"Courier New",monospace;font-weight:700;font-size:11px;letter-spacing:1.5px;
    transform:rotate(-7deg);opacity:.88;background:rgba(247,240,218,.35)}
  .stamp.ok{color:#3f5c39;border-color:#3f5c39}
  .stamp.no{color:#a83a2e;border-color:#a83a2e}
  .stamp.warn{color:#96660f;border-color:#96660f}
  .empty{color:#d8c69a;font-style:italic;text-align:center;padding:26px 0}
  footer{max-width:1120px;margin:18px auto 0;text-align:center;color:#a68f66;font-size:13px;font-style:italic}
  @media(prefers-reduced-motion:reduce){.drawer{transition:none}}
</style>
</head>
<body>
<div class="cabinet">
  <div class="cornice"></div>
  <div class="plaque">
    <h1>ARA 433 · INVENTÁRIO</h1>
    <p>cada componente, com sua ficha</p>
  </div>
  <div class="shelf-label" id="label">Abrindo o arquivo…</div>

  <div class="drawers" id="drawers" role="tablist" aria-label="Gavetas por ecossistema"></div>

  <form class="slip" id="slip">
    <label for="path">Papeleta de consulta — pasta local:</label>
    <input type="text" id="path" placeholder="/home/voce/meu-projeto" autocomplete="off">
    <button class="stamp-btn" type="submit">INVENTARIAR</button>
    <button class="stamp-btn green" type="button" id="demoBtn">COLEÇÃO-EXEMPLO</button>
    <input type="search" id="q" placeholder="buscar na gaveta…" aria-label="Buscar componente">
    <label class="check"><input type="checkbox" id="onlyFlags"> só pendências</label>
    <button class="stamp-btn" type="button" id="sbomBtn">BAIXAR SBOM ↓</button>
  </form>
  <div class="error" id="error"></div>

  <section class="tray">
    <h2 id="trayTitle">Gaveta aberta</h2>
    <ul class="findings" id="findings"></ul>
    <div class="fichas" id="fichas"></div>
    <p class="empty" id="empty" hidden>Nenhuma ficha nesta gaveta com esse critério.</p>
  </section>
</div>
<footer>Arquivo local e privado: os manifestos são lidos nesta máquina, nenhum registro é consultado e nada é escrito na pasta inventariada. SBOM em formato próprio inspirado em CycloneDX, sem promessa de conformidade.</footer>

<script>
"use strict";
var report=null, drawer="todos";
var ECO={npm:"npm",go:"Go",pypi:"PyPI",cargo:"Cargo"};
function esc(s){return String(s==null?"":s).replace(/[&<>"']/g,function(c){
  return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];});}
function stampFor(c){
  if(c.flags.indexOf("sem-licenca")>=0) return '<span class="stamp no">SEM LICENÇA</span>';
  if(c.flags.length) return '<span class="stamp warn">SEM VERSÃO FIXA</span>';
  return '<span class="stamp ok">PROCEDÊNCIA OK</span>';
}
function render(){
  if(!report) return;
  var s=report.summary;
  document.getElementById("label").innerHTML=
    "Prateleira <b>"+esc(report.project)+"</b> · <b>"+s.total+"</b> componentes fichados ("+
    s.direct+" diretos · "+s.transitive+" transitivos · "+s.unknownOrigin+" de origem desconhecida)<br>"+
    "licença declarada <b>"+s.withLicense+"/"+s.total+"</b> · versão fixa <b>"+s.pinned+"/"+s.total+
    "</b> · fichas completas <b>"+s.completeness.toFixed(2).replace(".",",")+"%</b><br>"+
    '<span class="verdict">“'+esc(report.verdict)+'”</span>';
  var order=["todos","npm","go","pypi","cargo"];
  document.getElementById("drawers").innerHTML=order.map(function(eco){
    var n=eco==="todos"?s.total:(s.byEcosystem[eco]||0);
    var name=eco==="todos"?"Acervo todo":ECO[eco];
    return '<button type="button" class="drawer'+(drawer===eco?" open":"")+'" data-eco="'+eco+'">'+
      '<span class="holder"><small>gaveta</small>'+esc(name)+" · "+n+'</span><span class="pull"></span></button>';
  }).join("");
  Array.prototype.forEach.call(document.querySelectorAll(".drawer"),function(el){
    el.addEventListener("click",function(){drawer=el.getAttribute("data-eco");render();});
  });
  document.getElementById("trayTitle").textContent=
    drawer==="todos"?"Gaveta aberta — acervo todo":"Gaveta aberta — "+ECO[drawer];
  document.getElementById("findings").innerHTML=
    report.findings.map(function(f){return "<li>"+esc(f)+"</li>";}).join("");
  var q=document.getElementById("q").value.toLowerCase();
  var only=document.getElementById("onlyFlags").checked;
  var list=report.components.filter(function(c){
    if(drawer!=="todos"&&c.ecosystem!==drawer) return false;
    if(only&&!c.flags.length) return false;
    if(q&&c.name.toLowerCase().indexOf(q)<0) return false;
    return true;
  });
  document.getElementById("fichas").innerHTML=list.map(function(c){
    return '<article class="ficha"><span class="tombo">tombo '+esc(c.tombo)+'</span>'+
      '<div class="eco">'+esc(ECO[c.ecosystem]||c.ecosystem)+'</div><h3>'+esc(c.name)+'</h3><dl>'+
      '<span class="row"><dt>versão</dt><dd>'+esc(c.version||"(sem versão)")+(c.pinned?" · fixa":" · não fixa")+'</dd></span>'+
      '<span class="row"><dt>licença</dt><dd>'+esc(c.license||"não declarada")+'</dd></span>'+
      '<span class="row"><dt>origem</dt><dd>'+esc(c.origin)+'</dd></span>'+
      '<span class="row"><dt>fonte</dt><dd>'+esc(c.source)+'</dd></span></dl>'+stampFor(c)+'</article>';
  }).join("");
  document.getElementById("empty").hidden=list.length>0;
}
function showError(msg){
  var e=document.getElementById("error");
  e.textContent=msg; e.style.display=msg?"block":"none";
}
function load(url,opts){
  showError("");
  return fetch(url,opts).then(function(r){
    return r.json().then(function(j){
      if(!r.ok) throw new Error(j.error||("HTTP "+r.status));
      return j;
    });
  });
}
function loadDemo(){
  load("/api/demo").then(function(j){report=j;drawer="todos";render();})
    .catch(function(e){showError(e.message);});
}
document.getElementById("slip").addEventListener("submit",function(ev){
  ev.preventDefault();
  var path=document.getElementById("path").value.trim();
  if(!path){showError("Escreva o caminho da pasta na papeleta.");return;}
  load("/api/scan",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({path:path})})
    .then(function(j){report=j;drawer="todos";render();})
    .catch(function(e){showError(e.message);});
});
document.getElementById("demoBtn").addEventListener("click",loadDemo);
document.getElementById("q").addEventListener("input",render);
document.getElementById("onlyFlags").addEventListener("change",render);
document.getElementById("sbomBtn").addEventListener("click",function(){
  if(!report) return;
  var path=document.getElementById("path").value.trim();
  var url="/api/sbom"+(path&&report.project!=="colecao-exemplo"?"?path="+encodeURIComponent(path):"");
  load(url).then(function(j){
    var blob=new Blob([JSON.stringify(j,null,2)],{type:"application/json"});
    var a=document.createElement("a");
    a.href=URL.createObjectURL(blob);a.download="sbom-ara433.json";a.click();
    URL.revokeObjectURL(a.href);
  }).catch(function(e){showError(e.message);});
});
loadDemo();
</script>
</body>
</html>
`
