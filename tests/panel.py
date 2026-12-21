"""Web editor against a simulated LCD, using headless Chromium."""
import os, threading, secrets, base64
secret=secrets.token_urlsafe(24)
expected="Basic "+base64.b64encode(("view:"+secret).encode()).decode()
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright
html=(Path(__file__).resolve().parents[1]/"src/panel.h").read_text().split('R"html(')[1].split(')html"')[0].encode()
data=b'0134001341020303111900000000001R'
packet=data[:22]+b"2"+data[23:]+bytes([240,248,0])*135
hits=[]
class Handler(BaseHTTPRequestHandler):
 def do_POST(self):
  assert self.headers["X-Panel"]=="1"
  hits.append((self.path,self.rfile.read(int(self.headers['content-length']))))
  self.send_response(200);self.end_headers();self.wfile.write(b'ok')
 def do_GET(self):
  if self.headers.get("Authorization")!=expected:
   self.send_response(401);self.send_header('WWW-Authenticate','Basic realm="Nexus"');self.end_headers();return
  if self.path not in ('/','/preview','/network'):
   self.send_error(404);return
  hits.append(self.path)
  self.send_response(200)
  self.send_header('Content-type','text/html; charset=utf-8' if self.path=='/' else 'application/octet-stream')
  self.send_header("X-Extra","::::::::::::")
  self.end_headers();self.wfile.write(html if self.path=='/' else packet if self.path=='/preview' else b'192.168.1.103,192.168.1.1,255.255.255.0,saved,dhcp')
srv=ThreadingHTTPServer(('127.0.0.1',0),Handler)
threading.Thread(target=srv.serve_forever,daemon=True).start()
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv("CHROMIUM"),args=["--no-sandbox"])
 page=b.new_page(http_credentials={"username":"view","password":secret},viewport={"width":375,"height":812})
 errors=[]
 page.on('pageerror',lambda e: errors.append(str(e)))
 page.goto("http://127.0.0.1:%d/"%srv.server_port)
 page.wait_for_function("document.querySelector('#active').textContent==='Windows 11'",timeout=5000)
 assert page.locator("#charts").inner_text()=="Paski"
 assert page.evaluate("document.body.scrollWidth")<=375
 assert page.evaluate("document.querySelector('canvas').getContext('2d').getImageData(0,0,1,1).data[0]")==255
 assert page.locator('#fields select').count()==13
 page.select_option('#font',index=2)
 page.click('#save')
 page.wait_for_timeout(250)
 assert any(isinstance(v,tuple) and v[0]=='/edit' and len(v[1])==33 and v[1][16]==50 for v in hits),hits
 page.click('#flip');page.wait_for_timeout(200)
 assert ('/edit',b'flip') in hits
 with page.expect_download() as save:page.click('#snap')
 assert save.value.suggested_filename.endswith('.png')
 page.click('#pause');page.wait_for_timeout(250);n=len(hits);page.wait_for_timeout(1700);assert len(hits)==n
 page.click('#pause');page.wait_for_timeout(1500)
 assert len(hits)>n and not errors,errors
 b.close()
srv.shutdown()
