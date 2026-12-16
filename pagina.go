package main

import (
	"fmt"
	"html"
	"strings"
)

// PaginaHTML: caixa-preta de avião aberta sobre mesa escura de
// investigação — caixa laranja internacional com rebites e letras
// stencil, fita de gravação com a timeline, etiquetas de evidência.
func PaginaHTML() string {
	rel := RelatorioDemo()

	var fita strings.Builder
	for _, e := range rel.Timeline {
		hora := e.Hora
		if t, ok := parseData(e.Hora); ok {
			hora = t.Format("15:04")
		}
		fmt.Fprintf(&fita, `<div class="quadro tipo-%s"><span class="hora">%s</span><span class="tipo">%s</span><p>%s</p><small>+%d min</small></div>`,
			html.EscapeString(e.Tipo), hora, html.EscapeString(e.Tipo),
			html.EscapeString(e.Descricao), e.MinutosDesdeInicio)
	}

	var etiquetas strings.Builder
	etiqueta := func(classe, rotulo, texto string) {
		fmt.Fprintf(&etiquetas, `<div class="etiqueta %s"><span class="furo"></span><b>%s</b><p>%s</p></div>`,
			classe, rotulo, html.EscapeString(texto))
	}
	for _, v := range rel.Acoes.Vencidas {
		etiqueta("vencida", "EVIDÊNCIA · AÇÃO VENCIDA", v)
	}
	for _, v := range rel.Acoes.SemDono {
		etiqueta("semdono", "EVIDÊNCIA · SEM DONO", v)
	}
	for _, c := range rel.Culpa {
		etiqueta("culpa", "EVIDÊNCIA · LINGUAGEM DE CULPA", "“"+c.Trecho+"” → "+c.Sugestao)
	}
	if etiquetas.Len() == 0 {
		etiqueta("ok", "EVIDÊNCIA", "nenhuma pendência na fita da demo")
	}

	sistemica := "não chega a causa sistêmica"
	if rel.Porques.CausaSistemica {
		sistemica = "chega a causa sistêmica ✓"
	}

	return fmt.Sprintf(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 764 — Postmortem Assistant</title><style>
*{box-sizing:border-box}
body{margin:0;color:#f2e9d8;font-family:"Courier New",Courier,monospace;
background:repeating-linear-gradient(0deg,#1d1a16 0 46px,#201c17 46px 92px),
repeating-linear-gradient(90deg,#0003 0 2px,transparent 2px 180px),#1d1a16}
.mesa{max-width:1020px;margin:0 auto;padding:26px 16px 46px}
.caixa{position:relative;background:linear-gradient(160deg,#ff7a1a,#f25c05 55%%,#d94e00);
border:3px solid #8a2f00;border-radius:14px;padding:34px 38px 28px;color:#2a1400;
box-shadow:0 24px 50px #000c,inset 0 2px 0 #ffb37a,inset 0 -8px 18px #0004}
.rebite{position:absolute;width:14px;height:14px;border-radius:50%%;
background:radial-gradient(circle at 35%% 30%%,#ffe2c4,#b34700 70%%);box-shadow:inset 0 -2px 3px #0007}
.rebite:nth-child(1){top:12px;left:12px}.rebite:nth-child(2){top:12px;right:12px}
.rebite:nth-child(3){bottom:12px;left:12px}.rebite:nth-child(4){bottom:12px;right:12px}
.rebite:nth-child(5){top:12px;left:50%%}.rebite:nth-child(6){bottom:12px;left:50%%}
.stencil{font-weight:bold;text-transform:uppercase;letter-spacing:4px;
text-shadow:1px 1px 0 #ffb37a66}
.caixa h1{margin:0;font-size:34px}
.caixa .sub{letter-spacing:2px;text-transform:uppercase;font-size:13px;margin:6px 0 0}
.faixa{margin:16px -38px 0;padding:7px 38px;background:#2a1400;color:#ff8c3a;
letter-spacing:3px;text-transform:uppercase;font-size:13px;font-weight:bold}
.placas{display:flex;gap:12px;flex-wrap:wrap;margin-top:18px}
.placa{background:#fff4e0;border:2px solid #8a2f00;border-radius:6px;padding:10px 14px;min-width:150px;
box-shadow:inset 0 0 0 3px #fff4e0,inset 0 0 0 5px #d9b98a}
.placa small{display:block;letter-spacing:2px;text-transform:uppercase;font-size:11px;color:#8a5a2a}
.placa b{font-size:24px}
.placa.nota{background:#2a1400;color:#ffb37a;border-color:#ffb37a}
.fita{margin-top:22px;background:#100e0c;border:2px solid #4a4238;border-radius:8px;
padding:14px 12px 10px;box-shadow:0 14px 30px #000a}
.fita h2{margin:0 4px 10px;color:#ff8c3a;font-size:15px;letter-spacing:3px;text-transform:uppercase}
.trilho{display:flex;gap:10px;overflow-x:auto;padding-bottom:8px;
background:repeating-linear-gradient(90deg,#3a342c 0 8px,transparent 8px 26px) top/100%% 6px no-repeat,
repeating-linear-gradient(90deg,#3a342c 0 8px,transparent 8px 26px) bottom/100%% 6px no-repeat;
padding-top:14px}
.quadro{flex:0 0 168px;background:#1e1a15;border:1px solid #4a4238;border-top:4px solid #cbbfa8;
border-radius:4px;padding:9px 10px;color:#e8dcc4}
.quadro .hora{font-size:19px;font-weight:bold;color:#fff}
.quadro .tipo{display:block;letter-spacing:2px;text-transform:uppercase;font-size:11px;color:#c9a86a;margin:2px 0 6px}
.quadro p{margin:0 0 6px;font-size:13px;line-height:1.35}
.quadro small{color:#8a7d68}
.tipo-deteccao{border-top-color:#ff7a1a}.tipo-sintoma,.tipo-diagnostico{border-top-color:#e8c832}
.tipo-mitigacao,.tipo-recuperacao,.tipo-resolucao{border-top-color:#7fb069}
.lacuna{color:#8a7d68;font-size:13px;margin:4px}
.etiquetas{display:flex;gap:16px;flex-wrap:wrap;margin-top:26px}
.etiqueta{position:relative;background:#f3d34a;color:#3a2c00;width:290px;padding:16px 16px 12px 30px;
clip-path:polygon(0 0,88%% 0,100%% 18%%,100%% 100%%,0 100%%);box-shadow:0 8px 18px #0009}
.etiqueta:nth-child(odd){transform:rotate(-1.6deg)}.etiqueta:nth-child(even){transform:rotate(1.4deg)}
.etiqueta .furo{position:absolute;left:9px;top:12px;width:13px;height:13px;border-radius:50%%;
background:#1d1a16;box-shadow:0 0 0 3px #c9a227}
.etiqueta b{letter-spacing:1px;font-size:12px}
.etiqueta p{margin:6px 0 0;font-size:13px;line-height:1.4}
.etiqueta.vencida{background:#f3a34a}.etiqueta.culpa{background:#f3d34a}.etiqueta.ok{background:#b7d98a}
.painel{margin-top:26px;background:#262119;border:1px solid #4a4238;border-radius:8px;padding:20px 22px}
.painel h2{margin:0 0 8px;color:#ff8c3a;letter-spacing:3px;text-transform:uppercase;font-size:16px}
textarea{width:100%%;min-height:170px;background:#100e0c;color:#f2e9d8;border:1px solid #4a4238;
border-radius:6px;padding:12px;font-family:inherit;font-size:13px}
button{margin-top:12px;background:#f25c05;color:#fff4e0;border:2px solid #ffb37a;border-radius:6px;
padding:11px 22px;font-family:inherit;font-weight:bold;letter-spacing:2px;text-transform:uppercase;cursor:pointer}
button:hover{background:#ff7a1a}
#resultado{white-space:pre-wrap;margin-top:16px;font-size:14px;line-height:1.5}
footer{text-align:center;color:#8a7d68;margin-top:22px;font-size:13px;letter-spacing:1px}
</style></head><body><div class="mesa">
<header class="caixa">
<span class="rebite"></span><span class="rebite"></span><span class="rebite"></span>
<span class="rebite"></span><span class="rebite"></span><span class="rebite"></span>
<h1 class="stencil">Caixa-preta de incidentes</h1>
<p class="sub">ARA 764 · Postmortem Assistant — incidentes virando aprendizado</p>
<div class="faixa">Não apague · não culpe · aprenda — gravador de voo do seu postmortem</div>
<div class="placas">
<div class="placa nota"><small>Nota do postmortem (demo)</small><b>%d/100</b><br>%s</div>
<div class="placa"><small>MTTD detecção</small><b>%s</b></div>
<div class="placa"><small>MTTM mitigação</small><b>%s</b></div>
<div class="placa"><small>MTTR resolução</small><b>%s</b></div>
<div class="placa"><small>5 porquês</small><b>%d/5</b><br>%s</div>
</div>
<p><b>Demo:</b> %s · severidade %s · referência %s · maior lacuna da fita: %d min sem registro.</p>
</header>

<section class="fita"><h2>Fita de gravação — timeline do incidente</h2>
<div class="trilho">%s</div>
<p class="lacuna">Último porquê: %s</p></section>

<section class="etiquetas">%s</section>

<section class="painel"><h2>Investigar outro incidente</h2>
<p>Cole o JSON do postmortem (titulo, severidade, inicio, deteccao, mitigacao, resolucao,
referencia, resumo, eventos, porques, acoes). A análise roda aqui, em 127.0.0.1 — nada sai da mesa.</p>
<textarea id="json" placeholder='{"titulo":"...","inicio":"2026-12-10T14:02:00-03:00",...}'></textarea>
<button id="btn">Abrir a caixa-preta</button>
<div id="resultado"></div></section>

<footer>ARA 764 · porta 7640 · mesa de investigação local — nenhum dado sai desta sala</footer>
</div><script>
document.getElementById('btn').onclick=async()=>{
 const saida=document.getElementById('resultado');
 let incidente;
 try{incidente=JSON.parse(document.getElementById('json').value);}
 catch(e){saida.textContent='JSON inválido: '+e.message;return;}
 const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:JSON.stringify({incidente})});
 const d=await r.json();
 if(!r.ok){saida.textContent='Erro: '+JSON.stringify(d);return;}
 const min=m=>m<0?'—':m+' min';
 let t='Nota '+d.nota+'/100 — '+d.veredito+'\n'+
  'MTTD '+min(d.mttd_minutos)+' · MTTM '+min(d.mttm_minutos)+' · MTTR '+min(d.mttr_minutos)+'\n'+
  'Timeline: '+d.timeline.length+' eventos · maior lacuna '+d.maior_lacuna.minutos+' min\n'+
  '5 porquês: '+d.porques.quantidade+'/5'+(d.porques.causa_sistemica?' · causa sistêmica ✓':' · sem causa sistêmica')+'\n'+
  'Ações: '+d.acoes.abertas+' abertas, '+d.acoes.vencidas.length+' vencidas, '+
  d.acoes.sem_dono.length+' sem dono\n'+
  (d.blameless_ok?'Blameless ✓':'Linguagem de culpa em '+d.linguagem_de_culpa.length+' trecho(s)');
 if(d.deducoes.length)t+='\nDeduções:\n'+d.deducoes.map(x=>'  −'+x.pontos+'  '+x.motivo).join('\n');
 saida.textContent=t;
};
</script></body></html>`,
		rel.Nota, html.EscapeString(rel.Veredito),
		fmtMin(rel.MTTDMinutos), fmtMin(rel.MTTMMinutos), fmtMin(rel.MTTRMinutos),
		rel.Porques.Quantidade, sistemica,
		html.EscapeString(rel.Titulo), html.EscapeString(rel.Severidade), rel.Referencia,
		rel.MaiorLacuna.Minutos,
		fita.String(), html.EscapeString(rel.Porques.UltimoPorque), etiquetas.String())
}
