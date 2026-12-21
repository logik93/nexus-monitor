#pragma once
#include <mbedtls/md.h>
String profile="101"; // mode (stock,HT20,b/g), request 19.5 dBm, allow UDP
volatile bool radioTrial=false;
uint32_t radioSince=0;
int udpFd=-1;
uint8_t token[8]={};
uint32_t seq=0,accepted=0;
bool sessionActive=false;
bool validRadio(String p){return p.length()==3&&p[0]>='0'&&p[0]<='2'&&(p[1]=='0'||p[1]=='1')&&(p[2]=='0'||p[2]=='1');}
void setupRadio(){
 if(prefs.isKey("radio"))profile=prefs.getString("radio","101");
 if(prefs.isKey("radioTry")){
  String candidate=prefs.getString("radioTry","");
  if(prefs.remove("radioTry")&&!trial&&validRadio(candidate)){
   profile=candidate;radioTrial=true;radioSince=millis();
  }
 }
 if(!validRadio(profile))profile="101";
 if(profile[0]!='0')esp_wifi_set_bandwidth(WIFI_IF_STA,WIFI_BW_HT20);
 if(profile[0]=='2')esp_wifi_set_protocol(WIFI_IF_STA,WIFI_PROTOCOL_11B|WIFI_PROTOCOL_11G);
 if(profile[1]=='1')WiFi.setTxPower(WIFI_POWER_19_5dBm);
 if(profile[2]!='1')return;
 int fd=socket(AF_INET,SOCK_DGRAM,IPPROTO_UDP);
 if(fd<0)return;
 sockaddr_in addr={};addr.sin_family=AF_INET;addr.sin_port=htons(49753);addr.sin_addr.s_addr=INADDR_ANY;
 if(bind(fd,(sockaddr*)&addr,sizeof addr)){close(fd);return;}
 udpFd=fd;
}
esp_err_t radioRoute(httpd_req_t *r){
 if(r->method==HTTP_GET){
  wifi_ps_type_t ps;wifi_bandwidth_t bw;uint8_t proto=0;int8_t power=0;
  bool known=esp_wifi_get_ps(&ps)==ESP_OK;
  bool band=esp_wifi_get_bandwidth(WIFI_IF_STA,&bw)==ESP_OK;
  esp_wifi_get_protocol(WIFI_IF_STA,&proto);esp_wifi_get_max_tx_power(&power);
  String msg=profile+" "+String(radioTrial?1:0)+"\nBSSID  "+WiFi.BSSIDstr()+"    RSSI  "+String(WiFi.RSSI())+" dBm    CH  "+String(WiFi.channel());
  msg+="\nPHY  ";msg+=(proto&WIFI_PROTOCOL_11N)?"b/g/n":"b/g";
  msg+="    BW  ";msg+=band?(bw==WIFI_BW_HT20?"20 MHz":"20/40 MHz"):"?";
  msg+="    PS  ";msg+=known?(ps==WIFI_PS_NONE?"OFF":"ON"):"?";
  msg+="    TX max  "+String(power*0.25f,2)+" dBm";
  {Lock lock;msg+="\nUDP  "+String(accepted)+"    Sesja  "+String(usbLive()?"USB":sessionActive?"UDP":"HTTP")+"    Przerwy  "+String(linkLosses)+"    Maks.  "+String(maxOutageMs)+" ms";}
  if(radioTrial)msg+="\nTEST    "+String((120000UL-min(120000UL,(unsigned long)(millis()-radioSince)))/1000)+" s";
  return reply(r,200,msg.c_str());
 }
 String p;if(trial||!receive(r,p,12))return reply(r,400);
 if(radioTrial){
  if(p=="undo")return rebootAfterReply(r);
  if(p!="confirm"||!prefs.putString("radio",profile))return reply(r,400);
  radioTrial=false;return reply(r,200,"OK");
 }
 
 if(!validRadio(p)||!prefs.putString("radioTry",p))return reply(r,400);
 return rebootAfterReply(r);
}
// Token changes at every successful Windows HTTP sync. No agent key in datagrams.
bool tag(const uint8_t* src,size_t len,uint8_t* mac){
 return mbedtls_md_hmac(mbedtls_md_info_from_type(MBEDTLS_MD_SHA256),(const uint8_t*)PUSH_KEY.c_str(),PUSH_KEY.length(),src,len,mac)==0;
}
void udpPoll(){
 if(udpFd<0)return;
 uint8_t b[81],digest[32];sockaddr_in from={};socklen_t n=sizeof from;
 int len=recvfrom(udpFd,b,sizeof b,MSG_DONTWAIT,(sockaddr*)&from,&n);
 if(len!=80||!tag(b,48,digest))return;
 unsigned diff=0;for(int i=0;i<32;i++)diff|=digest[i]^b[48+i];if(diff)return;
 uint32_t id;memcpy(&id,b+8,4);
 int a[13];for(int i=0;i<13;i++){a[i]=-1;if(i<9)memcpy(a+i,b+12+i*4,4);if(a[i]<-1||a[i]>4000000)return;}
 uint32_t interval;
 {
  Lock lock;if(!sessionActive||memcmp(token,b,8)||id<=seq)return;
  if(study.phase>=0)study.stats[study.phase].seqGaps+=id-seq-1;
  seq=id;accepted++;if(!usbLive()){study.receive(millis(),true);
  uint32_t now=millis();if(seen[0])recordGap(now-seen[0]);
  publishReading(0,a,now);}interval=rate();
 }
 memcpy(b+12,&interval,4);
 if(!tag(b,16,b+16)||sendto(udpFd,b,48,MSG_DONTWAIT,(sockaddr*)&from,n)!=48){
  Lock lock;if(study.phase>=0)study.stats[study.phase].sendErrors++;
 }
}
