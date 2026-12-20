#include <esp_ota_ops.h>
#include <esp_partition.h>
const char signature[]="NEXUS-IDEASPARK-135-V5";
String netSetting;
bool trial=false;
uint32_t trialStart;
bool panelAuth(){return web.header("X-Panel")=="1"&&web.authenticate("admin",ADMIN_PASS.c_str());}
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
esp_ota_handle_t ota;
const esp_partition_t *target=nullptr;
bool uploading=false,validImage=false,matched=false;
size_t bytesIn=0,expected=0;
void stopUpload(){
 if(uploading)esp_ota_abort(ota);
 uploading=false;validImage=false;
}
void receiveOTA(){
 HTTPUpload &u=web.upload();
 if(u.status==UPLOAD_FILE_START){
 stopUpload();matched=false;bytesIn=0;
 if(!panelAuth()||trial||!u.filename.endsWith(".bin"))return;
 expected=web.header("X-Size").toInt();
 target=esp_ota_get_next_update_partition(nullptr);
 if(target&&expected>=65536&&expected<=target->size)uploading=esp_ota_begin(target,expected,&ota)==ESP_OK;
 }else if(u.status==UPLOAD_FILE_ABORTED){stopUpload();}
 else if(uploading&&u.status==UPLOAD_FILE_WRITE){
 if(!u.currentSize)return;
 if((!bytesIn&&u.buf[0]!=0xe9)||bytesIn+u.currentSize>expected||esp_ota_write(ota,u.buf,u.currentSize)!=ESP_OK){stopUpload();return;}
 static size_t pos;
 if(!bytesIn)pos=0;
 for(size_t i=0;i<u.currentSize&&!matched;i++){
 if(u.buf[i]==signature[pos])pos++;else pos=u.buf[i]==signature[0]?1:0;
 if(pos==sizeof(signature)-1)matched=true;
 }
 bytesIn+=u.currentSize;
 }else if(uploading&&u.status==UPLOAD_FILE_END){
 uploading=false;
 validImage=esp_ota_end(ota)==ESP_OK&&bytesIn==expected&&matched;
 }
}
void rebootAfterReply(){web.send(200,"text/plain","OK");delay(500);ESP.restart();}
void adminRoutes(){
 web.on("/network",HTTP_GET,[]{if(!auth())return;
 web.send(200,"text/plain",WiFi.localIP().toString()+","+WiFi.gatewayIP().toString()+","+WiFi.subnetMask().toString()+","+(trial?"trial":"saved")+","+(netSetting=="dhcp"?"dhcp":"static"));});
 web.on("/network",HTTP_POST,[]{
 if(!panelAuth())return web.send(403);
 String v=web.arg("plain");IPAddress a,b,c;
 if(v=="confirm"&&trial){if(!prefs.putString("net5",netSetting))return web.send(500);trial=false;return web.send(200,"text/plain","OK");}
 if(trial||v.length()>48||(v!="dhcp"&&!parseIP(v,a,b,c)))return web.send(400);
 if(!prefs.putString("try5",v))return web.send(500);
 rebootAfterReply();});
 web.on("/ota",HTTP_POST,[]{
 if(!panelAuth()||trial||!validImage){stopUpload();return web.send(400,"text/plain","Invalid upload");}
 validImage=false;if(esp_ota_set_boot_partition(target)!=ESP_OK)return web.send(500);
 rebootAfterReply();},receiveOTA);
}
