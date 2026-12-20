const char panel[] PROGMEM=R"html(<!doctype html><html lang="pl"><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Nexus | Monitor</title>
<style>
*{box-sizing:border-box}body{margin:6vh auto;padding:0 20px;max-width:1060px;background:#0a1018;color:#edf3ff;font:15px system-ui}header,footer,label{display:flex;align-items:center;justify-content:space-between;gap:12px}main{display:grid;grid-template-columns:1.35fr 1fr;gap:20px}section{border:1px solid #293849;background:#101b28;padding:22px;border-radius:18px}h1{font-size:26px;letter-spacing:3px}h2{font-size:19px;margin:0 0 16px}small,p{color:#9eafc6}canvas{width:100%;image-rendering:pixelated;background:black;border:10px solid #05080b;border-radius:12px;margin:12px 0 22px}select,button{padding:10px 12px;border:1px solid #30445e;color:white;background:#192a3e;border-radius:8px;font:inherit;cursor:pointer}select{width:58%}button:hover{border-color:#60d7ff}label{margin:10px 0}b,#link{color:#6edfc7}#save{background:#75e5cf;color:#062620;font-weight:bold}footer{margin-top:22px}button:disabled{opacity:.5}@media(max-width:760px){main{grid-template-columns:1fr}}
</style>
<header><h1>NEXUS <b> / </b> 01</h1><span id="link">Łączenie…</span></header>
<main><section><header><h2>Wyświetlacz</h2><small>ST7789 · 240 × 135</small></header>
<canvas width="240" height="135"></canvas><header><b id="active"></b><button id="charts">Wykresy</button><button id="flip">PC ↔</button></header>
<p>Podgląd z pamięci ekranu w wybranym interwale. KEY21 przełącza komputer. Przytrzymaj 0,7–3 s, aby zmienić widok. Przytrzymaj co najmniej 3 s i puść, aby wznowić LCD.</p>
<button id="recover">Uruchom LCD ponownie</button><label>Zmiana ekranu<select id="rot"><option>Ręcznie</option><option>Co 5 s</option><option>Co 10 s</option><option>Co 30 s</option></select></label><label>Odświeżanie<select id="rate"><option>500 ms</option><option>750 ms</option><option>1000 ms</option><option>1250 ms</option><option>1500 ms</option><option>1750 ms</option><option>2000 ms</option></select></label></section>
<section><h2>Edytor widoku</h2><select id="target" style="width:100%"><option>Windows 11 · GTX 1070</option><option>Proxmox · GTX 1660 SUPER</option></select>
<div id="fields"></div><small id="span"></small><footer><span id="note"></span><button disabled id="save">Zapisz układ</button></footer></section></main>
<script>
const $=s=>document.querySelector(s),ctx=$('canvas').getContext('2d'),names=['Windows 11','Proxmox'],metrics=['CPU %','RAM · użyte / całość','Temperatura CPU','GPU %','Temperatura GPU','VRAM (MB)','Limit VRAM','Moc GPU (W)']
let draft, busy=false, period=1000
function edit(){
 const start=$('#target').selectedIndex*5
 $('#fields').innerHTML=''
 for(let i=0;i<7;i++){
 let l=document.createElement('label'),s=document.createElement('select')
 let pos=i<5?start+i:12+(start?2:0)+i-5
 l.textContent=i>4?'Wykres '+(i-4):i===4?'Kolor':'Wiersz '+(i+1)
 ;(i===4?['Błękit','Pomarańcz','Mięta','Fiolet']:metrics).forEach((m,j)=>{let o=new Option(m);o.disabled=!start&&i!==4&&j===2;s.add(o)})
 s.selectedIndex=+draft[pos];s.onchange=()=>{draft[pos]=s.selectedIndex;$('#note').textContent='Niezapisane'}
 l.append(s);$('#fields').append(l)}
 $('#rot').selectedIndex=+draft[10];$('#rate').selectedIndex=+draft[11]
}
$('#target').onchange=()=>draft&&edit()
$('#rate').onchange=()=>{if(draft){draft[11]=$('#rate').selectedIndex;$('#note').textContent='Niezapisane'}}
$('#rot').onchange=()=>{if(draft){draft[10]=$('#rot').selectedIndex;$('#note').textContent='Niezapisane'}}
async function frame(){
 if(busy)return;busy=true
 try{
 let r=await fetch('/frame'),a=new DataView(await r.arrayBuffer()),im=ctx.createImageData(240,135)
 if(!r.ok||a.byteLength!==64800)throw Error()
 for(let i=0;i<32400;i++){let v=a.getUint16(i*2);im.data.set([(v>>11)*255/31,((v>>5)&63)*255/63,(v&31)*255/31,255],i*4)}
 ctx.putImageData(im,0,0)
 period=500+250*Number(r.headers.get('X-Layout')[11]);let n=+r.headers.get('X-Page');$('#charts').textContent=r.headers.get('X-Mode')==='1'?'Paski':'Wykresy';$('#span').textContent='Historia · '+(112*period/1000)+' s · 113 próbek';$('#active').textContent=names[n];$('#link').textContent='● Połączono'
 if(!draft){draft=r.headers.get('X-Layout').split('');$('#target').selectedIndex=n;edit();$('#save').disabled=false}
 }catch{$('#link').textContent='Brak połączenia · ostatni obraz'}finally{busy=false}
}
async function send(body){try{let r=await fetch('/edit',{method:'POST',headers:{'X-Panel':'1'},body});if(!r.ok)throw Error();if(body.length===16)$('#note').textContent='Zapisano';frame()}catch{$('#note').textContent='Błąd wysyłania'}}
$('#recover').onclick=async()=>{try{let r=await fetch('/lcd',{method:'POST',headers:{'X-Panel':'1'},body:'reset'});if(!r.ok)throw Error();$('#note').textContent='Ponowiono start LCD';frame()}catch{$('#note').textContent='Błąd LCD'}}
$('#charts').onclick=()=>send('charts');$('#flip').onclick=()=>send('flip');$('#save').onclick=()=>send(draft.join(''));async function tick(){let t=Date.now();await frame();setTimeout(tick,Math.max(20,period-(Date.now()-t)))}tick()
</script></html>)html";
