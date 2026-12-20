#include <Arduino.h>
#include <WiFi.h>
#include <WebServer.h>
#include <Preferences.h>
#include <TFT_eSPI.h>
TFT_eSPI tft;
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
// Keep the panel reset line released between hardware resets.
volatile uint32_t edges21=0, edges4=0;
volatile uint32_t downAt=0,upAt=0;
volatile bool pending=false;
portMUX_TYPE keyLock=portMUX_INITIALIZER_UNLOCKED;
void IRAM_ATTR keyChange(){
 portENTER_CRITICAL_ISR(&keyLock);
 uint32_t now=millis();
 bool low21=!digitalRead(21),low4=!digitalRead(4);
 if(low21)edges21++;
 if(low4)edges4++;
 if(low21||low4){
  if(!pending)downAt=now;
  pending=true;
 }
 upAt=now;
 portEXIT_CRITICAL_ISR(&keyLock);
}
bool watching=false;
void monitorKeys(){
 attachInterrupt(21,keyChange,CHANGE);
 attachInterrupt(4,keyChange,CHANGE);
 watching=true;
}
void initLCD(){
 if(watching){detachInterrupt(4);detachInterrupt(21);}
 pinMode(4,INPUT_PULLUP);delay(5);
 pinMode(4,OUTPUT_OPEN_DRAIN);digitalWrite(4,LOW);delay(20);
 pinMode(4,INPUT_PULLUP);delay(150);

 tft.init();
 tft.setRotation(3);
 tft.setSwapBytes(false); // LCD buffer is already in big-endian RGB565
 digitalWrite(TFT_BL,HIGH);
 if(watching)monitorKeys();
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
bool lcd=true;
uint32_t keyCount=0;

int bl=HIGH;
void displayFrame(){
 if(!lcd)return;
 tft.pushImage(0,0,240,135,fb);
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
 displayFrame();
}
bool auth(){if(web.authenticate("admin",ADMIN_PASS.c_str()))return true;web.requestAuthentication();return false;}
void flip(){page=1-page;lastPage=millis();draw();}
void setup(){
 Serial.begin(115200);delay(250);
 Serial.printf("NEXUS IDEASPARK 4.2 reset=%d\n",int(esp_reset_reason()));
 pinMode(21,INPUT_PULLUP);fb=(uint16_t*)malloc(64800);if(!fb)abort();
 prefs.begin("nexus",false);cfg=prefs.isKey("layout")?prefs.getString("layout"):"0134001341020303";
 if(cfg.length()!=16)cfg="0134001341020303";memset(history,255,sizeof history);bl=HIGH;
 bool setupRequested=false;
 if(digitalRead(21)==LOW){
  uint32_t start=millis();
  while(digitalRead(21)==LOW && millis()-start<3000)delay(10);
  setupRequested=digitalRead(21)==LOW;
 }
 lcd=!setupRequested;
 if(lcd){
 Serial.println("LCD init");initLCD();
 Serial.printf("TFT ready %d x %d BL=HIGH\n",tft.width(),tft.height());
 box(0,0,240,135,0x0842);
 label(8,12,"NEXUS  /  LCD OK",0xffff);
 for(int i=0;i<3;i++)box(9+i*75,48,72,36,i==0?0xf800:i==1?0x07e0:0x001f);
 label(8,100,"Starting...",0xffff);displayFrame();delay(1400);
 }else Serial.println("LCD skipped (KEY21)");
 Serial.println("Reading config");
 WIFI_NAME=prefs.getString("ssid","");WIFI_PASS=prefs.getString("wifi","");ADMIN_PASS=prefs.getString("pass","");PUSH_KEY=prefs.getString("key","");
 while(setupRequested||WIFI_NAME==""||ADMIN_PASS.length()<12||PUSH_KEY.length()<16){
 Serial.println("USB SETUP");box(0,0,240,135,0x0842);label(16,54,"USB SETUP",0x56ff);
 displayFrame();
 uint32_t prompt=0;
 while(true){
 if(millis()-prompt>=1000){Serial.println("NEXUS READY");prompt=millis();}
 if(!lcd&&digitalRead(21)==HIGH){initLCD();lcd=true;displayFrame();}
 if(Serial.available()&&Serial.readStringUntil(10)=="NEXUS"){
 Serial.setTimeout(5000);
 String a=Serial.readStringUntil(10),b=Serial.readStringUntil(10),c=Serial.readStringUntil(10),d=Serial.readStringUntil(10);
 if(a.length()&&a.length()<=32&&b.length()<=63&&c.length()>=12&&d.length()>=16){
 prefs.putString("ssid",a);prefs.putString("wifi",b);prefs.putString("pass",c);prefs.putString("key",d);
 if(prefs.getString("ssid","")!=a||prefs.getString("wifi","")!=b||prefs.getString("pass","")!=c||prefs.getString("key","")!=d){Serial.println("ERROR");continue;}
 Serial.println("OK");delay(500);ESP.restart();}
 else Serial.println("ERROR");
 }delay(10);}
 }
 WiFi.onEvent([](WiFiEvent_t,WiFiEventInfo_t info){Serial.printf("DISCONNECT reason=%d\n",info.wifi_sta_disconnected.reason);},ARDUINO_EVENT_WIFI_STA_DISCONNECTED);
 Serial.println("WiFi connecting");WiFi.mode(WIFI_STA);WiFi.setAutoReconnect(true);WiFi.begin(WIFI_NAME.c_str(),WIFI_PASS.c_str());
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
 web.on("/check",HTTP_GET,[]{if(web.header("X-Key")!=PUSH_KEY)return web.send(403); web.send(200,"text/plain",live(0)?"WIN LIVE":"NEXUS READY");});
 web.on("/health",HTTP_GET,[]{
 char msg[300];
 snprintf(msg,sizeof(msg),"NEXUS OK v4.2 up=%lu reset=%d KEY21=%d actions=%lu page=%s mode=%s BL=%d win=%d pve=%d vm=%d GPIO4=%d low21=%lu low4=%lu",millis()/1000,int(esp_reset_reason()),digitalRead(21),(unsigned long)keyCount,page?"PVE":"WIN",charts?"charts":"bars",digitalRead(TFT_BL),live(0),live(1),live(2),digitalRead(4),(unsigned long)edges21,(unsigned long)edges4);
 web.sendHeader("Cache-Control","no-store");web.send(200,"text/plain",msg);});
 web.on("/lcd",HTTP_POST,[]{if(!auth())return;if(web.header("X-Panel")!="1")return web.send(403);
 initLCD();lcd=true;bl=HIGH;draw();web.send(200,"text/plain","OK");});
 web.on("/backlight",HTTP_POST,[]{if(!auth())return;if(web.header("X-Panel")!="1")return web.send(403);bl=!bl;if(lcd)digitalWrite(32,bl);web.send(200,"text/plain",bl?"HIGH":"LOW");});
 monitorKeys();Serial.println("Routes ready");
}
void loop(){
 static uint32_t last,retry;static bool connected=false;
 bool act=false;uint32_t duration=0;
 portENTER_CRITICAL(&keyLock);
 if(pending&&digitalRead(21)&&digitalRead(4)&&millis()-upAt>=70){
  duration=upAt-downAt;
  pending=false;
  act=true;
 }
 portEXIT_CRITICAL(&keyLock);
 if(act){
   if(duration>=6){
    keyCount++;
    if(duration<700)page=1-page;
    else if(duration<3000)charts=!charts;
   }
   initLCD();lcd=true;bl=HIGH;draw();
   lastPage=last=millis();
   Serial.printf("KEY ms=%lu low21=%lu low4=%lu page=%d\n",(unsigned long)duration,(unsigned long)edges21,(unsigned long)edges4,page);
 }
 uint32_t now=millis();
 if(WiFi.status()==WL_CONNECTED){if(!connected){web.begin();Serial.println(WiFi.localIP());connected=true;}web.handleClient();}
 else {if(connected){web.stop();connected=false;retry=now;}if(now-retry>20000){retry=now;WiFi.reconnect();}}
 static uint32_t report=0;
 if(now-report>3000){
 report=now;
 Serial.printf("up=%lu wifi=%d IP=%s http=%d lcd=%d BL=%d heap=%u\n",now/1000,int(WiFi.status()),WiFi.localIP().toString().c_str(),connected,lcd,bl,ESP.getFreeHeap());
 }
 if(Serial.available()&&Serial.read()=='B'&&lcd){bl=!bl;digitalWrite(32,bl);}
 int seconds[]={0,5,10,30};int interval=seconds[cfg[10]-48];if(interval&&millis()-lastPage>=interval*1000u)flip();
 if(now-last>=rate()){last=now;sample();draw();}delay(1);
}
