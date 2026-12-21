#pragma once
#include "ping/ping_sock.h"
#include "recovery.h"
#include "netlog.h"
#include "arpdiag.h"
void applyRadio();
extern volatile bool radioTrial;
Recovery gwProbe;
esp_ping_handle_t gatewaySession=nullptr;
uint32_t tcpRequests=0,udpInputs=0,ackFail=0,tcpFail=0;
std::atomic<uint32_t> probeErrors{0};
uint32_t lastInput=0,probeIP=0,probeAt=0,probeEpoch=0;
std::atomic<bool> updating{false};bool kicking=false;
void networkInput(){lastInput=millis();}
void probeReply(esp_ping_handle_t h,void*){Lock l;if(h==gatewaySession)gwProbe.probe(true);}
void probeTimeout(esp_ping_handle_t h,void*){Lock l;if(h==gatewaySession)gwProbe.probe(false);}
bool cycleSTA(){
 // Keep the Arduino netif, credentials, USB worker and LCD alive.
 WiFi.setAutoReconnect(false);
 esp_err_t stopped=esp_wifi_stop();
 delay(250);
 bool ok=esp_wifi_start()==ESP_OK;
 if(!ok){delay(500);ok=esp_wifi_start()==ESP_OK;}
 WiFi.setAutoReconnect(true);
 if(ok){
  WiFi.setSleep(false);applyRadio();
  esp_wifi_connect();
 }
 return ok&&stopped==ESP_OK;
}
void recordNetwork(){
 static uint32_t auth=0,lost=0,join=0;
 if(auth!=authFailures){auth=authFailures;logFault(5,authCode);}
 if(lost!=linkLosses){lost=linkLosses;logFault(4,lastLossReason);}
 if(join!=failedJoins){join=failedJoins;logFault(6,reasonCode);}
}
void monitorPath(uint32_t now,uint32_t addr,uint32_t epoch){
 static uint32_t check=0;
 if(now-check<500)return;
 check=now;
 IPAddress ip=addr?WiFi.gatewayIP():IPAddress(uint32_t(0));
 uint32_t gateway=uint32_t(ip);
 if(gateway!=probeIP||epoch!=probeEpoch){
  esp_ping_handle_t old;
  {Lock l;old=gatewaySession;gatewaySession=nullptr;gwProbe.reset();}
  if(old){esp_ping_stop(old);esp_ping_delete_session(old);}
  probeIP=gateway;probeEpoch=epoch;probeAt=now-10000;
 }
 static uint32_t offline=0;

 if(!updating)recordNetwork();
 if(!addr){
  if(!offline)offline=now;
  if(now-offline>=60000&&gwProbe.canCycle(now)&&!radioTrial&&!trial){
   {Lock l;if(updating)return;kicking=true;gwProbe.cycle(now);}
   logFault(3,reasonCode);
   bool ok=cycleSTA();{Lock l;kicking=false;if(!ok)probeErrors++;}
  }
  return;
 }
 offline=0;
 if(!gateway)return;
 if(!gatewaySession){
  if(now-probeAt<10000)return;
  probeAt=now;
  esp_ping_config_t cfg=ESP_PING_DEFAULT_CONFIG();
  cfg.count=ESP_PING_COUNT_INFINITE;cfg.interval_ms=2000;cfg.timeout_ms=900;
  cfg.task_stack_size=3072;cfg.data_size=16;
  IP_ADDR4(&cfg.target_addr,ip[0],ip[1],ip[2],ip[3]);
  esp_ping_callbacks_t cb={};cb.on_ping_success=probeReply;cb.on_ping_timeout=probeTimeout;
  esp_ping_handle_t h=nullptr;
  if(esp_ping_new_session(&cfg,&cb,&h)!=ESP_OK){Lock l;probeErrors++;return;}
  {Lock l;gatewaySession=h;}
  if(esp_ping_start(h)!=ESP_OK){
   {Lock l;gatewaySession=nullptr;probeErrors++;}
   esp_ping_delete_session(h);
  }
  return;
 }
 unsigned action;uint32_t count;
 {
  Lock l;now=millis();
  action=gwProbe.act(now,updating||radioTrial||trial||now-lastInput<6000);
  count=gwProbe.run;
  if(action>1)kicking=true;
 }
 inspectARP(addr,gateway,action==1);
 if(action)logFault(action,action==1?count:0);
 if(action<2)return;
 bool ok=action==3?cycleSTA():WiFi.reconnect();
 {Lock l;kicking=false;if(!ok)probeErrors++;}
}
