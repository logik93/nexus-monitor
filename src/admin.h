#include <esp_ota_ops.h>
#include <esp_partition.h>
const char signature[]="NEXUS-IDEASPARK-135-V5";
String netSetting;
volatile bool trial=false;
uint32_t trialStart;
bool parseIP(String v,IPAddress& ip,IPAddress& gw,IPAddress& mask){
 int i=v.indexOf(','),j=v.lastIndexOf(',');
 if(i<1||j<=i||!ip.fromString(v.substring(0,i))||!gw.fromString(v.substring(i+1,j))||!mask.fromString(v.substring(j+1)))return false;
 if(!(ip[0]==10||(ip[0]==192&&ip[1]==168)||(ip[0]==172&&ip[1]>=16&&ip[1]<32)))return false;
 uint32_t m=0,a=0,b=0;
 for(int k=0;k<4;k++){m=m*256+mask[k];a=a*256+ip[k];b=b*256+gw[k];}
 uint32_t host=~m;
 return host>=3&&host<=0xffffff&&!(host&(host+1))&&(a&m)==(b&m)&&a!=b&&(a&host)&&(b&host)&&(a&host)!=host&&(b&host)!=host;
}
void networkBoot(){
 netSetting=prefs.getString("net5","dhcp");
 if(prefs.isKey("try5")){
 netSetting=prefs.getString("try5","dhcp");prefs.remove("try5");trial=true;trialStart=millis();
 }
 IPAddress ip,gw,mask;
 if(parseIP(netSetting,ip,gw,mask))WiFi.config(ip,gw,mask,gw);
}
// 5.1 sends a raw app image. Only the inactive OTA partition is written.
esp_err_t rebootAfterReply(httpd_req_t *r){
 reply(r,200,"OK");delay(500);ESP.restart();return ESP_OK;
}
esp_err_t receiveOTA(httpd_req_t *r){
 const auto *target=esp_ota_get_next_update_partition(nullptr);
 if(trial||!target||r->content_len<65536||r->content_len>target->size||
    header(r,"X-Size").toInt()!=r->content_len)return reply(r,400);
 esp_ota_handle_t ota;
 if(esp_ota_begin(target,OTA_WITH_SEQUENTIAL_WRITES,&ota)!=ESP_OK)return reply(r,500);
 static char buf[2048];
 size_t pos=0,bytes=0;bool matched=false;
 uint32_t start=millis();
 while(bytes<r->content_len){
  int n=httpd_req_recv(r,buf,min(sizeof buf,r->content_len-bytes));
  if(n<=0||millis()-start>110000||(!bytes&&(uint8_t)buf[0]!=0xe9)||esp_ota_write(ota,buf,n)!=ESP_OK){
   esp_ota_abort(ota);return reply(r,400,"Invalid upload");
  }
  for(int i=0;i<n&&!matched;i++){
   if(buf[i]==signature[pos])pos++;else pos=buf[i]==signature[0]?1:0;
   matched=pos==sizeof(signature)-1;
  }
  bytes+=n;
 }
 if(esp_ota_end(ota)!=ESP_OK||!matched)return reply(r,400,"Invalid image");
 if(esp_ota_set_boot_partition(target)!=ESP_OK)return reply(r,500);
 return rebootAfterReply(r);
}
esp_err_t networkRoute(httpd_req_t *r){
 if(r->method==HTTP_GET){
  httpd_resp_set_hdr(r,"X-Live-Key",sessionKey.c_str());
  String value=WiFi.localIP().toString()+","+WiFi.gatewayIP().toString()+","+WiFi.subnetMask().toString()+","+(trial?"trial":"saved")+","+(netSetting=="dhcp"?"dhcp":"static");
  return reply(r,200,value.c_str());
 }
 String v;IPAddress a,b,c;
 if(!receive(r,v,48))return reply(r,400);
 if(v=="confirm"&&trial){
  if(!prefs.putString("net5",netSetting))return reply(r,500);
  trial=false;return reply(r,200,"OK");
 }
 if(trial||(v!="dhcp"&&!parseIP(v,a,b,c)))return reply(r,400);
 if(!prefs.putString("try5",v))return reply(r,500);
 return rebootAfterReply(r);
}
