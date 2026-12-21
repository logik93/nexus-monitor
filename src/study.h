#pragma once
// Five equal phases. Calls below are serialized by guard.
struct Phase {
 uint32_t samples=0,usb=0,udp=0,seqGaps=0,gap=0,spi=0,draw=0,renders=0,sendErrors=0,losses=0;
};
struct Study{
 static constexpr uint32_t duration=90000;
 int phase=-1,previousPage=0;
 bool oldCharts=false,started=false,aborted=false;
 uint32_t began=0,at=0,lastRx=0,startLoss=0,ended=0;
 Phase stats[5];
 bool sleepOK=true,steady=false;
 void begin(uint32_t now,bool barsOnly=false){
  *this=Study{};started=true;steady=barsOnly;previousPage=page;oldCharts=charts;
  began=now;enter(0,now);
 }
 void enter(int i,uint32_t now){
  phase=i;at=lastRx=now;startLoss=linkLosses;
  page=0;charts=i==1;
  if(i==3)sleepOK=WiFi.setSleep(true);
  if(i==4)sleepOK=WiFi.setSleep(false)&&sleepOK;
 }
 void observe(uint32_t now){
  if(phase<0)return;
  if(int32_t(now-lastRx)<0)return;
  Phase &a=stats[phase];uint32_t interval=now-lastRx;
  if(interval>a.gap)a.gap=interval;
  a.losses=linkLosses-startLoss;
 }
 void receive(uint32_t now,bool udp){
  if(phase<0)return;
  observe(now);Phase &a=stats[phase];a.samples++;if(udp)a.udp++;
  lastRx=now;
 }
 void finish(uint32_t now,bool cancel){
  if(phase<0)return;
  observe(now);if(phase==3)sleepOK=WiFi.setSleep(false)&&sleepOK;
  phase=-1;ended=now;aborted=cancel;
  page=previousPage;charts=oldCharts;lastPage=now;
 }
 bool advance(uint32_t now){
  if(phase<0||now-at<(steady?480000u:duration))return false;
  observe(now);
  if(steady||phase==4)finish(now,false);else enter(phase+1,now);
  return true;
 }
 String report(){
  if(!started)return "idle";
  uint32_t now=millis();observe(now);
  String s=aborted?"cancelled":phase<0?"done":"running";
  s+=steady?" test=bars480":" test=compare";
  s+=" phase="+String(phase)+" startMs="+String(began)+" elapsedMs="+String((phase<0?ended:now)-began)+" sleepOK="+String(sleepOK?1:0);
  const char *names[]={"bars","charts","bars_no_spi","bars_min_modem","bars_again"};
  for(int i=0;i<(steady?1:5);i++){
   const Phase &a=stats[i];
   s+="\n"+String(names[i])+" rx="+String(a.samples)+" usb="+String(a.usb)+" udp="+String(a.udp)+" seqGaps="+String(a.seqGaps)+" gapMs="+String(a.gap)+" ackErr="+String(a.sendErrors)+" drops="+String(a.losses)+" draws="+String(a.renders)+" drawMaxMs="+String(a.draw)+" spiMaxMs="+String(a.spi);
  }
  return s;
 }
} study;
