int sendAll(httpd_handle_t,int,const char *,size_t,int);
#include "live.h"
#include "radio.h"
// Only the HTTP task writes and reads this bounded log. Never store request headers or secrets.
String agentSummary,agentEvents;
int previousFailures=-1,previousGPU=-2,previousTemp=-2;
void note(const String &msg){
 agentEvents=String(millis()/1000)+" s  "+msg+"\n"+agentEvents;
 if(agentEvents.length()>1100)agentEvents.remove(agentEvents.lastIndexOf('\n',1100)+1);
}
void diagnostic(String line,uint32_t gap){
 if(gap>=4000)note(String("Przerwa Windows ")+gap+" ms");
 int sent,failed,retries,latency,peak,gpuMs,code,gpu,temp;
 if(sscanf(line.c_str(),"%d,%d,%d,%d,%d,%d,%d,%d,%d",&sent,&failed,&retries,&latency,&peak,&gpuMs,&code,&gpu,&temp)!=9){
  agentSummary="Brak diagnostyki agenta 5.2";return;
 }
 if(failed<previousFailures)note("Nowa sesja agenta");
 if(failed>max(0,previousFailures))note(String("Błędy wysyłki +")+(failed-max(0,previousFailures))+(code==0?" • sieć lub limit czasu":code==200?" • połączenie wróciło":(" • HTTP "+String(code))));
 if(gpu<0&&previousGPU!=-1)note("Brak pomiaru GPU");
 if(temp<0&&previousTemp!=-1)note("Brak temperatury CPU (LHM)");
 previousGPU=gpu;previousTemp=temp;previousFailures=failed;
 agentSummary=String("Potwierdzenia ")+sent+" • błędy "+failed+" • ponowienia "+retries+"\nHTTP "+latency+" ms • maks. "+peak+" ms • GPU "+gpuMs+" ms";
}
esp_err_t push(httpd_req_t *r){
 char query[40],host[8];
 if(httpd_req_get_url_query_str(r,query,sizeof query)!=ESP_OK||
    httpd_query_key_value(query,"id",host,sizeof host)!=ESP_OK)return reply(r,400);
 String s=host,body;
 int id=s=="win"?0:s=="pve"?1:s=="vm"?2:-1;
 if(id<0||!receive(r,body,1800))return reply(r,400);
 int a[13]={};
 int n=sscanf(body.c_str(),"%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",a,a+1,a+2,a+3,a+4,a+5,a+6,a+7,a+8,a+9,a+10,a+11,a+12);
 if(n!=9&&n!=13)return reply(r,400);
 for(int i=n;i<13;i++)a[i]=-1;
 for(int val:a)if(val< -1||val>4000000)return reply(r,400);
 bool offer=id==0&&udpFd>=0&&header(r,"X-UDP")=="1";
 char ticket[17]={};
 char interval[8];uint32_t gap=0;
 {
  Lock lock;
  if(id==1){int pos=body.indexOf(10);guestList=pos<0?String(""):body.substring(pos+1);}
  uint32_t now=millis();
  if(id==0&&!usbLive()&&seen[0]){gap=now-seen[0];recordGap(gap);}
  if(id==0){
   if(!usbLive())study.receive(now,false);sessionActive=offer;
   if(offer){esp_fill_random(token,8);seq=0;for(int i=0;i<8;i++)snprintf(ticket+2*i,3,"%02x",token[i]);}
  }
  if(id||!usbLive()){publishReading(id,a,now);}
  snprintf(interval,sizeof interval,"%d",rate());
 }
 if(id==0)diagnostic(header(r,"X-Diag"),gap);
 if(offer)httpd_resp_set_hdr(r,"X-UDP",ticket);
 httpd_resp_set_hdr(r,"X-Rate",interval);
 return reply(r,200,"ok");
}
esp_err_t health(httpd_req_t *r){
 char msg[1050];
 {
 Lock lock;
 snprintf(msg,sizeof(msg),"NEXUS OK v5.4.0 up=%lu reset=%d KEY21=%d actions=%lu page=%s mode=%s BL=%d win=%d pve=%d vm=%d GPIO4=%d low21=%lu low4=%lu rssi=%d drops=%u reason=%u retries=%u starts=%u frames=%u frameErrors=%u heap=%u minHeap=%u winAgeMs=%u winGapMaxMs=%u httpMaxMs=%u wsMaxMs=%u drawMaxMs=%u largest=%u losses=%u joinFails=%u lossReason=%u lastDownMs=%u maxDownMs=%u channel=%d udpOK=%u udpSeq=%u gapBarsMs=%u gapChartsMs=%u renderBarsMs=%u renderChartsMs=%u avgRowsBars=%u avgRowsCharts=%u spiMaxMs=%u initMaxMs=%u udpTask=%d pollMaxMs=%u usbOK=%u usbLive=%d",millis()/1000,int(esp_reset_reason()),digitalRead(21),(unsigned long)keyCount,page?"PVE":"WIN",charts?"charts":"bars",digitalRead(TFT_BL),live(0),live(1),live(2),digitalRead(4),(unsigned long)edges21,(unsigned long)edges4,WiFi.RSSI(),wifiDrops,reasonCode,reconnects,restartsHTTP,frames,frameErrors,ESP.getFreeHeap(),ESP.getMinFreeHeap(),seen[0]?millis()-seen[0]:0,winMaxGap,httpMax,wsMax,drawMax,ESP.getMaxAllocHeap(),linkLosses,failedJoins,lastLossReason,lastOutageMs,maxOutageMs,WiFi.channel(),accepted,seq,gapMs[0],gapMs[1],renderMs[0],renderMs[1],rowTotal[0]/max(1u,drawCount[0]),rowTotal[1]/max(1u,drawCount[1]),spiMax,initMax,udpWorker,pollMax,usbCount,usbLive());
 }
 return reply(r,200,msg);
}
esp_err_t route(httpd_req_t *r){
 String path=r->uri;
 int q=path.indexOf('?');if(q>=0)path.remove(q);
 if(path=="/health")return health(r);
 if(path=="/push"||path=="/check"){
  if(header(r,"X-Key")!=PUSH_KEY)return reply(r,403);
  if(path=="/push")return push(r);
  bool ok;{Lock lock;ok=live(0);}
  return reply(r,200,ok?"WIN LIVE":"NEXUS READY");
 }
 if(authValue.length()<20||header(r,"Authorization")!=authValue)return reply(r,401);
 if(r->method==HTTP_POST&&header(r,"X-Panel")!="1")return reply(r,403);
 if(path=="/perf"){
  if(r->method==HTTP_POST){
   String value;if(!receive(r,value,4)||!(value=="0"||value=="500"||value=="1000"||value=="2000"))return reply(r,400);
   {Lock lock;lcdPeriod=value.toInt();}
   return reply(r,200,"OK");
  }
  char buf[640];int a,b;uint32_t w,d,s;
  {Lock lock;a=busyPct[0];b=busyPct[1];w=waitPeak;d=drawMax;s=spiMax;}
  String ms=String(lcdPeriod);httpd_resp_set_hdr(r,"X-LCD-Ms",ms.c_str());
  snprintf(buf,sizeof buf,"Core 0   %d %%   (szacunek)\nCore 1   %d %%   (szacunek)\nRAM wolny   %u B    minimum   %u B\nNajwiększy blok   %u B\nRysowanie maks.   %u ms\nSPI maks.   %u ms\nMutex danych maks.   %u us\nPrzerwa obsługi UDP maks.   %u ms\nWi-Fi   %d dBm",a,b,ESP.getFreeHeap(),ESP.getMinFreeHeap(),ESP.getMaxAllocHeap(),d,s,w,pollMax,WiFi.RSSI());
  return reply(r,200,buf);
 }
 if(path=="/study"){
  if(r->method==HTTP_GET){
   String report;{Lock lock;report=study.report();}
   return reply(r,200,report.c_str());
  }
  String v;if(trial||radioTrial||!receive(r,v,12)||(v!="start"&&v!="bars"&&v!="stop"))return reply(r,400);
  if(v!="stop"){bool active;{Lock lock;active=study.phase>=0;}if(active)return reply(r,503);}
  Action a={};strcpy(a.value,v=="start"?"studyStart":v=="bars"?"studyBars":"studyStop");
  if(xQueueSend(actions,&a,0)!=pdTRUE)return reply(r,503);
  return reply(r,200,"OK");
 }
 if(r->method==HTTP_POST){bool active;{Lock lock;active=study.phase>=0;}if(active)return reply(r,503);}
 if(path=="/radio")return radioRoute(r);
 if(radioTrial&&r->method==HTTP_POST&&(path=="/ota"||path=="/network"))return reply(r,400);
 if(path=="/network")return networkRoute(r);
 if(path=="/ota")return receiveOTA(r);
 if(path=="/preview")return snapshot(r,0,false);
 if(path=="/"){
  httpd_resp_set_type(r,"text/html; charset=utf-8");
  httpd_resp_set_hdr(r,"Cache-Control","no-store");
  return httpd_resp_send(r,panel,sizeof(panel)-1);
 }
 if(path=="/agent"){
  String age;
  {Lock lock;age=seen[0]?String(millis()-seen[0])+" ms":"brak danych";}
  String msg="Ostatnia próbka "+age+"\n"+agentSummary+"\n\nCzas od uruchomienia ESP32\n"+agentEvents;
  return reply(r,200,msg.c_str());
 }
 if(path=="/guests"){
  String g;
  {Lock lock;if(live(1)&&dataSet[1][9]>=0)g=String("VM ")+dataSet[1][9]+"/"+dataSet[1][10]+"   LXC "+dataSet[1][11]+"/"+dataSet[1][12]+"\n"+guestList;}
  return g.length()?reply(r,200,g.c_str()):reply(r,503,"Brak aktualnych danych z hosta");
 }
 String v;
 if(path=="/lcd"){
  if(!receive(r,v,16))return reply(r,400);
  v="lcd";
 }else{
  if(!receive(r,v,21))return reply(r,400);
  if(v!="flip"&&v!="charts"&&!validLayout(v))return reply(r,400);
 }
 if(!uxQueueSpacesAvailable(actions))return reply(r,503);
 if(v.length()==21&&!prefs.putString("layout5",v))return reply(r,500);
 Action a={};v.toCharArray(a.value,sizeof a.value);
 if(xQueueSend(actions,&a,0)!=pdTRUE)return reply(r,503);
 return reply(r,200,"ok");
}
esp_err_t dispatch(httpd_req_t *r){
 uint32_t start=millis();
 httpd_sess_set_send_override(r->handle,httpd_req_to_sockfd(r),sendAll);
 auto result=route(r);
 httpMax=max(uint32_t(httpMax),uint32_t(millis()-start));
 return result;
}
// HTTPD can otherwise accept a partial send of the WebSocket payload.
int sendAll(httpd_handle_t,int fd,const char *buf,size_t len,int flags){
 uint32_t start=millis();
 size_t sent=0;
 while(sent<len){
  if(millis()-start>=900)return HTTPD_SOCK_ERR_TIMEOUT;
  int n=::send(fd,buf+sent,len-sent,flags|MSG_DONTWAIT);
  if(n<0&&(errno==EAGAIN||errno==EWOULDBLOCK||errno==EINTR)){delay(2);continue;}
  if(n<=0)return HTTPD_SOCK_ERR_FAIL;
  sent+=n;
 }
 return sent;
}
bool startServer(httpd_handle_t& server,bool ws){
 httpd_config_t config=HTTPD_DEFAULT_CONFIG();
 config.server_port=ws?81:80;config.ctrl_port=ws?32769:32768;
 config.stack_size=ws?6144:8192;config.max_uri_handlers=18;
 config.max_open_sockets=ws?2:5;config.lru_purge_enable=true;
 config.recv_wait_timeout=1;config.send_wait_timeout=1;
 config.core_id=0;
 config.open_fn=[](httpd_handle_t hd,int fd)->esp_err_t{
  timeval timeout={0,650000};int one=1;
  setsockopt(fd,SOL_SOCKET,SO_RCVTIMEO,&timeout,sizeof timeout);
  setsockopt(fd,SOL_SOCKET,SO_SNDTIMEO,&timeout,sizeof timeout);
  setsockopt(fd,IPPROTO_TCP,TCP_NODELAY,&one,sizeof one);
  return ESP_OK;
 };
 if(httpd_start(&server,&config)!=ESP_OK){server=nullptr;return false;}
 auto add=[&](const char *name,httpd_method_t method){
  httpd_uri_t u={};u.uri=name;u.method=method;u.handler=ws?liveRoute:dispatch;u.is_websocket=ws;
  return httpd_register_uri_handler(server,&u)==ESP_OK;
 };
 bool ok=true;
 if(ws)ok=add("/live",HTTP_GET);
 else{
  for(auto p:{"/","/health","/preview","/check","/network","/guests","/agent","/radio","/study","/perf"})ok&=add(p,HTTP_GET);
  for(auto p:{"/edit","/lcd","/network","/ota","/push","/radio","/study","/perf"})ok&=add(p,HTTP_POST);
 }
 if(!ok){httpd_stop(server);server=nullptr;}
 return ok;
}
void serviceNetwork(){
 static uint32_t lastTry=0,ip=0,nextStart=0,lastCheck=0;
 uint32_t now=millis();
 if(now-lastCheck<50)return;
 lastCheck=now;
 uint32_t addr=WiFi.status()==WL_CONNECTED?uint32_t(WiFi.localIP()):0;
 if(ip&&addr!=ip){
  if(stream){httpd_stop(stream);stream=nullptr;}
  if(api){httpd_stop(api);api=nullptr;}
  lastTry=now;ip=0;nextStart=now;
 }
 if(addr){
  ip=addr;
  if((int32_t)(now-nextStart)>=0){
   nextStart=now+3000;
   if(!api&&startServer(api,false)){restartsHTTP++;Serial.println(WiFi.localIP());}
   if(api&&!stream)startServer(stream,true);
  }
 }else{
  // The core handles connection failures including reason 205. Intervene
  // only if events stop, without interrupting an active DHCP negotiation.
  uint32_t event=lastEventMs;
  now=millis();
  if(now-lastTry<5000||now-event<5000)return;
  wifi_ap_record_t info;
  if(esp_wifi_sta_get_ap_info(&info)!=ESP_OK){
   lastTry=now;reconnects++;esp_wifi_connect();
  }else if(now-event>=30000&&now-lastTry>=30000){
   lastTry=now;reconnects++;WiFi.reconnect();
  }
 }
}
