#pragma once
#include "webswitch.h"
// State and counters use guard. Only the network task owns the HTTPD handles.
WebSwitch web;
bool webQuiet(){return web.phase!=WebSwitch::Online;}
bool wakeWeb=false,webEnabled=false;
struct WebStats{
 uint32_t seconds,ok,miss,loss,fix,udp,usb,ack;
} baseWeb={},lastWeb={};
WebStats webStats(uint32_t now){
 return {now,gwProbe.ok,gwProbe.miss,linkLosses,gwProbe.kicks,accepted,usbCount,ackFail};
}
bool webReport=false;
String webResult(){
 WebStats v;
 {Lock l;if(!webReport)return String("Brak zakończonego testu od uruchomienia ESP32.");v=lastWeb;}
 char msg[320];
 snprintf(msg,sizeof msg,"WWW wyłączone przez %u s\nBrama: %u odpowiedzi, %u braków\nWi-Fi: %u rozłączeń, %u interwencji\nUDP: %u próbek, %u błędów wysyłki ACK\nUSB: %u próbek",v.seconds,v.ok,v.miss,v.loss,v.fix,v.udp,v.ack,v.usb);
 return String(msg);
}
bool serviceWeb(){
 bool stop=false;
 {
  Lock l;uint32_t t=millis();
  if(web.phase==WebSwitch::Off){
   if(!wakeWeb&&!web.expired(t))return true;
   auto v=webStats(t);auto b=baseWeb;
   lastWeb={(v.seconds-b.seconds)/1000,v.ok-b.ok,v.miss-b.miss,v.loss-b.loss,v.fix-b.fix,v.udp-b.udp,v.usb-b.usb,v.ack-b.ack};
   webReport=true;web.resume();wakeWeb=false;
  }
  if(web.phase==WebSwitch::Pending&&wakeWeb){web.resume();wakeWeb=false;}
  stop=web.due(t)&&!updating&&!trial&&!radioTrial;
 }
 if(!stop)return false;
 if(stream){if(httpd_stop(stream)!=ESP_OK)return true;stream=nullptr;}
 if(api){if(httpd_stop(api)!=ESP_OK)return true;api=nullptr;}
 {Lock l;uint32_t t=millis();web.stopped(t);baseWeb=webStats(t);}
 return true;
}
