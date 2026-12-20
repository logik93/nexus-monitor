#pragma once
#include <lwip/sockets.h>
#include <esp_wifi.h>
#include "codec.h"
volatile uint32_t wifiDrops=0,reasonCode=0;
uint32_t idleClosed=0,frameErrors=0,restartsHTTP=0,reconnects=0;
class PanelServer:public WebServer{
public:
 using WebServer::WebServer;
 void service(){
  // Browsers sometimes reserve a second socket without sending a request.
  if(_currentStatus==HC_WAIT_READ && millis()-_statusChange>450 && !_currentClient.available()){
   _currentClient.stop();_currentStatus=HC_NONE;idleClosed++;
  }
  handleClient();
 }
 void resetListener(){
  _currentClient.stop();stop();
 }
 // Bound time spent waiting on a slow preview client. No partial frame is reused.
 bool pixels(const uint8_t* src,size_t size,uint32_t started){
  int fd=_currentClient.fd();
  while(size){
   if(fd<0||millis()-started>=1250)return false;
   int n=sendBytes(fd,src,size);
   if(n<0&&(errno==EAGAIN||errno==EWOULDBLOCK||errno==EINTR)){delay(2);continue;}
   if(n<=0)return false;
   size-=n;src+=n;
  }
  return true;
 }
 static int sendBytes(int fd,const uint8_t *p,size_t n){return ::send(fd,p,n,MSG_DONTWAIT);}
};
PanelServer web(80);
uint32_t frameHash=0;
size_t packedSize=0;
bool dirtyFrame=true;
void preview(const uint16_t *buffer){
 constexpr size_t count=240*135;
 if(dirtyFrame){
  frameHash=2166136261u;packedSize=0;
  encodeRuns(buffer,count,[](uint8_t n,uint16_t v){
   frameHash=(frameHash^(uint32_t(n)<<16|v))*16777619u;
   packedSize+=3;return true;
  });
  dirtyFrame=false;
 }
 String id(frameHash,HEX);
 web.sendHeader("X-Image",id);
 if(web.arg("last")==id){web.send(204,"text/plain","");return;}
 bool useRuns=packedSize<count*2;
 web.sendHeader("X-Format",useRuns?"rle":"raw");
 web.setContentLength(useRuns?packedSize:count*2);
 web.send(200,"application/octet-stream","");
 uint32_t started=millis();
 static uint8_t chunk[1440];
 size_t used=0;
 bool ok=true;
 if(useRuns){
  ok=encodeRuns(buffer,count,[&](uint8_t n,uint16_t v){
   chunk[used++]=n;chunk[used++]=v&255;chunk[used++]=v>>8;
   if(used<sizeof chunk)return true;
   used=0;return web.pixels(chunk,sizeof chunk,started);
  });
  if(ok&&used)ok=web.pixels(chunk,used,started);
 }else ok=web.pixels((const uint8_t*)buffer,count*2,started);
 if(!ok)frameErrors++;
}
void serviceNetwork(){
 static bool listening=false;
 static uint32_t lastTry=0,delayMs=8000,handled=0,ip=0;
 uint32_t now=millis(),drops=wifiDrops;
 uint32_t addr=WiFi.status()==WL_CONNECTED?uint32_t(WiFi.localIP()):0;
 if(listening&&(!addr||addr!=ip||handled!=drops)){
  web.resetListener();listening=false;lastTry=now;delayMs=2500;
 }
 if(addr){
  if(!listening){
   web.begin();listening=true;handled=drops;ip=addr;restartsHTTP++;
   Serial.println(WiFi.localIP());
  }
  web.service();
 }else if(now-lastTry>=delayMs){
  lastTry=now;delayMs=min((uint32_t)20000,delayMs*2);reconnects++;
  wifi_ap_record_t info;
  // Do not tear down the association during DHCP.
  if(esp_wifi_sta_get_ap_info(&info)!=ESP_OK)esp_wifi_connect();
  else if(delayMs>=20000)WiFi.reconnect();
 }
}
