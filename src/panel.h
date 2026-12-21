const char panel[] PROGMEM=R"html(<!doctype html><html lang="pl"><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1"><title>Nexus | Monitor</title>
<style>
*{box-sizing:border-box}body{margin:6vh auto;padding:0 20px;max-width:1060px;background:#0a1018;color:#edf3ff;font:15px system-ui}header,footer,label{display:flex;align-items:center;justify-content:space-between;gap:12px}main{display:grid;grid-template-columns:1.35fr 1fr;gap:20px}section{border:1px solid #293849;background:#101b28;padding:22px;border-radius:18px}h1{font-size:26px;letter-spacing:3px}h2{font-size:19px;margin:0 0 16px}small,p{color:#9eafc6}canvas{width:100%;image-rendering:pixelated;background:black;border:10px solid #05080b;border-radius:12px;margin:12px 0 22px}select,button{padding:10px 12px;border:1px solid #30445e;color:white;background:#192a3e;border-radius:8px;font:inherit;cursor:pointer}select{width:58%}button:hover{border-color:#60d7ff}label{margin:10px 0}b,#link{color:#6edfc7}#save{background:#75e5cf;color:#062620;font-weight:bold}footer{margin-top:22px}button:disabled{opacity:.5}@media(max-width:760px){main{grid-template-columns:1fr}}
details{border-top:1px solid #30445e;margin-top:18px;padding:14px 0}summary{cursor:pointer;color:#75e5cf;font-weight:600}pre{white-space:pre-wrap;max-height:270px;overflow:auto}input{min-width:0;width:58%;border:1px solid #30445e;border-radius:8px;padding:9px;background:#0a1018;color:white}input[type=file]{width:100%;margin:12px 0}input[type=checkbox]{width:auto}a{color:#75e5cf}button{font-size:14px}#note{max-width:60%}#warn{color:#ffc86e}header{flex-wrap:wrap}
</style>
<header><h1>NEXUS <b> / </b> 6.1.0</h1><span id="link">Łączenie…</span></header>
<main><section><header><h2>Wyświetlacz</h2><small>ST7789 · 240 × 135</small></header>
<canvas width="240" height="135"></canvas><header><b id="active"></b><button id="charts">Wykresy</button><button id="flip">PC ↔</button></header>
<p><button id="snap">Zapisz PNG</button> <button id="pause">Wstrzymaj podgląd</button></p><p>Podgląd LCD · <span id="traffic">oczekiwanie na obraz</span> · <a href="/health" target="_blank">Diagnostyka</a><br> KEY21 przełącza komputer. Przytrzymaj 0,7–3 s, aby zmienić widok. Przytrzymaj co najmniej 3 s i puść, aby wznowić LCD.</p>
<button id="recover">Uruchom LCD ponownie</button><label>Zmiana ekranu<select id="rot"><option>Ręcznie</option><option>Co 5 s</option><option>Co 10 s</option><option>Co 30 s</option></select></label><label>Odświeżanie<select id="rate"><option>500 ms</option><option>750 ms</option><option>1000 ms</option><option>1250 ms</option><option>1500 ms</option><option>1750 ms</option><option>2000 ms</option></select></label>
<label>Jasność<select id="light"></select></label>
<label>Historia<select id="range"><option>30 s</option><option>2 min</option><option>10 min</option></select></label>
<label>Przejdź do PVE po utracie Windows<input id="auto" type="checkbox"></label>
<details id="perf"><summary>ESP32 · Wydajność</summary><pre id="perfText">Oczekiwanie na dane</pre>
<label>SPI LCD<select id="spi"><option value="">Zmień…</option><option value="s10">10 MHz</option><option value="s20">20 MHz</option><option value="s40">40 MHz</option></select></label>
<label>LCD do restartu<select id="lcdMs"><option value="0">Jak agent</option><option value="500">500 ms</option><option value="1000">1 s</option><option value="2000">2 s</option></select></label>
<label>Podgląd WWW<select id="webMs"><option value="0">Jak agent</option><option value="500">500 ms</option><option value="1000">1 s</option><option value="2000">2 s</option></select></label></details>
<details id="diag"><summary>Historia awarii ESP32</summary><pre id="report"></pre></details>
<details id="vm"><summary>Proxmox · maszyny i kontenery</summary><pre id="guests"></pre></details>
</section>
<section><h2>Edytor widoku</h2><select id="target" style="width:100%"><option>Windows 11 · GTX 1070</option><option>Proxmox · GTX 1660 SUPER</option></select>
<label>Rozmiar tekstu<select id="font"><option>Mały · 12 px</option><option>Standard · 16 px</option><option>Duży · 22 px</option></select></label><div id="fields"></div><small id="span"></small><footer><span id="note"></span><button disabled id="save">Zapisz układ</button></footer><p>Ukryte pola zwalniają miejsce. Długie wartości dopasowują się do szerokości ekranu.</p></section></main>
<section style="margin-top:20px"><div id="warn"></div>
<details id="network"><summary>Sieć · adres IP płytki</summary>
<label>Tryb<select id="method"><option>DHCP</option><option>Stały adres IPv4</option></select></label>
<label>Adres IP<input id="ip"></label><label>Brama<input id="gw"></label><label>Maska<input id="mask"></label>
<p>Wybierz wolny adres w sieci lokalnej. Po restarcie potwierdź go na nowej stronie w ciągu 120 s. Bez potwierdzenia wróci poprzednia konfiguracja. Zmień też adres w agentach.</p>
<button id="apply">Testuj adres i uruchom ponownie</button> <button id="confirmIP" hidden>Potwierdź adres</button><p id="netMsg"></p></details>
<details id="webTest"><summary>Serwer WWW · test bez HTTP</summary>
<p>Wstrzymuje tylko WWW. Aplikacja i agenci pozostają aktywni. KEY21 przez 3 s wznawia WWW.</p>
<label>Czas<select id="webTime"><option value="10">10 minut</option><option value="30">30 minut</option></select></label>
<button id="webStop">Wyłącz WWW</button> <button id="webRead">Ostatni wynik</button><pre id="webNote"></pre></details>
<details><summary>Aktualizacje i hasła</summary><p>Otwórz aplikację NEXUS w Windows. Hasła zmienisz w Sieć i UDP → Panel WWW i hasła. Firmware wgrasz w Usługa i aktualizacje. Połączenie HTTP nie jest szyfrowane.</p></details></section>
<script>
const $=s=>document.querySelector(s),ctx=$('canvas').getContext('2d'),names=['Windows 11','Proxmox'],metrics=['CPU %','RAM · użyte / całość','Temperatura CPU','GPU %','Temperatura GPU','VRAM (MB)','Limit VRAM','Moc GPU (W)','VM · aktywne / wszystkie','LXC · aktywne / wszystkie','Ukryj']
$('#snap').onclick=()=>{const a=document.createElement('a');a.download='NEXUS-'+Date.now()+'.png';a.href=$('canvas').toDataURL();a.click()}
$('#pause').onclick=()=>{paused=!paused;$('#pause').textContent=paused?'Wznów podgląd':'Wstrzymaj podgląd';if(!paused)tick()}
let extra="",draft, busy=false, period=1000,paused=false
for(let n=1;n<=10;n++)$('#light').add(new Option(n*10+'%'))
const val=x=>x.charCodeAt(0)-48, enc=n=>String.fromCharCode(48+n)
function dirty(){ $('#note').textContent='Niezapisane' }
function bind(id,pos){let el=$(id);el.selectedIndex=val(draft[pos]);el.onchange=()=>{draft[pos]=enc(el.selectedIndex);dirty()}}

function edit(){
 const start=$('#target').selectedIndex*5
 $('#fields').innerHTML=''
 bind('#font',16+(start?1:0));bind('#range',18);bind('#light',19)
 $('#auto').checked=draft[20]==='1';$('#auto').onchange=()=>{draft[20]=$('#auto').checked?'1':'0';dirty()}
 for(let i=0;i<7;i++){
 let l=document.createElement('label'),s=document.createElement('select')
 let pos=i<5?start+i:12+(start?2:0)+i-5
 l.textContent=i>4?'Wykres '+(i-4):i===4?'Kolor':'Wiersz '+(i+1)
 ;(i===4?['Błękit','Pomarańcz','Mięta','Fiolet']:metrics).forEach((m,j)=>{let o=new Option(m);o.disabled=!start&&(j===8||j===9);s.add(o)})
 s.selectedIndex=val(draft[pos]);s.onchange=()=>{draft[pos]=enc(s.selectedIndex);$('#note').textContent='Niezapisane'}
 l.append(s);$('#fields').append(l)}
 if(draft.length===33){
 const group=document.createElement('details')
 group.innerHTML='<summary>Dodatkowe wiersze i wykresy</summary><p>Ukryj wyłącza pozycję. Powyżej 4 wierszy lub 2 wykresów LCD przełącza strony automatycznie.</p>'
 for(let i=0;i<6;i++){
 const pos=21+(start?6:0)+i,l=document.createElement('label'),s=document.createElement('select')
 l.textContent=i<4?'Wiersz '+(5+i):'Wykres '+(i-1)
 metrics.forEach((m,j)=>{const o=new Option(m);o.disabled=!start&&(j===8||j===9);s.add(o)})
 s.selectedIndex=val(draft[pos]);s.onchange=()=>{draft[pos]=enc(s.selectedIndex);dirty()}
 l.append(s);group.append(l)
 }
 $('#fields').append(group)
 }
 $('#rot').selectedIndex=+draft[10];$('#rate').selectedIndex=+draft[11]
}
$('#target').onchange=()=>draft&&edit()
$('#rate').onchange=()=>{if(draft){draft[11]=enc($('#rate').selectedIndex);$('#note').textContent='Niezapisane'}}
$('#rot').onchange=()=>{if(draft){draft[10]=enc($('#rot').selectedIndex);$('#note').textContent='Niezapisane'}}
let queue=Promise.resolve(),pendingRequests=0,failures=0,imageId='',timer,netReady=false
const screen=ctx.createImageData(240,135)
function request(path,options={}){
 pendingRequests++
 const run=async()=>{
  const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),path==='/ota'?120000:2800)
  try{
   const r=await fetch(path,{...options,cache:'no-store',signal:controller.signal})
   const data=await r.arrayBuffer()
   return {ok:r.ok,status:r.status,headers:r.headers,data,text:()=>new TextDecoder().decode(data)}
  }finally{clearTimeout(timeout);pendingRequests--}
 }
 const result=queue.then(run,run)
 queue=result.catch(()=>{})
 return result
}
function paint(data,format){
 const a=new Uint8Array(data),d=screen.data
 let p=0,k=0
 if(format!=='rle'&&format!=='raw')throw Error('format')
 while(k<a.length){
  let count=format==='rle'?a[k++]:1
  if(!count||k+2>a.length||p+4*count>d.length)throw Error('length')
  let v=(a[k++]<<8)|a[k++],r=(v>>11)*255/31,g=((v>>5)&63)*255/63,b=(v&31)*255/31
  while(count--){d[p++]=r;d[p++]=g;d[p++]=b;d[p++]=255}
 }
 if(p!==d.length)throw Error('truncated')
 ctx.putImageData(screen,0,0)
}
function show(data,via,start){
 if(!(data instanceof ArrayBuffer)||data.byteLength<32)throw Error()
 const head=new TextDecoder().decode(data.slice(0,32))
 const layout=head.slice(0,21),n=+head[21],id=head.slice(23,31)
 if(!/^[0-9:]{21}[01][012][a-f0-9]{8}R$/.test(head))throw Error()
 if(data.byteLength>32)paint(data.slice(32),'rle')
 else if(id!==imageId)throw Error()
 imageId=id
 const size=data.byteLength===32?'bez zmian':((data.byteLength-32)/1024).toFixed(1)+' KiB'
 $('#traffic').textContent=via+' · '+Math.round(performance.now()-start)+' ms · '+size
 period=500+250*Number(layout[11])
 $('#charts').textContent=['Wykresy','Sieć','Paski'][+head[22]]
 $('#span').textContent='Historia · '+['30 s','2 min','10 min'][+layout[18]]
 $('#active').textContent=names[n]
 $('#link').textContent='● Połączono'
 if(!draft){draft=(layout+extra).split('');$('#target').selectedIndex=n;edit();$('#save').disabled=false}
 failures=0
}
async function frame(){
 if(busy||paused||document.hidden||pendingRequests)return
 busy=true
 try{
  if(paused||document.hidden)return
  const start=performance.now(),r=await request('/preview')
  if(!r.ok)throw Error()
  show(r.data,'HTTP',start)
 }catch{imageId='';failures=Math.min(4,failures+1);$('#link').textContent='Ponawianie połączenia…'}finally{busy=false}
}
async function send(body){try{let r=await request('/edit',{method:'POST',headers:{'X-Panel':'1'},body});if(r.status===400){$('#note').textContent='Zostaw min. 1 wiersz i 1 wykres w obu profilach';return}if(!r.ok)throw Error();if(body.length>=21)$('#note').textContent='Zapisano';frame()}catch{$('#note').textContent='Brak potwierdzenia. Sprawdź podgląd.'}}
$('#recover').onclick=async()=>{try{let r=await request('/lcd',{method:'POST',headers:{'X-Panel':'1'},body:'reset'});if(!r.ok)throw Error();$('#note').textContent='Ponowiono start LCD';frame()}catch{$('#note').textContent='Błąd LCD'}}
$('#charts').onclick=()=>send('charts');$('#flip').onclick=()=>send('flip');$('#save').onclick=()=>send(draft.join(''));let generation=0
async function tick(){
 const id=++generation
 clearTimeout(timer)
 if(document.hidden){return}
 if(!paused&&!pendingRequests&&!busy){
  if(!netReady){try{await network()}catch{}}
  await frame()
 }
 if(id===generation)timer=setTimeout(tick,failures?Math.min(10000,750*2**failures):(+$('#webMs').value||period))
}
document.addEventListener('visibilitychange',tick)
window.addEventListener('online',()=>{failures=0;tick()})
$('#webRead').onclick=async()=>{try{const r=await request('/webtest');if(!r.ok)throw Error();$('#webNote').textContent=await r.text()}catch{$('#webNote').textContent='Brak odpowiedzi ESP32.'}}
$('#webStop').onclick=async()=>{
 if(!confirm('Wstrzymać WWW? Aby wrócić wcześniej, przytrzymaj KEY21 przez 3 s i puść.'))return
 paused=true
 try{
  const r=await request('/webtest',{method:'POST',headers:{'X-Panel':'1'},body:$('#webTime').value})
  if(!r.ok)throw Error()
  $('#webStop').disabled=true;$('#link').textContent='Zaplanowano wyłączenie WWW'
  $('#webNote').textContent='Po zakończeniu odśwież stronę i wybierz Ostatni wynik. KEY21 przez 3 s wznawia WWW.'
 }catch{paused=false;$('#webNote').textContent='Brak potwierdzenia. Sprawdź połączenie lub zakończ aktywny test.'}
}
async function performanceRead(){
 if(!$('#perf').open||document.hidden||paused||pendingRequests)return
 try{const r=await request('/perf');if(!r.ok)throw Error();if(document.activeElement!==$('#lcdMs'))$('#lcdMs').value=r.headers.get('X-LCD-Ms')||'0';$('#perfText').textContent=(await r.text()).replaceAll('-1 %','…')}catch{$('#perfText').textContent='Brak odpowiedzi ESP32'}
}
$('#spi').onchange=async e=>{try{if(e.target.value&&!(await post('/perf',e.target.value)).ok)throw Error()}catch{$('#perfText').textContent='Błąd zmiany SPI'}finally{e.target.value=''}}
$('#lcdMs').onchange=async()=>{try{if(!(await post('/perf',$('#lcdMs').value)).ok)throw Error()}catch{$('#perfText').textContent='Nie zapisano interwału LCD'}}
$('#perf').ontoggle=performanceRead;setInterval(performanceRead,2000)
async function diagnostic(){
 if(!$('#diag').open||document.hidden||paused||pendingRequests)return
 try{let r=await request('/faults');if(!r.ok)throw Error();$('#report').textContent=await r.text()}catch{$('#report').textContent='Brak odpowiedzi ESP32'}
}
$('#diag').ontoggle=diagnostic;setInterval(diagnostic,4000)
async function guests(){
 if(!$('#vm').open||paused||document.hidden||pendingRequests)return
 try{$('#guests').textContent=await (await request('/guests',{cache:'no-store'})).text()}catch{$('#guests').textContent='Brak połączenia'}
}
$('#vm').ontoggle=guests;setInterval(guests,10000)
function ipfields(){for(let k of ['ip','gw','mask'])$('#'+k).disabled=!$('#method').selectedIndex}
$('#method').onchange=ipfields
const post=(path,body,h={})=>request(path,{method:'POST',headers:{'X-Panel':'1',...h},body})
async function network(){
 let r=await request('/network',{cache:'no-store'});if(!r.ok)return
 let [ip,gw,mask,state,mode]=(await r.text()).split(',')
 if(!ip||!gw||!mask||!mode)return

 const extension=r.headers.get('X-Extra')
 if(/^[0-9:]{12}$/.test(extension||'')){extra=extension;if(draft&&draft.length===21){draft.push(...extra);edit()}}
 netReady=true;$('#apply').disabled=false
 $('#ip').value=ip;$('#gw').value=gw;$('#mask').value=mask;$('#method').selectedIndex=mode==='dhcp'?0:1;ipfields()
 if(state==='trial'){$('#network').open=true;$('#confirmIP').hidden=false;$('#apply').disabled=true;$('#warn').textContent='Adres tymczasowy · potwierdź przed upływem 120 s od restartu'}
}
$('#apply').disabled=true;tick()
$('#confirmIP').onclick=async()=>{if((await post('/network','confirm')).ok)location.reload()}
$('#apply').onclick=async()=>{
 let ip=$('#ip').value.trim(),v=$('#method').selectedIndex?[ip,$('#gw').value.trim(),$('#mask').value.trim()].join(','):'dhcp'
 if(!confirm('Uruchomić ESP32 ponownie z nową konfiguracją sieci?'))return
 try{let r=await post('/network',v);if(!r.ok)throw Error()
 paused=true;$('#netMsg').textContent='Po restarcie potwierdź adres. '+(v==='dhcp'?'Sprawdź IP w routerze. ':'')
 if(v!=='dhcp'){let a=document.createElement('a');a.href='http://'+ip+'/';a.textContent=a.href;$('#netMsg').append(a)}
 }catch{$('#netMsg').textContent='Nie udało się zmienić adresu. Sprawdź IP, maskę i bramę.'}
}
</script></html>)html";
