#pragma once
#include <mbedtls/md.h>
String profile="091"; // LAB profile 5, stock PHY, UDP enabled
std::atomic<uint32_t> txMem{0},txAgain{0},txRetryOK{0},txOther{0},txLastErr{0},powerErrors{0};
std::atomic<int> txLimit{-1};
void applyPower(){
 // LAB2 requested 40 quarter-dBm. Both ESP32 SDKs read back 38.
 const int8_t power[]={0,78,34,44,52,60,68,74,76,40};
 int pos=profile[1]-'0';
 int8_t actual=0;
 bool ok=!pos||esp_wifi_set_max_tx_power(power[pos])==ESP_OK;
 bool read=esp_wifi_get_max_tx_power(&actual)==ESP_OK;
 txLimit=read?actual:-1;
 if(!ok||!read||(pos==9&&actual!=38))powerErrors++;
}
bool sendReply(int fd,const void* bytes,size_t size,sockaddr* dst,socklen_t len){
 for(int i=0;i<3;i++){
  int n=sendto(fd,bytes,size,MSG_DONTWAIT,dst,len);
  if(n==(int)size){if(i)txRetryOK++;return true;}
  int e=n<0?errno:EIO;txLastErr=e;
  if(e==ENOMEM)txMem++;
  else if(e==EAGAIN||e==EWOULDBLOCK||e==ENOBUFS)txAgain++;
  else {txOther++;return false;}
  if(i<2)delay(i?6:2);
 }
 return false;
}
volatile bool radioTrial=false;
uint32_t radioSince=0;
int udpFd=-1;
uint8_t token[8]={};
uint32_t seq=0,accepted=0;
bool sessionActive=false,modernSession=false;
bool webQuiet();
bool validRadio(String p){return p.length()==3&&p[0]>='0'&&p[0]<='2'&&(p[1]>='0'&&p[1]<='9')&&(p[2]=='0'||p[2]=='1');}
void applyRadio(){
 if(profile[0]!='0')esp_wifi_set_bandwidth(WIFI_IF_STA,WIFI_BW_HT20);
 if(profile[0]=='2')esp_wifi_set_protocol(WIFI_IF_STA,WIFI_PROTOCOL_11B|WIFI_PROTOCOL_11G);
 applyPower();
}
void setupRadio(){
 if(prefs.isKey("radio59"))profile=prefs.getString("radio59","091");
 else if(prefs.isKey("radio")){
  String old=prefs.getString("radio","");
  if(validRadio(old)){old[1]='9';profile=old;}
 }
 if(prefs.isKey("radioTry59")){
  String candidate=prefs.getString("radioTry59","");
  if(prefs.remove("radioTry59")&&!trial&&validRadio(candidate)){
   profile=candidate;radioTrial=true;radioSince=millis();
  }
 }
 if(!validRadio(profile))profile="091";
 applyRadio();
 if(profile[2]!='1')return;
 int fd=socket(AF_INET,SOCK_DGRAM,IPPROTO_UDP);
 if(fd<0)return;
 sockaddr_in addr={};addr.sin_family=AF_INET;addr.sin_port=htons(49753);addr.sin_addr.s_addr=INADDR_ANY;
 if(bind(fd,(sockaddr*)&addr,sizeof addr)){close(fd);return;}
 udpFd=fd;
}
esp_err_t radioRoute(Command *r){
 if(!r->write){
  wifi_ps_type_t ps;wifi_bandwidth_t bw;uint8_t proto=0;int8_t power=0;
  bool known=esp_wifi_get_ps(&ps)==ESP_OK;
  bool band=esp_wifi_get_bandwidth(WIFI_IF_STA,&bw)==ESP_OK;
  esp_wifi_get_protocol(WIFI_IF_STA,&proto);esp_wifi_get_max_tx_power(&power);
  String msg=profile+" "+String(radioTrial?1:0)+"\nBSSID  "+WiFi.BSSIDstr()+"    RSSI  "+String(WiFi.RSSI())+" dBm    CH  "+String(WiFi.channel());
  msg+="\nPHY  ";msg+=(proto&WIFI_PROTOCOL_11N)?"b/g/n":"b/g";
  msg+="    BW  ";msg+=band?(bw==WIFI_BW_HT20?"20 MHz":"20/40 MHz"):"?";
  msg+="    PS  ";msg+=known?(ps==WIFI_PS_NONE?"OFF":"ON"):"?";
  msg+="    TX max  "+String(power*0.25f,2)+" dBm";
  {Lock lock;msg+="\nUDP  "+String(accepted)+"    Sesja  "+String(usbLive()?"USB":sessionActive?"UDP":"TCP")+"    Przerwy  "+String(linkLosses)+"    Maks.  "+String(maxOutageMs)+" ms";}
  if(!radioTrial)msg+="\nUDP ENOMEM  "+String(txMem.load())+"   Retry OK  "+String(txRetryOK.load())+"   TX err  "+String(txLastErr.load());
 if(radioTrial)msg+="\nTEST    "+String((120000UL-min(120000UL,(unsigned long)(millis()-radioSince)))/1000)+" s";
  return reply(r,200,msg.c_str());
 }
 String p;if(trial||!receive(r,p,12))return reply(r,400);
 if(radioTrial){
  if(p=="undo")return rebootAfterReply(r);
  if(p!="confirm"||!prefs.putString("radio59",profile))return reply(r,400);
  radioTrial=false;return reply(r,200,"OK");
 }
 
 if(!validRadio(p)||!prefs.putString("radioTry59",p))return reply(r,400);
 return rebootAfterReply(r);
}
// UDP and native TCP share no sessions.
bool tag(const uint8_t* src,size_t len,uint8_t* mac){
 return mbedtls_md_hmac(mbedtls_md_info_from_type(MBEDTLS_MD_SHA256),(const uint8_t*)PUSH_KEY.c_str(),PUSH_KEY.length(),src,len,mac)==0;
}
void udpPoll(){
 if(udpFd<0)return;
 uint8_t b[81],digest[32];sockaddr_in from={};socklen_t n=sizeof from;
 int len=recvfrom(udpFd,b,sizeof b,MSG_DONTWAIT,(sockaddr*)&from,&n);
 // A signed discovery exchanges a nonce for a new pending ticket.
 // An old hello cannot replace an active session without a fresh signed sample.
 static uint8_t pendingToken[8];static uint32_t issued=0;static bool offered=false;
 if(len==52&&!memcmp(b,"NX7?",4)){
  if(!tag(b,20,digest))return;
  unsigned bad=0;for(int i=0;i<32;i++)bad|=digest[i]^b[20+i];if(bad)return;
  if(offered&&millis()-issued<300)return;
  esp_fill_random(pendingToken,8);issued=millis();offered=true;
  {Lock lock;b[3]=webQuiet()?'-':'!';}memcpy(b+20,pendingToken,8);
  if(tag(b,28,b+28))sendReply(udpFd,b,60,(sockaddr*)&from,n);
  return;
 }
 if(len!=80||!tag(b,48,digest))return;
 unsigned diff=0;for(int i=0;i<32;i++)diff|=digest[i]^b[48+i];if(diff)return;
 uint32_t id;memcpy(&id,b+8,4);
 int a[13];for(int i=0;i<13;i++){a[i]=-1;if(i<9)memcpy(a+i,b+12+i*4,4);if(a[i]<-1||a[i]>4000000)return;}
 uint32_t interval;
 {
  Lock lock;udpInputs++;
  if(offered&&millis()-issued<5000&&id>0&&!memcmp(pendingToken,b,8)){
   memcpy(token,b,8);offered=false;sessionActive=true;modernSession=true;seq=0;
  }
  if(!sessionActive||memcmp(token,b,8)||id<=seq)return;
  networkInput();
  if(study.phase>=0)study.stats[study.phase].seqGaps+=id-seq-1;
  seq=id;accepted++;if(!usbLive()){study.receive(millis(),true);
  uint32_t now=millis();if(seen[0])recordGap(now-seen[0]);
  publishReading(0,a,now);}interval=rate();if(modernSession&&webQuiet())interval|=0x80000000u;
 }
 memcpy(b+12,&interval,4);
 if(!tag(b,16,b+16)||!sendReply(udpFd,b,48,(sockaddr*)&from,n)){
  Lock lock;ackFail++;if(study.phase>=0)study.stats[study.phase].sendErrors++;
 }
}
