#include <Arduino.h>
#include <WiFi.h>
#include <WebServer.h>
#include <Preferences.h>
#include <SPI.h>
#include "config.h"
#include "glyphs.h"
#include "panel.h"
WebServer web(80);
Preferences prefs;
uint16_t *fb;
int dataSet[3][9];
uint32_t seen[3]={};
int page=0;
String cfg;
int rate(){return 500+250*(cfg[11]-48);}
String gb(int n){
 int x=(n*10+512)/1024;
 return String(x/10)+(x%10?String(",")+String(x%10):String(""));
}
uint32_t lastPage;
const char* labels[]={"CPU","RAM","CPU TEMP","GPU","GPU TEMP","VRAM","VRAM MAX","POWER"};
const char* units[]={"%","%"," C","%"," C"," MB"," MB"," W"};
uint16_t colors[]={0x56ff,0xfb87,0x5755,0xc49f};
void cmd(int code,std::initializer_list<uint8_t> bytes={}){
 digitalWrite(2,LOW);SPI.transfer(code);digitalWrite(2,HIGH);for(auto b:bytes)SPI.transfer(b);
}
void initLCD(){
 for(int pin:{2,4,15,32})pinMode(pin,OUTPUT);
 digitalWrite(15,HIGH);digitalWrite(32,HIGH);
 SPI.begin(18,-1,23,-1);SPI.beginTransaction(SPISettings(40000000,MSBFIRST,SPI_MODE0));
 digitalWrite(4,LOW);delay(30);digitalWrite(4,HIGH);delay(150);
 digitalWrite(15,LOW);cmd(1);delay(150);cmd(0x11);delay(130);
 cmd(0x3a,{0x55});cmd(0x36,{0x60});cmd(0x21);cmd(0x13);cmd(0x29);delay(30);digitalWrite(15,HIGH);
}
void box(int x,int y,int w,int h,uint16_t c){
 for(int j=y;j<y+h;j++)for(int i=x;i<x+w;i++)if(i>=0&&i<240&&j>=0&&j<135)fb[j*240+i]=__builtin_bswap16(c);
}
void label(int x,int y,String s,uint16_t c,bool right=false){
 if(right)for(unsigned k=0;k<s.length();k++)x-=glyphs[s[k]-32][0];
 for(unsigned k=0;k<s.length();k++){
 auto g=glyphs[s[k]-32];for(int j=0;j<16;j++)for(int i=0;i<24;i++)if(g[1+j*3+i/8]&(128>>(i%8)))box(x+i,y+j,1,1,c);
 x+=g[0];}
}
bool live(int i){return seen[i]&&millis()-seen[i]<12000;}
bool charts=false;
uint8_t history[2][8][113];
int cursor=0;
int ceiling(int m,int id){return m==1?dataSet[id][8]:(m==5||m==6)?dataSet[id][6]:m==7?200:100;}
void sample(){
 for(int h=0;h<2;h++)for(int m=0;m<8;m++){
 int id=h&&m>=3?2:h, v=dataSet[id][m],top=ceiling(m,id);
 history[h][m][cursor]=live(id)&&v>=0&&top>0?min(100,v*100/top):255;
 }
 cursor=(cursor+1)%113;
}
void plot(int y,int m,uint16_t color){
 int prev=-1;
 for(int k=0;k<113;k++){
 int n=history[page][m][(cursor+k)%113];
 for(int j=0;j<2;j++){
 int x=7+k*2+j;
 if(n!=255&&(j||prev>=0)){
 int a=(!j&&prev>=0)?(prev+n)/2:n;
 int b=j&&prev>=0?(prev+n)/2:prev>=0?prev:a;
 int height=a*29/100,old=b*29/100;
 for(int z=0;z<=height;z++){
 int f=7+z/2;
 box(x,y-z,1,1,(((color>>11)*f/32)<<11)|((((color>>5)&63)*f/32)<<5)|((color&31)*f/32));
 }
 box(x,y-max(height,old)-1,1,2+abs(height-old),color);
 }
 if(x%4==0)for(int z=0;z<30;z+=14)box(x,y-z,1,1,0x4209);
 }
 prev=n==255?-1:n;
 }
 if(prev>=0)box(231,y-prev*29/100-2,4,4,0xffff);
}
void draw(){
 box(0,0,240,135,0x0842);
 int base=page*5;uint16_t accent=colors[cfg[base+4]-48];
 label(7,4,page?"PROXMOX":"WIN 11",accent);
 label(233,4,WiFi.status()!=WL_CONNECTED?"NO WIFI":!live(page)?"OFFLINE":page&&!live(2)?"VM OFF":"LIVE",live(page)?0xffff:0xf986,true);
 for(int i=0;i<(charts?2:4);i++){
 int m=cfg[charts?12+page*2+i:base+i]-48,y=charts?23+56*i:28+26*i,id=page&&m>=3?2:page;
 int v=live(id)?dataSet[id][m]:-1;
 label(7,y,labels[m],0xbdf7);String value=v<0?String("--"):String(v)+units[m];
 if(m==1&&v>=0){int t=dataSet[id][8];value=gb(v)+" GB z "+String((t+512)/1024)+" GB";
 int w=0;for(unsigned k=0;k<value.length();k++)w+=glyphs[value[k]-32][0];
 if(w>169)value=gb(v)+"/"+String((t+512)/1024)+" GB";}
 label(233,y,value,0xffff,true);
 if(charts){plot(y+49,m,i?(accent==0x5755?0xc49f:0x5755):accent);continue;}
 int maxV=ceiling(m,id);
 box(7,y+18,226,3,0x2125);
 if(v>=0&&maxV>0)box(7,y+18,min(226,226*v/maxV),3,(m==2||m==4)&&v>=80?0xf986:accent);
 }
 digitalWrite(15,LOW);cmd(0x2a,{0,40,1,23});cmd(0x2b,{0,53,0,187});cmd(0x2c);
 SPI.writeBytes((uint8_t*)fb,64800);digitalWrite(15,HIGH);
}
bool auth(){if(web.authenticate("admin",ADMIN_PASS.c_str()))return true;web.requestAuthentication();return false;}
void flip(){page=1-page;lastPage=millis();draw();}
void setup(){
 Serial.begin(115200);pinMode(21,INPUT_PULLUP);fb=(uint16_t*)malloc(64800);if(!fb)abort();
 prefs.begin("nexus",false);cfg=prefs.getString("layout","0134001341020303");
 if(cfg.length()!=16)cfg="0134001341020303";memset(history,255,sizeof history);initLCD();draw();
 WIFI_NAME=prefs.getString("ssid","");WIFI_PASS=prefs.getString("wifi","");ADMIN_PASS=prefs.getString("pass","");PUSH_KEY=prefs.getString("key","");
 while(WIFI_NAME==""||digitalRead(21)==LOW||ADMIN_PASS.length()<12||PUSH_KEY.length()<16){
 box(0,0,240,135,0x0842);label(16,54,"USB SETUP",0x56ff);
 digitalWrite(15,LOW);cmd(0x2a,{0,40,1,23});cmd(0x2b,{0,53,0,187});cmd(0x2c);SPI.writeBytes((uint8_t*)fb,64800);digitalWrite(15,HIGH);
 while(true){
 if(Serial.available()&&Serial.readStringUntil(10)=="NEXUS"){
 Serial.setTimeout(5000);
 String a=Serial.readStringUntil(10),b=Serial.readStringUntil(10),c=Serial.readStringUntil(10),d=Serial.readStringUntil(10);
 if(a.length()&&a.length()<=32&&b.length()<=63&&c.length()>=12&&d.length()>=16){
 prefs.putString("ssid",a);prefs.putString("wifi",b);prefs.putString("pass",c);prefs.putString("key",d);Serial.println("OK");delay(500);ESP.restart();}
 else Serial.println("ERROR");
 }delay(10);}
 }
 WiFi.mode(WIFI_STA);WiFi.setAutoReconnect(true);WiFi.begin(WIFI_NAME.c_str(),WIFI_PASS.c_str());
 const char* headers[]={"X-Key","X-Panel"};web.collectHeaders(headers,2);
 web.on("/push",HTTP_POST,[]{
 if(web.header("X-Key")!=PUSH_KEY)return web.send(403);
 String s=web.arg("id");int id=s=="win"?0:s=="pve"?1:s=="vm"?2:-1;
 int a[9];if(id<0||sscanf(web.arg("plain").c_str(),"%d,%d,%d,%d,%d,%d,%d,%d,%d",a,a+1,a+2,a+3,a+4,a+5,a+6,a+7,a+8)!=9)return web.send(400);
 for(int n:a)if(n< -1||n>4000000)return web.send(400);
 memcpy(dataSet[id],a,sizeof a);seen[id]=millis();web.sendHeader("X-Rate",String(rate()));web.send(200,"text/plain","ok");});
 web.on("/",[]{if(auth())web.send_P(200,"text/html; charset=utf-8",panel);});
 web.on("/frame",[]{if(!auth())return;web.sendHeader("Cache-Control","no-store");web.sendHeader("X-Layout",cfg);web.sendHeader("X-Mode",charts?"1":"0");web.sendHeader("X-Page",String(page));
 web.setContentLength(64800);web.send(200,"application/octet-stream","");web.client().write((uint8_t*)fb,64800);});
 web.on("/edit",HTTP_POST,[]{if(!auth())return;if(web.header("X-Panel")!="1")return web.send(403);
 String v=web.arg("plain");if(v=="flip")flip();else if(v=="charts"){charts=!charts;draw();}else{
 if(v.length()!=16)return web.send(400);
 for(int i=0;i<16;i++)if(v[i]<'0'||v[i]>(i>=12?'7':i==11?'6':i==10?'3':i%5==4?'3':'7'))return web.send(400);
 if(v!=cfg){if(!prefs.putString("layout",v))return web.send(500);if(cfg[11]!=v[11])memset(history,255,sizeof history);cfg=v;}lastPage=millis();draw();}
 web.send(200,"text/plain","ok");});
 web.begin();
}
void loop(){
 static uint32_t last,edge,retry;static bool old=HIGH,stable=HIGH,connected=false;
 uint32_t now=millis();bool cur=digitalRead(21);
 if(old!=cur){edge=now;old=cur;}if(now-edge>40&&stable!=cur){static uint32_t press;stable=cur;if(!cur)press=now;else if(now-press>=700){charts=!charts;lastPage=now;draw();}else flip();}
 if(WiFi.status()==WL_CONNECTED){if(!connected){Serial.println(WiFi.localIP());connected=true;}web.handleClient();}
 else if(now-retry>20000){retry=now;connected=false;WiFi.reconnect();}
 int seconds[]={0,5,10,30};int interval=seconds[cfg[10]-48];if(interval&&millis()-lastPage>=interval*1000u)flip();
 if(now-last>=rate()){last=now;sample();draw();}delay(1);
}
