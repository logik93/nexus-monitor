# pip install playwright websockets && playwright install chromium
import os
image=bytes([233])+bytes(70000)
from playwright.sync_api import sync_playwright
from pathlib import Path
html=(Path(__file__).resolve().parents[1]/"src/panel.h").read_text().split('R"html(')[1].split(')html"')[0]

from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
import threading
from websockets.sync.server import serve
key="a"*32
data=b'0134001341020303111900000000001R'
assert len(data)==32
packet=data+bytes([240,248,0])*135
requests=[]
def ws(conn):
 for message in conn:
  assert message==key+'00000000' or message==key+'00000001'
  requests.append(message[-8:])
  if len(requests)==3:
   conn.close()
   return
  conn.send(packet if message.endswith('00000000') else data)
server=serve(ws,"127.0.0.1",0)
port=server.socket.getsockname()[1]
html=html.replace(':81/live',f':{port}/live')
threading.Thread(target=server.serve_forever,daemon=True).start()
class H(BaseHTTPRequestHandler):
 def do_GET(self):
  self.send_response(200)
  content=html.encode()
  self.send_header('X-Live-Key',key)
  if self.path=='/preview': content=packet
  elif self.path=='/perf':
   self.send_header('X-LCD-Ms','1000')
   content=b'Core 0   34 %'
  elif self.path=='/network': content=b'192.168.1.103,192.168.1.1,255.255.255.0,saved,dhcp'
  else:self.send_header('Content-Type','text/html; charset=utf-8')
  self.end_headers();self.wfile.write(content)
 def do_POST(self):
  data=self.rfile.read(int(self.headers['Content-Length']))
  if self.path=='/ota':
   sent.append(('ota',self.headers.get("X-Size"),len(data),data.find(image)))
  else:sent.append((self.path[1:],data.decode()))
  self.send_response(200);self.end_headers();self.wfile.write(b'OK')
srv=ThreadingHTTPServer(('127.0.0.1',0),H);threading.Thread(target=srv.serve_forever,daemon=True).start()
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox'])
 page=b.new_page()
 errors=[];sent=[]
 page.on('pageerror',lambda e: errors.append(str(e)))
 page.goto('http://127.0.0.1:'+str(srv.server_port)+'/')
 page.wait_for_selector('#fields select',timeout=3500)
 for check in ['WS','bez zmian','HTTP','WS']:
  page.wait_for_function("word=>document.getElementById('traffic').textContent.includes(word)",arg=check,timeout=14000)
  print(page.inner_text('#traffic'),flush=True)
 assert requests[:3]==['00000000','00000001','00000001']
 page.select_option('#font',index=2);page.select_option('#light',index=3);page.select_option('#range',index=2)
 page.locator('#fields select').nth(1).select_option(index=10)
 page.select_option('#target',index=1);page.locator('#fields select').nth(0).select_option(index=8)
 page.check('#auto');page.click('#save');page.wait_for_function("document.querySelector('#note').textContent==='Zapisano'",timeout=3500)
 print(sent,errors);assert sent[0]==('edit','0:3408134102030321231') and not errors
 page.click('#perf summary')
 page.wait_for_function("document.querySelector('#perfText').textContent.includes('Core 0')",timeout=6000)
 assert page.input_value('#lcdMs')=='1000'
 with page.expect_response(lambda r:r.url.endswith('/perf') and r.request.method=='POST') as r:
  page.select_option('#lcdMs','2000')
 assert ('perf','2000') in sent
 page.select_option('#webMs','1000')
 page.click('#perf summary')
 page.click('#network summary');page.select_option('#method',index=1);assert page.is_enabled('#ip')
 page.set_viewport_size(dict(width=375,height=800));print('mobile width',page.evaluate('document.body.scrollWidth'))
 page.on("dialog",lambda d:d.accept())
 page.fill('#ip','192.168.1.104')
 page.click('#apply')
 page.wait_for_selector('#netMsg a',timeout=3000)
 assert sent[-1]==('network','192.168.1.104,192.168.1.1,255.255.255.0')
 page.locator('summary').last.click()
 page.set_input_files('#file',dict(name='test-FULL.bin',mimeType='application/octet-stream',buffer=image))
 page.click('#update');page.wait_for_function("document.querySelector('#otaMsg').textContent.includes('Wybierz')",timeout=3000)
 assert sent[-1][0]!='ota'
 page.set_input_files('#file',dict(name='test-OTA.bin',mimeType='application/octet-stream',buffer=image))
 page.click('#update');page.wait_for_function("document.querySelector('#otaMsg').textContent.includes('restart')",timeout=5000)
 print(sent[-2:],errors)
 assert sent[-1][1]==str(len(image)) and sent[-1][3]==0 and not errors
 b.close()
