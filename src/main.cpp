#include <esp_arduino_version.h>
#include <Arduino.h>
#include <WiFi.h>
#include <esp_flash.h>
#include <esp_heap_caps.h>
uint32_t chipBytes=0,flashHz=0;
TaskHandle_t renderTask=nullptr,udpTask=nullptr,usbTask=nullptr,watchTask=nullptr;
uint32_t reserveBytes(TaskHandle_t task){return task?uxTaskGetStackHighWaterMark(task):0;}

#if ESP_ARDUINO_VERSION_MAJOR >= 3
#include <esp_rom_crc.h>
#define crc32_le esp_rom_crc32_le
#define NEXUS_PWM ledcWriteChannel
#else
#include <esp32/rom/crc.h>
#define NEXUS_PWM ledcWrite
#endif
#include "strips.h"
#include <memory>
#include <Preferences.h>
#include <TFT_eSPI.h>
uint32_t nexusSpiHz=20000000;
TFT_eSPI tft;
#ifdef NEXUS_DMA
bool dmaReady=false;
#endif
#include "config.h"
#include "glyphs.h"
#include "panel.h"
#include "transport.h"
Preferences prefs;
uint16_t *fb;
int dataSet[3][13];
uint32_t seen[3]={};
#include "mailbox.h"
#include "perf.h"
int page=0;
String cfg;
uint32_t lcdPeriod=0;
int rate(){return 500+250*(cfg[11]-48);}
String gb(int n){
 int x=(n*10+512)/1024;
 return String(x/10)+(x%10?String(",")+String(x%10):String(""));
}
uint32_t lastPage;
const char* labels[]={"CPU","RAM","CPU TEMP","GPU","GPU TEMP","VRAM","VRAM MAX","POWER","VM","LXC"};
const char* units[]={"%","%"," C","%"," C"," MB"," MB"," W","",""};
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
#ifdef NEXUS_DMA
 if(!dmaReady)dmaReady=tft.initDMA();
#endif
 tft.setRotation(3);
 tft.setSwapBytes(false); // LCD buffer is already in big-endian RGB565
#if ESP_ARDUINO_VERSION_MAJOR >= 3
 static bool attached=false;
 if(!attached)attached=ledcAttachChannel(TFT_BL,5000,8,5);
#else
 ledcAttachPin(TFT_BL,5);
#endif
 NEXUS_PWM(5,(cfg[19]-47)*255/10);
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
uint32_t usbSeen=0,usbCount=0;
bool usbWorker=false;
bool usbLive(){return usbSeen&&millis()-usbSeen<3000;}
bool charts=false;
uint32_t renderMs[2]={},gapMs[2]={},drawCount[2]={},rowTotal[2]={},spiMax=0,initMax=0;
volatile uint32_t pollMax=0;
bool udpWorker=false,networkWorker=false;
void recordGap(uint32_t gap){winMaxGap=max(winMaxGap,gap);gapMs[charts]=max(gapMs[charts],gap);}
uint8_t history[3][2][10][113];
int cursor[3]={};
int ceiling(int m,int id){return m==1?screen[id].value[8]:(m==5||m==6)?screen[id].value[6]:m==7?200:100;}
#include "views.h"
#include "traffic.h"
void plot(int y,int m,uint16_t color){
 int prev=-1;
 for(int k=0;k<113;k++){
 int n=history[window()][page][m][(cursor[window()]+k)%113];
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
 serialFrame++;
 if(!lcd)return;
 tft.pushImage(0,0,240,135,fb);
}
bool secondSheet=false;
void draw(){
 uint32_t beginDraw=millis();
 box(0,0,240,135,0x0842);
 int base=page*5;uint16_t accent=colors[cfg[base+4]-48];
 char hh[10]="--:--:--";
 if(clockSec){struct tm tmNow;localtime_r(&clockSec,&tmNow);strftime(hh,sizeof hh,"%H:%M:%S",&tmNow);}
 textAt(5,4,page?"PVE":"WIN",accent,14,false,44);
 textAt(54,4,hh,0xffff,14,false,92);
 bool late=screenLive(page)&&millis()-screen[page].at>=4000;
 textAt(235,4,page==0&&screenUSB?"USB":WiFi.status()!=WL_CONNECTED?"NO WIFI":!screenLive(page)?"OFFLINE":late?"DELAY":page&&!screenLive(2)?"VM OFF":"LIVE",late?0xfd20:screenLive(page)?0xffff:0xf986,13,true,84);
 if(networkScreen)trafficView(accent);else{
 int list[8],total=enabledSlots(cfg,page,charts,list),limit=charts?2:4;
 int start=total>limit&&secondSheet?limit:0;
 int count=min(limit,total-start),index=0;
 box(110,0,24,3,0x0842);
 if(total>limit){box(110,0,10,3,start?0x4208:accent);box(124,0,10,3,start?accent:0x4208);}

 int sizes[]={12,16,22};
 for(int i=0;i<count;i++){
 int m=list[start+i];
 int id=sourceFor(page,m),v=metric(id,m);
 int gap=112/count, y=22+index++*gap,sz=sizes[cfg[16+page]-48];
 int height=min(sz,charts?gap-33:gap-6);
 String value=v<0?String("--"):String(v)+units[m];
 if(m==1&&v>=0){int t=screen[id].value[8];value=gb(v)+" GB z "+String((t+512)/1024)+" GB";}
 if(m>=8&&v>=0)value=String(v)+" / "+String(maxMetric(m,id));
 int labelWidth=min(106,sizeOfText(labels[m],height));
 int ty=y+(charts?0:(gap-height-5)/2);
 textAt(7,ty,labels[m],0xbdf7,height,false,labelWidth);
 textAt(233,ty,value,0xffff,height,true,219-labelWidth);
 if(charts){plot(y+gap-5,m,i?(accent==0x5755?0xc49f:0x5755):accent);continue;}
 int maxV=maxMetric(m,id);
 box(7,y+gap-5,226,3,0x2125);
 if(v>=0&&maxV>0)box(7,y+gap-5,min(226,226*v/maxV),3,(m==2||m==4)&&v>=80?0xf986:accent);
 }
 }
 serialFrame++;
 memcpy(pictureHeader,cfg.c_str(),21);pictureHeader[21]='0'+page;pictureHeader[22]='0'+(networkScreen?2:int(charts));
 uint32_t elapsed=millis()-beginDraw;
 Lock lock;
 drawMax=max(drawMax,elapsed);renderMs[charts]=max(renderMs[charts],elapsed);
}
#include "admin.h"
#include "study.h"
void flushLCD(bool reset){
 static uint32_t hashes[135]={},lastFull=0;
 bool force=reset||!lastFull||millis()-lastFull>=30000;
 if(force)lastFull=millis();
 uint32_t start=millis();
 int rows=flushRows(fb,hashes,force,
   [](const uint8_t* p,uint32_t n){return crc32_le(0,p,n);},
   [](int y,int n,uint16_t* p){
#ifdef NEXUS_DMA
   if(dmaReady){
    tft.startWrite();tft.pushImageDMA(0,y,240,n,p);tft.dmaWait();tft.endWrite();return;
   }
#endif
   tft.pushImage(0,y,240,n,p);});
 Lock lock;
 if(study.phase>=0&&study.phase!=2)study.stats[study.phase].spi=max(study.stats[study.phase].spi,uint32_t(millis()-start));
 spiMax=max(spiMax,uint32_t(millis()-start));rowTotal[charts]+=rows;drawCount[charts]++;
}
#include "routes.h"
#include "usb.h"
void setup(){
 renderTask=xTaskGetCurrentTaskHandle();
 esp_flash_get_physical_size(nullptr,&chipBytes);
 flashHz=ESP.getFlashChipSpeed();
 Serial.begin(115200);delay(250);
 Serial.printf("NEXUS IDEASPARK 6.0.0 reset=%d\n",int(esp_reset_reason()));
 pinMode(21,INPUT_PULLUP);fb=(uint16_t*)malloc(64800);if(!fb)abort();
 setenv("TZ","CET-1CEST,M3.5.0,M10.5.0/3",1);tzset();
 prefs.begin("nexus",false);
 unsigned mhz=prefs.getUInt("spiMHz",20);
 if(mhz==10||mhz==40)nexusSpiHz=mhz*1000000;
 cfg=prefs.isKey("layout")?prefs.getString("layout"):"0134001341020303";
 if(cfg.length()==16)cfg+="11190";
 if(prefs.isKey("layout5"))cfg=prefs.getString("layout5","");
 if(prefs.isKey("layout55"))cfg=prefs.getString("layout55",cfg);
 if(cfg.length()==21)cfg+="::::::::::::";
 if(!validLayout(cfg))cfg="013400134102030311190::::::::::::";
#if ESP_ARDUINO_VERSION_MAJOR < 3
 ledcSetup(5,5000,8);
#endif
 memset(history,255,sizeof history);bl=HIGH;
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
 openJournal();
 WiFi.onEvent(linkEvent,ARDUINO_EVENT_WIFI_STA_DISCONNECTED);
 WiFi.onEvent(linkEvent,ARDUINO_EVENT_WIFI_STA_GOT_IP);
 Serial.println("WiFi connecting");WiFi.persistent(false);WiFi.mode(WIFI_STA);WiFi.setSleep(false);networkBoot();setupRadio();WiFi.setAutoReconnect(true);WiFi.begin(WIFI_NAME.c_str(),WIFI_PASS.c_str());
 guard=xSemaphoreCreateMutex();actions=xQueueCreate(5,sizeof(Action));
 picture=xSemaphoreCreateMutex();
 if(!guard||!actions||!picture)abort();
 for(auto &q:inbox){q=xQueueCreate(1,sizeof(Reading));if(!q)abort();}
 initMeter();
 {PictureLock frame;draw();}
 char key[17];snprintf(key,sizeof key,"%08x%08x",esp_random(),esp_random());
 viewCode=prefs.isKey("webPass6")?prefs.getString("webPass6",""):"";
 if(viewCode.length()<12){viewCode=key;if(!prefs.putString("webPass6",viewCode))abort();}
 authValue="Basic "+base64::encode("view:"+viewCode);
 authValue.replace("\n","");authValue.replace("\r","");
 webEnabled=prefs.getBool("web58",false);
 if(!webEnabled){web.stopped(millis());baseWeb=webStats(millis());}
 if(xTaskCreatePinnedToCore(nativeWorker,"nexusTCP",11264,nullptr,1,nullptr,1)!=pdPASS)abort();
 if(udpFd>=0){
  udpWorker=xTaskCreatePinnedToCore([](void*){
   uint32_t last=millis();
   for(;;){
    uint32_t now=millis();if(now-last>pollMax)pollMax=now-last;last=now;
    udpPoll();vTaskDelay(3);
   }
  },"udpRx",6144,nullptr,3,&udpTask,0)==pdPASS;
 }
 usbWorker=xTaskCreatePinnedToCore([](void*){
  for(;;){cable::poll();vTaskDelay(5);}
 },"usbRx",5120,nullptr,2,&usbTask,1)==pdPASS;
 networkWorker=xTaskCreatePinnedToCore([](void*){
  for(;;){if(checkPower.exchange(false))applyPower();serviceNetwork();vTaskDelay(pdMS_TO_TICKS(50));}
 },"netWatch",6656,nullptr,2,&watchTask,0)==pdPASS;
 monitorKeys();Serial.println("Routes ready");
}
void loop(){
 if(!usbWorker)cable::poll();
 if(!networkWorker){if(checkPower.exchange(false))applyPower();serviceNetwork();}
 static uint32_t udpAt=0;if(!udpWorker&&millis()-udpAt>=5){udpAt=millis();udpPoll();}
 if(radioTrial&&millis()-radioSince>=120000)ESP.restart();
 delay(1);
 Action action;
 bool hasAction=xQueueReceive(actions,&action,0)==pdTRUE;
 bool reset=hasAction&&!strcmp(action.value,"lcd");
 static uint32_t last;
 bool act=false;uint32_t duration=0;
 portENTER_CRITICAL(&keyLock);
 if(pending&&digitalRead(21)&&digitalRead(4)&&millis()-upAt>=70){
  duration=upAt-downAt;
  pending=false;
  act=true;
 }
 portEXIT_CRITICAL(&keyLock);
 // The LCD needs a hardware reset on these boards after KEY21. Neither
 // the display driver delays nor the SPI writes may own the telemetry lock.
 unsigned spi=hasAction&&action.value[0]=='s'&&isdigit(action.value[1])?atoi(action.value+1):0;
 if(act&&duration>=3000)spi=20;
 if((spi==10||spi==20||spi==40)&&spi*1000000!=nexusSpiHz){
  {Lock lock;nexusSpiHz=spi*1000000;}
  prefs.putUInt("spiMHz",spi);
  reset=true;
 }
 if(act||reset){
  uint32_t t=millis();initLCD();
  Lock lock;initMax=max(initMax,uint32_t(millis()-t));lcd=true;bl=HIGH;
 }
 uint32_t now=millis();
 static uint32_t report=0;
 if(now-report>3000){
 report=now;
 Serial.printf("up=%lu wifi=%d IP=%s native=%d http=%d lcd=%d BL=%d heap=%u\n",now/1000,int(WiFi.status()),WiFi.localIP().toString().c_str(),int(ready58.load()),api!=nullptr,lcd,bl,ESP.getFreeHeap());
 }
 if(trial&&millis()-trialStart>120000)ESP.restart();
 bool redraw=act||hasAction,skipSPI=false,forceLCD=false;
 {
  Lock lock;
  now=millis();
  if(act&&duration>=3000&&webEnabled&&web.phase!=WebSwitch::Online)wakeWeb=true;
  if(act&&study.phase>=0)study.finish(now,true);
  if(study.advance(now)){redraw=true;forceLCD=true;}
  if(hasAction){
   String v=action.value;
   if(v=="studyStart"||v=="studyBars"){if(study.phase<0){networkScreen=false;study.begin(now,v=="studyBars");}}
   else if(v=="studyStop"){study.finish(now,true);forceLCD=true;}
   else if(v=="flip"){page=1-page;lastPage=now;}
   else if(v=="charts")nextView();
   else if(!spi&&v!="lcd"){cfg=v;brightness();lastPage=now;}
  }
  if(act){
   if(duration>=6){
    keyCount++;if(duration<700)page=1-page;else if(duration<3000)nextView();
   }
   lastPage=now;
  }
  static bool wasLive=false;
  bool win=live(0);
  if(study.phase<0&&cfg[20]=='1'&&!win&&(wasLive||(!seen[0]&&page==0&&now>15000&&lastPage==0))){page=1;lastPage=now;redraw=true;}
  wasLive=win;
  int seconds[]={0,5,10,30};int interval=seconds[cfg[10]-48];
  if(study.phase<0&&interval&&(cfg[20]!='1'||win)&&now-lastPage>=interval*1000u){page=1-page;lastPage=now;redraw=true;}
  static uint32_t sheetAt=0;
  static int previous=-1;
  int key=2*page+charts;
  if(previous!=key||redraw){previous=key;sheetAt=now;secondSheet=false;}
  uint32_t span=interval==5?2500:5000;
  if(now-sheetAt>=span){
   sheetAt=now;int ids[8];
   if(!networkScreen&&enabledSlots(cfg,page,charts,ids)>(charts?2:4)){secondSheet=!secondSheet;redraw=true;}
  }
  skipSPI=study.phase==2&&!forceLCD;
  updateMeter();
  screenUSB=usbLive();
  if(redraw||now-last>=(lcdPeriod?lcdPeriod:rate())){last=now;redraw=true;}
  time_t sec=epochDelta?epochDelta+esp_timer_get_time()/1000000:0;
  if(clockSec!=sec){clockSec=sec;redraw=true;}
  if(redraw)shown=traffic[page];
 }
 for(int id=0;id<3;id++)xQueueReceive(inbox[id],&screen[id],0);
 sample();
 if(redraw){
  uint32_t t=millis();
  {PictureLock frame;draw();}
  {Lock lock;
   if(study.phase>=0){auto &p=study.stats[study.phase];p.draw=max(p.draw,uint32_t(millis()-t));p.renders++;}
  }
 }
 if(redraw&&lcd&&!skipSPI)flushLCD(act||reset||forceLCD);
}
