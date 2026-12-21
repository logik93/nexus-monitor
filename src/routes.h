int sendAll(httpd_handle_t,int,const char *,size_t,int);
#include "probe.h"
#include "live.h"
#include "radio.h"
#include "webtest.h"
esp_err_t push(Command*r){
 String body;
 int id=r->op-21;
 if(id<0||!receive(r,body,1800))return reply(r,400);
 int a[13]={};
 int n=sscanf(body.c_str(),"%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",a,a+1,a+2,a+3,a+4,a+5,a+6,a+7,a+8,a+9,a+10,a+11,a+12);
 if(n!=9&&n!=13)return reply(r,400);
 for(int i=n;i<13;i++)a[i]=-1;
 for(int val:a)if(val< -1||val>4000000)return reply(r,400);
 uint32_t gap=0;
 {
  Lock lock;
  if(id==1){int pos=body.indexOf(10);guestList=pos<0?String(""):body.substring(pos+1);}
  uint32_t now=millis();
  if(id==0&&!usbLive()&&seen[0]){gap=now-seen[0];recordGap(gap);}
  if(id==0){
   if(!usbLive())study.receive(now,false);
  }
  if(id||!usbLive()){publishReading(id,a,now);}
  r->interval=rate();
 }
 return reply(r,200,"ok");
}
esp_err_t health(Command *r){
 static char msg[1856]; // serialized by nativeWorker
 {
 Lock lock;
 snprintf(msg,sizeof(msg),"NEXUS OK v6.1.0 core=%d up=%lu reset=%d KEY21=%d actions=%lu page=%s mode=%s BL=%d win=%d pve=%d vm=%d GPIO4=%d low21=%lu low4=%lu rssi=%d drops=%u reason=%u retries=%u starts=%u frames=%u frameErrors=%u heap=%u minHeap=%u winAgeMs=%u winGapMaxMs=%u httpMaxMs=%u wsMaxMs=%u drawMaxMs=%u largest=%u losses=%u joinFails=%u lossReason=%u lastDownMs=%u maxDownMs=%u channel=%d udpOK=%u udpSeq=%u gapBarsMs=%u gapChartsMs=%u renderBarsMs=%u renderChartsMs=%u avgRowsBars=%u avgRowsCharts=%u spiMaxMs=%u initMaxMs=%u udpTask=%d pollMaxMs=%u usbOK=%u usbLive=%d",ESP_ARDUINO_VERSION_MAJOR,millis()/1000,int(esp_reset_reason()),digitalRead(21),(unsigned long)keyCount,page?"PVE":"WIN",networkScreen?"network":charts?"charts":"bars",digitalRead(TFT_BL),live(0),live(1),live(2),digitalRead(4),(unsigned long)edges21,(unsigned long)edges4,WiFi.RSSI(),wifiDrops,reasonCode,reconnects,restartsHTTP,frames,frameErrors,ESP.getFreeHeap(),ESP.getMinFreeHeap(),seen[0]?millis()-seen[0]:0,winMaxGap,httpMax,wsMax,drawMax,ESP.getMaxAllocHeap(),linkLosses,failedJoins,lastLossReason,lastOutageMs,maxOutageMs,WiFi.channel(),accepted,seq,gapMs[0],gapMs[1],renderMs[0],renderMs[1],rowTotal[0]/max(uint32_t(1),drawCount[0]),rowTotal[1]/max(uint32_t(1),drawCount[1]),spiMax,initMax,udpWorker,pollMax,usbCount,usbLive());
 }
 size_t used=strlen(msg);
 snprintf(msg+used,sizeof(msg)-used," flashKiB=%u psramKiB=%u cpuMHz=%u flashMHz=%u lcdMHz=%u heapOK=%d stackLCD=%u stackNet=%u stackUSB=%u stackUDP=%u stackHTTP=%u lostSec=%u",
 chipBytes/1024,ESP.getPsramSize()/1024,getCpuFrequencyMhz(),flashHz/1000000,unsigned(nexusSpiHz/1000000),
 heap_caps_check_integrity_all(false),reserveBytes(renderTask),reserveBytes(watchTask),reserveBytes(usbTask),reserveBytes(udpTask),reserveBytes(xTaskGetCurrentTaskHandle()),lostSec);
 used=strlen(msg);
 {Lock l;snprintf(msg+used,sizeof(msg)-used," gwOK=%u gwMiss=%u gwRun=%u gwMax=%u gwFix=%u fixSec=%u gwErr=%u httpIn=%u tcpFail=%u udpIn=%u ackFail=%u",
 gwProbe.ok,gwProbe.miss,gwProbe.run,gwProbe.longest,gwProbe.kicks,gwProbe.last/1000,probeErrors.load(),tcpRequests,tcpFail,udpInputs,ackFail);}
 used=strlen(msg);
 {Lock l;snprintf(msg+used,sizeof(msg)-used," arp=%u arpTx=%u arpChanges=%u arpErr=%u radioCycles=%u authFails=%u authCode=%u beaconFails=%u logErr=%u",
 arpState.load(),arpTx.load(),arpChanged.load(),arpErrors.load(),gwProbe.hard,authFailures,authCode,beaconFailures,logErrors);}
 used=strlen(msg);snprintf(msg+used,sizeof(msg)-used," nativeOK=%u nativeErr=%u www=%u",calls58.load(),failed58.load(),unsigned(api!=nullptr));
 used=strlen(msg);snprintf(msg+used,sizeof(msg)-used," txDbm=%.2f powerErr=%u udpMem=%u udpBusy=%u udpOther=%u retryOK=%u udpErrno=%u",txLimit.load()*0.25,powerErrors.load(),txMem.load(),txAgain.load(),txOther.load(),txRetryOK.load(),txLastErr.load());
 return reply(r,200,msg);
}
std::atomic_flag controlBusy=ATOMIC_FLAG_INIT;
struct ControlGuard{
 bool held;
 ControlGuard(bool lock):held(lock&&!controlBusy.test_and_set()){}
 ~ControlGuard(){if(held)controlBusy.clear();}
};
esp_err_t nativeRoute(Command *r){
 bool guarded=!r->agent && (r->write||r->op==4||r->op==11);
 ControlGuard exclusive(guarded);
 if(guarded&&!exclusive.held)return reply(r,503);
 if(!r->agent&&r->op==14){
  String v;if(r->webRequest||!r->write||trial||radioTrial||!receive(r,v,49)||v.length()<13)return reply(r,400);
  bool www=v[0]=='W';if(!www&&v[0]!='N')return reply(r,400);
  String pass=v.substring(1);
  for(unsigned i=0;i<pass.length();i++)if(pass[i]<33||pass[i]>126)return reply(r,400);
  if(pass==ADMIN_PASS||pass==viewCode)return reply(r,400);
  const char* field=www?"webPass6":"pass";
  if(prefs.putString(field,pass)!=pass.length()||prefs.getString(field,"")!=pass)return reply(r,500);
  if(www)prefs.putBool("customWeb",true);
  return rebootAfterReply(r);
 }
 if(r->agent){
  if(r->op==20){bool ok;{Lock l;ok=live(0);}return reply(r,200,ok?"WIN LIVE":"NEXUS READY");}
  if(r->op==24||r->op==25){
   String v;if(!receive(r,v,160)||!acceptTraffic(r->op-24,v))return reply(r,400);
   return reply(r,200,"ok");
  }
  return push(r);
 }
 static const char* names[]={"","/preview","/edit","/lcd","/health","/guests","/faults","/webtest","/perf","/study","/radio","/network","/ota","/www","/pause"};
 String path=names[r->op];
 if(path=="/health")return health(r);
 if(path=="/webtest"){String s=webResult();return reply(r,200,s.c_str());}
 if(path=="/www"||path=="/pause"){
  if(r->write){
   String v;if(trial||radioTrial||!receive(r,v,3))return reply(r,400);
   if(r->webRequest&&v!="10"&&v!="30")return reply(r,400);
   if(v=="on"||v=="off"){
    bool enable=v=="on";
    if(!prefs.putBool("web58",enable))return reply(r,500);
    {Lock l;webEnabled=enable;wakeWeb=enable&&webQuiet();
     if(!enable){if(web.phase==WebSwitch::Online)web.schedule(millis(),0);web.duration=0;}}
   }else if(v=="10"||v=="30"){
    bool ok;{Lock l;wakeWeb=false;ok=webEnabled&&web.schedule(millis(),v.toInt());}
    if(!ok)return reply(r,503);
   }else return reply(r,400);
  }
  if(r->webRequest)return reply(r,200,"OK");
  bool on;{Lock l;on=webEnabled&&(!webQuiet()||wakeWeb);}
  String s=on?String("Panel WWW  •  http://")+WiFi.localIP().toString()+"/\nLogin: view     Hasło: "+(prefs.getBool("customWeb",false)?String("(własne)"):viewCode)+"\nHasło pozostaje po restarcie.":String("Panel WWW wyłączony. Aplikacja działa przez TCP 49754.");
  return reply(r,200,s.c_str());
 }
 if(path=="/faults"){String s=faultList();return reply(r,200,s.c_str());}
 if(path=="/perf"){
  if(r->write){
   String value;if(!receive(r,value,4))return reply(r,400);
   if(value=="s10"||value=="s20"||value=="s40"){
    Action a={};value.toCharArray(a.value,sizeof a.value);
    return reply(r,xQueueSend(actions,&a,0)==pdTRUE?200:503,"SPI");
   }
   if(!(value=="0"||value=="500"||value=="1000"||value=="2000"))return reply(r,400);
   {Lock lock;lcdPeriod=value.toInt();}
   return reply(r,200,"OK");
  }
  char buf[640];int a,b;uint32_t w,d,s,hz;
  {Lock lock;a=busyPct[0];b=busyPct[1];hz=nexusSpiHz;w=waitPeak;d=drawMax;s=spiMax;}

  snprintf(buf,sizeof buf,"Core 0   %d %%   (szacunek)\nCore 1   %d %%   (szacunek)\nRAM wolny   %u B    minimum   %u B\nNajwiększy blok   %u B\nRysowanie maks.   %u ms\nSPI maks.   %u ms\nMutex danych maks.   %u us\nPrzerwa obsługi UDP maks.   %u ms\nWi-Fi   %d dBm    LCD SPI %u MHz",a,b,ESP.getFreeHeap(),ESP.getMinFreeHeap(),ESP.getMaxAllocHeap(),d,s,w,pollMax,WiFi.RSSI(),unsigned(hz/1000000));
  return reply(r,200,buf);
 }
 if(path=="/study"){
  if(!r->write){
   String report;{Lock lock;report=study.report();}
   return reply(r,200,report.c_str());
  }
  String v;if(trial||radioTrial||!receive(r,v,12)||(v!="start"&&v!="bars"&&v!="stop"))return reply(r,400);
  if(v!="stop"){bool active;{Lock lock;active=study.phase>=0;}if(active)return reply(r,503);}
  Action a={};strcpy(a.value,v=="start"?"studyStart":v=="bars"?"studyBars":"studyStop");
  if(xQueueSend(actions,&a,0)!=pdTRUE)return reply(r,503);
  return reply(r,200,"OK");
 }
 if(r->write){bool active;{Lock lock;active=study.phase>=0;}if(active)return reply(r,503);}
 if(path=="/radio")return radioRoute(r);
 if(radioTrial&&r->write&&(path=="/ota"||path=="/network"))return reply(r,400);
 if(path=="/network")return networkRoute(r);
 if(path=="/ota"){
  bool skip;
  {Lock l;skip=kicking;if(!skip)updating=true;}
  if(skip)return reply(r,503);
  auto result=receiveOTA(r);
  {Lock l;updating=false;networkInput();}
  return result;
 }
 if(path=="/preview"){
  String extra;{Lock lock;extra=cfg.substring(21);}
  r->extra=extra;return snapshot(nullptr,0,r);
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
  if(!receive(r,v,33))return reply(r,400);
  if(v.length()==21){Lock lock;v+=cfg.substring(21);}
  if(v!="flip"&&v!="charts"&&!validLayout(v))return reply(r,400);
 }
 if(!uxQueueSpacesAvailable(actions))return reply(r,503);
 if(v.length()==33&&!prefs.putString("layout55",v))return reply(r,500);
 Action a={};v.toCharArray(a.value,sizeof a.value);
 if(xQueueSend(actions,&a,0)!=pdTRUE)return reply(r,503);
 return reply(r,200,"ok");
}
esp_err_t dispatch(httpd_req_t *r){
 uint32_t start=millis();
 httpd_sess_set_send_override(r->handle,httpd_req_to_sockfd(r),sendAll);
 {Lock l;networkInput();tcpRequests++;}
 if(authValue.length()<24||header(r,"Authorization")!=authValue)return reply(r,401);
 httpd_resp_set_hdr(r,"X-Frame-Options","DENY");
 httpd_resp_set_hdr(r,"X-Content-Type-Options","nosniff");
 esp_err_t result;
 if(!strcmp(r->uri,"/preview"))result=snapshot(r,0,nullptr);
 else if(!strcmp(r->uri,"/")){
  httpd_resp_set_type(r,"text/html; charset=utf-8");httpd_resp_set_hdr(r,"Cache-Control","no-store");
  result=httpd_resp_send(r,panel,sizeof(panel)-1);
 }else{
  Command cmd(-1);cmd.webRequest=r;cmd.op=uintptr_t(r->user_ctx);
  cmd.write=r->method==HTTP_POST;cmd.size=r->content_len;
  if(cmd.write&&(header(r,"X-Panel")!="1"||!cmd.size||cmd.size>48))return reply(r,403);
  if(!cmd.write&&cmd.size)return reply(r,400);
  if(cmd.op==8){const char* interval=lcdPeriod==500?"500":lcdPeriod==1000?"1000":lcdPeriod==2000?"2000":"0";httpd_resp_set_hdr(r,"X-LCD-Ms",interval);}
  result=nativeRoute(&cmd);
 }
 httpMax=max(uint32_t(httpMax),uint32_t(millis()-start));
 return result;
}
// HTTPD can otherwise accept a partial send of the WebSocket payload.
int sendAll(httpd_handle_t,int fd,const char *buf,size_t len,int flags){
 uint32_t start=millis();
 size_t sent=0;
 while(sent<len){
  if(millis()-start>=900){Lock l;tcpFail++;return HTTPD_SOCK_ERR_TIMEOUT;}
  int n=::send(fd,buf+sent,len-sent,flags|MSG_DONTWAIT);
  if(n<0&&(errno==EAGAIN||errno==EWOULDBLOCK||errno==EINTR)){delay(2);continue;}
  if(n<=0){Lock l;tcpFail++;return HTTPD_SOCK_ERR_FAIL;}
  sent+=n;
 }
 return sent;
}
bool startServer(httpd_handle_t& server){
 httpd_config_t config=HTTPD_DEFAULT_CONFIG();
 config.server_port=80;config.stack_size=10240;config.max_uri_handlers=15;
 config.max_open_sockets=3;config.lru_purge_enable=true;
 config.recv_wait_timeout=1;config.send_wait_timeout=1;config.core_id=0;
 if(httpd_start(&server,&config)!=ESP_OK){server=nullptr;return false;}
 auto add=[&](const char* path,httpd_method_t method,uintptr_t op){
  httpd_uri_t u={};u.uri=path;u.method=method;u.handler=dispatch;u.user_ctx=(void*)op;
  return httpd_register_uri_handler(server,&u)==ESP_OK;
 };
 if(!(add("/",HTTP_GET,0)&&add("/preview",HTTP_GET,1)&&add("/edit",HTTP_POST,2)&&add("/lcd",HTTP_POST,3)
  &&add("/health",HTTP_GET,4)&&add("/guests",HTTP_GET,5)&&add("/webtest",HTTP_GET,7)
  &&add("/perf",HTTP_GET,8)&&add("/perf",HTTP_POST,8)&&add("/network",HTTP_GET,11)
  &&add("/network",HTTP_POST,11)&&add("/faults",HTTP_GET,6)&&add("/webtest",HTTP_POST,13))){
  httpd_stop(server);server=nullptr;return false;
 }
 return true;
}
#include "native.h"
void serviceNetwork(){
 static uint32_t lastTry=0,ip=0,nextStart=0,lastCheck=0,handled=0;
 uint32_t now=millis();
 if(now-lastCheck<50)return;
 lastCheck=now;
 uint32_t addr=WiFi.status()==WL_CONNECTED?uint32_t(WiFi.localIP()):0;
 // Even a short disconnect invalidates sockets when DHCP returns the same IP.
 uint32_t generation=linkLosses;
 monitorPath(now,addr,generation);
 bool suspended=serviceWeb();
 if(ip&&(addr!=ip||generation!=handled)){
  if(stream){httpd_stop(stream);stream=nullptr;}
  if(api){httpd_stop(api);api=nullptr;}
  lastTry=now;ip=0;nextStart=now;
 }
 if(addr){
  handled=generation;ip=addr;
  if(suspended){nextStart=0;return;}
  if((int32_t)(now-nextStart)>=0||!nextStart){
   nextStart=now+3000;
   if(!api&&startServer(api)){restartsHTTP++;Serial.println(WiFi.localIP());}

  }
 }else{
  // The core handles connection failures including reason 205. Intervene
  // only if events stop, without interrupting an active DHCP negotiation.
  uint32_t event=lastEventMs;
  now=millis();
  if(now-lastTry<5000||int32_t(now-event)<5000)return;
  wifi_ap_record_t info;
  if(esp_wifi_sta_get_ap_info(&info)!=ESP_OK){
   lastTry=now;reconnects++;esp_wifi_connect();
  }else if(now-event>=30000&&now-lastTry>=30000){
   lastTry=now;reconnects++;WiFi.reconnect();
  }
 }
}
