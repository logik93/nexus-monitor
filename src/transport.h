#pragma once
#include <esp_http_server.h>
#include <esp_wifi.h>
#include <base64.h>
#include <lwip/sockets.h>
#include "codec.h"
volatile uint32_t wifiDrops=0,reasonCode=0;
uint32_t restartsHTTP=0,reconnects=0;
volatile uint32_t lastEventMs=0,linkLosses=0,failedJoins=0,lastLossReason=0;
volatile uint32_t lastOutageMs=0,maxOutageMs=0;
void linkEvent(WiFiEvent_t ev,WiFiEventInfo_t info){
 static bool online=false,recovering=false;
 static uint32_t lostAt;
 uint32_t now=millis();
 lastEventMs=now;
 if(ev==ARDUINO_EVENT_WIFI_STA_GOT_IP){
  if(recovering){
   lastOutageMs=now-lostAt;
   if(lastOutageMs>maxOutageMs)maxOutageMs=lastOutageMs;
   recovering=false;
  }
  online=true;
 }else if(ev==ARDUINO_EVENT_WIFI_STA_DISCONNECTED){
  reasonCode=info.wifi_sta_disconnected.reason;wifiDrops++;
  if(online){
   lastLossReason=reasonCode;linkLosses++;lostAt=now;recovering=true;online=false;
  }else failedJoins++;
  Serial.printf("DISCONNECT reason=%u losses=%u joinsFailed=%u\n",reasonCode,linkLosses,failedJoins);
 }
}
SemaphoreHandle_t guard;
uint32_t waitPeak=0;
struct Lock{
 Lock(){uint32_t t=micros();xSemaphoreTake(guard,portMAX_DELAY);waitPeak=max(waitPeak,uint32_t(micros()-t));}
 ~Lock(){xSemaphoreGive(guard);}
};
struct Action{char value[22];};
QueueHandle_t actions;
httpd_handle_t api=nullptr,stream=nullptr;
String authValue,sessionKey;
uint32_t serialFrame=0,frameErrors=0,frames=0,winMaxGap=0,drawMax=0;
volatile uint32_t httpMax=0,wsMax=0;
String header(httpd_req_t *r,const char *name){
 char buf[192];
 return httpd_req_get_hdr_value_str(r,name,buf,sizeof buf)==ESP_OK?String(buf):String("");
}
esp_err_t reply(httpd_req_t *r,int code,const char* msg=""){
 const char *status=code==200?"200 OK":code==401?"401 Unauthorized":code==403?"403 Forbidden":code==503?"503 Service Unavailable":code==500?"500 Internal Server Error":"400 Bad Request";
 httpd_resp_set_status(r,status);
 httpd_resp_set_type(r,"text/plain; charset=utf-8");
 httpd_resp_set_hdr(r,"Cache-Control","no-store");
 if(code==401)httpd_resp_set_hdr(r,"WWW-Authenticate","Basic realm=\"Nexus\"");
 esp_err_t sent=httpd_resp_sendstr(r,msg);
 return code==200?sent:ESP_FAIL;
}
bool receive(httpd_req_t *r,String& body,size_t limit){
 if(!r->content_len||r->content_len>limit||!body.reserve(r->content_len))return false;
 char tmp[512];
 uint32_t start=millis();
 while(body.length()<r->content_len){
  if(millis()-start>800)return false;
  size_t left=r->content_len-body.length();
  int n=httpd_req_recv(r,tmp,min(left,sizeof tmp));
  if(n<=0||!body.concat(tmp,n))return false;
 }
 return true;
}
